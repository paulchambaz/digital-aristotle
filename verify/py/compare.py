"""Whether two mathematical objects are equal: True, False, or None when it cannot be told.

The rules: equality is only ever concluded by exact means (sympy reductions to 0, minimal
polynomials, exact set arithmetic). Numbers evaluated at high precision may only refute, and
only when two precisions agree. A symbolic yes contradicted by the numbers gives None.
"""

import signal
import time
from contextlib import contextmanager

import mpmath
import sympy as sp
from sympy.polys.polyerrors import NotAlgebraic

mpmath.mp.dps = 80


class Timeout(BaseException):
    """The time of the whole request is over (BaseException: sympy must not swallow it)."""


class StageTimeout(BaseException):
    """The time given to one attempt is over."""


class Undecidable(Exception):
    """The comparison cannot be decided exactly."""


class Unsupported(Exception):
    """The object is outside what the verifier knows how to check."""


_deadline = [None]


def _alarm(signum, frame):
    if _deadline[0] is not None and time.monotonic() >= _deadline[0] - 0.01:
        raise Timeout()
    raise StageTimeout()


signal.signal(signal.SIGALRM, _alarm)


def set_deadline(seconds):
    _deadline[0] = time.monotonic() + seconds
    signal.setitimer(signal.ITIMER_REAL, seconds)


def _rearm():
    if _deadline[0] is None:
        signal.setitimer(signal.ITIMER_REAL, 0)
        return
    left = _deadline[0] - time.monotonic()
    signal.setitimer(signal.ITIMER_REAL, max(left, 0.001))


def attempt(f, seconds, default=None):
    """f(), or default when it takes more than seconds or fails."""
    left = None if _deadline[0] is None else _deadline[0] - time.monotonic()
    if left is not None and left <= 0:
        raise Timeout()
    limit = seconds if left is None else min(seconds, left)
    signal.setitimer(signal.ITIMER_REAL, limit)
    try:
        return f()
    except StageTimeout:
        return default
    except Timeout:
        raise
    except (RecursionError, Exception):
        return default
    finally:
        _rearm()


T = sp.Symbol('t_minpoly')

# Sample points: exact rationals, near the usual special places.
REALS = [sp.Rational(s) for s in
         '-7/2 -3 -2 -3/2 -1 -2/3 -1/3 -1/7 0 1/10 2/7 1/2 3/4 1 4/3 3/2 2 5/2 3 7/2 13/3 6 -6 9 -9 20 -20'.split()]
COMPLEXES = [1 + sp.I, -1 + sp.I, -1 - sp.I, 1 - sp.I, sp.Rational(2, 3) + sp.I / 5,
             -2 + sp.I / 10**8, -2 - sp.I / 10**8, sp.I / 2, -3 * sp.I / 2, -sp.Rational(1, 3), 3,
             sp.Rational(1, 2) + 2 * sp.I, sp.Rational(-5, 2) + sp.I * 3, 2 - sp.I * 7 / 3]
INTEGERS = [sp.Integer(n) for n in (-5, -3, -2, -1, 0, 1, 2, 3, 4, 7, 10, 12)]


def candidates(domain):
    if domain == 'C':
        return COMPLEXES
    if domain in ('Z', 'N', 'N*'):
        low = {'Z': -10**9, 'N': 0, 'N*': 1}[domain]
        return [n for n in INTEGERS if n >= low]
    pts = []
    near = []
    for b in getattr(domain, 'boundary', sp.S.EmptySet) if domain != sp.S.Reals else []:
        if b.is_finite and b.is_real:
            for eps in (sp.Rational(1, 1000), sp.Rational(1, 10), sp.Rational(1, 2)):
                near += [b - eps, b + eps]
    for p in REALS + near:
        try:
            if domain.contains(p) == sp.true:
                pts.append(p)
        except Exception:
            pass
    return pts


def samples(env, symbols, count=16):
    """Points of the domains of the symbols, as dicts for subs."""
    by_name = {s: env.domains.get(s.name, 'C' if not s.is_real else sp.S.Reals) for s in symbols}
    lists = []
    for s in symbols:
        dom = by_name[s]
        if s.name in env.params:
            dom = 'Z'
        lists.append((s, candidates(dom)))
    if not lists or any(not c for _, c in lists):
        return []
    n = min(count, max(len(c) for _, c in lists))
    out = []
    for i in range(n):
        out.append({s: c[(i * (2 * j + 1) + j) % len(c)] for j, (s, c) in enumerate(lists)})
    return out


UNDEF = 'undefined'


def value(e, subs, prec):
    """e at a point, as an mpmath complex; UNDEF where it is not defined, None when unknown."""
    def compute():
        v = e.subs(subs) if subs else e
        if v.has(sp.zoo, sp.nan) or v.has(sp.oo) or v.has(-sp.oo):
            return UNDEF
        z = sp.N(v, prec, maxn=prec * 4)
        if z.has(sp.zoo, sp.nan, sp.oo) or not z.is_number:
            return UNDEF
        re, im = z.as_real_imag()
        re, im = sp.Float(re, prec), sp.Float(im, prec)
        return mpmath.mpc(mpmath.mpf(re._mpf_), mpmath.mpf(im._mpf_))
    return attempt(compute, 3)


def differ(va, vb, va2, vb2):
    """Whether two values differ, at two precisions that agree."""
    d1, d2 = va - vb, va2 - vb2
    scale = 1 + abs(vb2)
    big = mpmath.mpf('1e-15') * scale
    return abs(d1) > big and abs(d2) > big and abs(d1 - d2) <= mpmath.mpf('1e-10') * abs(d2)


def nonreal(v, v2):
    tiny = mpmath.mpf('1e-20')
    return abs(v.imag) > tiny * (1 + abs(v.real)) and abs(v2.imag) > tiny * (1 + abs(v2.real))


def is_infinite(e):
    return e in (sp.oo, -sp.oo, sp.zoo) or (isinstance(e, sp.Basic) and e.has(sp.oo, -sp.oo, sp.zoo))


CONST_STEPS = [
    sp.expand,
    sp.expand_complex,
    lambda e: sp.expand_complex(e.rewrite(sp.exp)),
    sp.radsimp,
    sp.simplify,
    lambda e: sp.simplify(sp.expand_complex(e.rewrite(sp.exp))),
]


def eq_const(a, b):
    """Two numbers: True, False or None."""
    if a == b:
        return True
    if is_infinite(a) or is_infinite(b):
        return False if (a.is_number and b.is_number) else None
    d = a - b
    if d == 0:
        return True
    for step in CONST_STEPS:
        r = attempt(lambda: step(d), 4)
        if r is not None and r == 0:
            return True
    mp = minpoly(d)
    if mp is not None:
        return mp == T
    va, vb = value(a, None, 30), value(b, None, 30)
    va2, vb2 = value(a, None, 60), value(b, None, 60)
    if any(v is None or v is UNDEF for v in (va, vb, va2, vb2)):
        return None
    if differ(va, vb, va2, vb2):
        return False
    return None


def minpoly(d):
    """The minimal polynomial of an algebraic number (exact), or None."""
    def compute():
        try:
            return sp.minimal_polynomial(d, T)
        except NotAlgebraic:
            return None
    return attempt(compute, 6)


SYMBOLIC_STEPS = [
    sp.expand,
    sp.cancel,
    sp.trigsimp,
    sp.simplify,
    lambda e: sp.simplify(e.rewrite(sp.exp)),
    lambda e: sp.simplify(sp.expand_log(e)),
    lambda e: sp.simplify(sp.expand_trig(e)),
    lambda e: sp.simplify(e.rewrite(sp.sign)),
    lambda e: sp.simplify(sp.piecewise_fold(e.rewrite(sp.Piecewise))),
]


class Verdict:
    """A comparison with what was learned: ok True/False/None, and a short reason in French."""

    def __init__(self, ok, reason='', note=''):
        self.ok, self.reason, self.note = ok, reason, note

    def __bool__(self):
        raise TypeError("use .ok")

    def __repr__(self):
        return f'Verdict({self.ok}, {self.reason!r}, {self.note!r})'


def eq(a, b, env):
    """a (the student) against b (the reference), over the domains of env. Returns a Verdict."""
    if isinstance(a, sp.MatrixBase) or isinstance(b, sp.MatrixBase):
        return eq_matrix(a, b, env)
    if isinstance(a, sp.Tuple) or isinstance(b, sp.Tuple):
        if not (isinstance(a, sp.Tuple) and isinstance(b, sp.Tuple)) or len(a) != len(b):
            return Verdict(False, "pas le même nombre de composantes")
        return all_of([eq(x, y, env) for x, y in zip(a, b)])
    a, b = sp.sympify(a), sp.sympify(b)
    free = sorted((a.free_symbols | b.free_symbols), key=lambda s: s.name)
    if not free:
        r = eq_const(a, b)
        return Verdict(r, '' if r is not False else "valeur différente")
    points = samples(env, free)
    checked = 0
    refuted = None
    for p in points:
        vb = value(b, p, 30)
        if vb is None or vb is UNDEF:
            continue
        va = value(a, p, 30)
        if va is None:
            continue
        if va is UNDEF:
            return Verdict(False, f"n'est pas définie en {fmt(p)}, où l'attendue l'est", 'DOMAINE')
        vb2, va2 = value(b, p, 60), value(a, p, 60)
        if va2 is None or vb2 is None or va2 is UNDEF or vb2 is UNDEF:
            continue
        if env.real and all(env.domains.get(s.name) != 'C' for s in p) and nonreal(va, va2) and not nonreal(vb, vb2):
            return Verdict(False, f"n'est pas réelle en {fmt(p)}", 'DOMAINE')
        checked += 1
        if refuted is None and differ(va, vb, va2, vb2):
            refuted = p
    symbolic = None
    d = a - b
    rational = attempt(lambda: d.is_rational_function(*free), 2, False)
    if rational and not any(s.name in env.params for s in free):
        r = attempt(lambda: sp.cancel(sp.together(d)), 6)
        if r is not None:
            symbolic = (r == 0)
    if symbolic is None:
        steps = SYMBOLIC_STEPS if refuted is None else SYMBOLIC_STEPS[:3]
        for step in steps:
            r = attempt(lambda: step(d), 5)
            if r is not None and r == 0:
                symbolic = True
                break
    if symbolic is None and refuted is None:
        symbolic = by_sign(a, b, free, env)
    if symbolic is True and refuted is not None:
        return Verdict(None, "calcul symbolique et calcul numérique en désaccord", 'INCOHERENT')
    if symbolic is True:
        if checked == 0 and points:
            return Verdict(None, "aucun point du domaine où vérifier", 'DOMAINE')
        return Verdict(True)
    if refuted is not None:
        return Verdict(False, f"diffère en {fmt(refuted)}")
    if symbolic is False:
        return Verdict(False, "expression différente")
    return Verdict(None, "égalité non démontrée")


def by_sign(a, b, free, env):
    """One real variable: equal for x = p and x = -p with p > 0 (sympy knows much more of a positive
    symbol: ln(p²) = 2 ln p, |p| = p), and at 0 when 0 is in the domain. True or None."""
    if len(free) != 1:
        return None
    x = free[0]
    dom = env.domains.get(x.name)
    if x.is_real is not True or x.is_integer or dom in ('C', 'Z', 'N', 'N*') or x.is_positive or x.is_negative:
        return None
    p = sp.Symbol('p_pos', positive=True)
    for s in (p, -p):
        if dom is not None and dom.intersect(sp.Interval.open(0, sp.oo) if s == p else sp.Interval.open(-sp.oo, 0)) == sp.S.EmptySet:
            continue
        d = (a - b).subs(x, s)
        if not any((r := attempt(lambda: step(d), 5)) is not None and r == 0 for step in SYMBOLIC_STEPS[:4]):
            return None
    if dom is None or dom.contains(0) == sp.true:
        va, vb = attempt(lambda: a.subs(x, 0), 3), attempt(lambda: b.subs(x, 0), 3)
        if va is None or vb is None:
            return None
        bad_a, bad_b = va.has(sp.zoo, sp.nan), vb.has(sp.zoo, sp.nan)
        if bad_a != bad_b:
            return None
        if not bad_a and eq_const(va, vb) is not True:
            return None
    return True


def eq_matrix(a, b, env):
    if not (isinstance(a, sp.MatrixBase) and isinstance(b, sp.MatrixBase)):
        return Verdict(False, "une matrice était attendue")
    if a.shape != b.shape:
        return Verdict(False, "pas la même taille")
    return all_of([eq(x, y, env) for x, y in zip(a, b)])


def all_of(verdicts):
    for v in verdicts:
        if v.ok is False:
            return v
    for v in verdicts:
        if v.ok is None:
            return v
    return Verdict(True)


def fmt(p):
    return ', '.join(f'{s} = {v}' for s, v in p.items())


# Real sets. A set is a tree: ('pieces', [('pt', v) | ('iv', lo, hi, lo_open, hi_open)]),
# ('union'|'inter'|'minus', A, B). Comparing two sets: every endpoint of both, made distinct by
# exact equality and sorted, cuts the line into points and open gaps; each set is then the list
# of the cells it contains, computed without any rounding.

def criticals(tree, out):
    if tree[0] == 'pieces':
        for piece in tree[1]:
            if piece[0] == 'pt':
                out.append(piece[1])
            else:
                for v in (piece[1], piece[2]):
                    if not is_infinite(v):
                        out.append(v)
    else:
        criticals(tree[1], out)
        criticals(tree[2], out)
    return out


def realness(v):
    """v is a real number: True, False or None."""
    if v.is_real is not None:
        return v.is_real
    im = attempt(lambda: sp.simplify(sp.im(sp.expand_complex(v))), 4)
    if im is not None and im == 0:
        return True
    w, w2 = value(v, None, 30), value(v, None, 60)
    if w is None or w2 is None or w is UNDEF or w2 is UNDEF:
        return None
    return False if nonreal(w, w2) else None


def pool(values):
    """The distinct values, sorted, and the index of each given value."""
    distinct = []
    index = {}
    for v in values:
        if v in index:
            continue
        for j, w in enumerate(distinct):
            r = eq_const(v, w)
            if r is None:
                raise Undecidable(f"impossible de comparer {v} et {w}")
            if r:
                index[v] = j
                break
        else:
            index[v] = len(distinct)
            distinct.append(v)
    keys = []
    for w in distinct:
        x = value(w, None, 60)
        if x is None or x is UNDEF:
            raise Undecidable(f"impossible d'évaluer {w}")
        keys.append(x.real)
    order = sorted(range(len(distinct)), key=lambda j: keys[j])
    for j, k in zip(order, order[1:]):
        if abs(keys[k] - keys[j]) < mpmath.mpf('1e-40'):
            raise Undecidable("deux bornes trop proches pour être ordonnées")
    rank = {j: r for r, j in enumerate(order)}
    return {v: rank[j] for v, j in index.items()}, len(distinct)


def cells(tree, rank, m):
    if tree[0] != 'pieces':
        a, b = cells(tree[1], rank, m), cells(tree[2], rank, m)
        if tree[0] == 'union':
            return [x or y for x, y in zip(a, b)]
        if tree[0] == 'inter':
            return [x and y for x, y in zip(a, b)]
        return [x and not y for x, y in zip(a, b)]
    out = [False] * (2 * m + 1)
    for piece in tree[1]:
        if piece[0] == 'pt':
            out[2 * rank[piece[1]] + 1] = True
            continue
        _, lo, hi, lo_open, hi_open = piece
        if lo == sp.oo or hi == -sp.oo:
            continue
        start = 0 if lo == -sp.oo else 2 * rank[lo] + 1 + (1 if lo_open else 0)
        end = 2 * m if hi == sp.oo else 2 * rank[hi] + 1 - (1 if hi_open else 0)
        for c in range(start, end + 1):
            out[c] = True
    return out


def compare_real(stu, ref):
    """Two real set trees: Verdict."""
    values = criticals(stu, []) + criticals(ref, [])
    for v in values:
        r = realness(v)
        if r is False:
            return Verdict(False, f"{v} n'est pas réel")
        if r is None:
            raise Undecidable(f"impossible de savoir si {v} est réel")
    rank, m = pool(values)
    a, b = cells(stu, rank, m), cells(ref, rank, m)
    if a == b:
        return Verdict(True)
    missing = any(y and not x for x, y in zip(a, b))
    extra = any(x and not y for x, y in zip(a, b))
    if missing and extra:
        return Verdict(False, "ensemble différent")
    return Verdict(False, "il manque des solutions" if missing else "des solutions en trop")


# Families α + kT (k ∈ Z), compared through their residues modulo a common period, in units of π.

def family_ratio(alpha, period):
    a = attempt(lambda: sp.simplify(alpha / sp.pi), 4)
    t = attempt(lambda: sp.simplify(period / sp.pi), 4)
    if a is None or t is None or not a.is_Rational or not t.is_Rational or t == 0:
        raise Unsupported("famille de solutions hors de α + kT avec α et T multiples rationnels de π")
    return a, abs(t)


def residues(families, L):
    out = set()
    for a, t in families:
        n = L / t
        if not n.is_Integer or n > 2000:
            raise Unsupported("périodes incompatibles")
        for j in range(int(n)):
            out.add(sp.Mod(a + j * t, L))
    return out


def lcm_rational(values):
    L = None
    for t in values:
        L = t if L is None else sp.Rational(sp.ilcm(L.p * t.q, t.p * L.q), L.q * t.q)
    return L


def compare_families(stu, ref):
    if not stu and not ref:
        return Verdict(True)
    if not stu or not ref:
        return Verdict(False, "il manque des solutions" if ref else "des solutions en trop")
    s = [family_ratio(a, t) for a, t in stu]
    r = [family_ratio(a, t) for a, t in ref]
    L = lcm_rational([t for _, t in s + r])
    rs, rr = residues(s, L), residues(r, L)
    if rs == rr:
        return Verdict(True)
    if rs < rr:
        return Verdict(False, "il manque des solutions")
    if rs > rr:
        return Verdict(False, "des solutions en trop")
    return Verdict(False, "solutions différentes")


def in_families(p, families):
    """Whether the number p is one of the values α + kT."""
    for alpha, period in families:
        q = attempt(lambda: sp.simplify((p - alpha) / period), 4)
        if q is not None and q.is_Integer:
            return True
    return False


def distinct(values):
    out = []
    for v in values:
        r = [eq_const(v, w) for w in out]
        if True in r:
            continue
        if None in r:
            raise Undecidable(f"impossible de comparer {v} aux autres valeurs")
        out.append(v)
    return out


def compare_points(stu, ref, multiplicity=False):
    """Two lists of numbers, as sets (or multisets with multiplicity): Verdict."""
    if not multiplicity:
        stu, ref = distinct(stu), distinct(ref)
    left = list(ref)
    unmatched = []
    unknown = False
    for v in stu:
        for j, w in enumerate(left):
            r = eq_const(v, w)
            if r is True:
                del left[j]
                break
            if r is None:
                unknown = True
        else:
            unmatched.append(v)
    if not left and not unmatched:
        return Verdict(True)
    if unknown:
        return Verdict(None, "comparaison des valeurs non décidée")
    word = "racines" if multiplicity else "solutions"
    if left and unmatched:
        return Verdict(False, f"{word} différentes")
    if left:
        return Verdict(False, f"il manque des {word}" + (" (ou des multiplicités)" if multiplicity else ""))
    return Verdict(False, f"des {word} en trop" + (" (ou des multiplicités)" if multiplicity else ""))

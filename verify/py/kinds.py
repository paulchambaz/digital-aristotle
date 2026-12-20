"""The kinds of exercise: how each one finds its own solution, reads an answer and compares them.

An exercise is data written by the tutor (never code): its kind, its variables with their
domains, the formulas of its statement, the answer it claims, and optionally the form asked.
Registering it means: the solution is found again here from the statement alone, the claimed
answer must be equal to it, read as a student would type it, and wrong answers made from it must
be refused. Only then is the exercise kept and its statement, rendered from the same data, shown.
"""

import random
import re

import mpmath
import sympy as sp

import forms
from build import Env, expr, real_set, has_decimal, nodes, read_domain
from compare import (Verdict, Undecidable, Unsupported, attempt, eq, eq_const, value, UNDEF, nonreal,
                     compare_real, compare_families, compare_points, in_families, is_infinite, samples)
from latex import tex
from parse import Ambiguous, Unreadable, parse, strip_constant


class Refused(Exception):
    """The exercise cannot be kept: the message says why, in French, for the tutor."""


DNE = 'n_existe_pas'


def statement_domain(env, name):
    d = env.domains[name]
    if d == 'C':
        return r'\mathbb{C}'
    if d in ('Z', 'N', 'N*'):
        return {'Z': r'\mathbb{Z}', 'N': r'\mathbb{N}', 'N*': r'\mathbb{N}^*'}[d]
    if d == sp.S.Reals:
        return r'\mathbb{R}'
    return set_latex(d)


def set_latex(s):
    """A real set the French way: ]0 ; +∞[."""
    if s == sp.S.Reals:
        return r'\mathbb{R}'
    if isinstance(s, sp.Interval):
        lo = r'-\infty' if s.start == -sp.oo else sp.latex(s.start)
        hi = r'+\infty' if s.end == sp.oo else sp.latex(s.end)
        return (']' if s.left_open else '[') + lo + ' ; ' + hi + ('[' if s.right_open else ']')
    if isinstance(s, sp.Union):
        return r' \cup '.join(set_latex(a) for a in s.args)
    if isinstance(s, sp.Complement):
        return set_latex(s.args[0]) + r' \setminus ' + set_latex(s.args[1])
    if isinstance(s, sp.FiniteSet):
        return r'\left\{' + ' ; '.join(sp.latex(a) for a in s.args) + r'\right\}'
    return sp.latex(s)


class Kind:
    """What every kind shares. Subclasses define reference, read, compare, statement, mutations."""

    exact_value = False   # a decimal answer to an exact value is « approché », not « faux »
    solution = False      # answers are sets of solutions
    params = False

    def __init__(self, ex):
        self.ex = ex
        self.vars = ex.get('vars') or {}
        if not isinstance(self.vars, dict):
            raise Refused("« vars » doit associer chaque variable à son domaine, ex. {\"x\": \"R\"}")
        try:
            self.env = Env(self.vars)
        except (Unreadable, Ambiguous) as e:
            raise Refused(f"domaine illisible : {e}")
        self.data = ex.get('data') or {}
        self.form = ex.get('form') or None
        if self.form and self.form not in forms.FORMS:
            raise Refused(f"forme inconnue « {self.form} » ; formes possibles : {', '.join(forms.FORMS)}")

    def field(self, key, required=True):
        v = self.data.get(key)
        if v is None:
            if required:
                raise Refused(f"champ « data.{key} » manquant pour le type {self.ex['kind']}")
            return None
        if isinstance(v, (int, float)) and not isinstance(v, bool):
            if isinstance(v, float):
                raise Refused(f"« data.{key} » : écris les nombres en texte exact, pas en flottant")
            v = str(v)
        if not isinstance(v, str):
            raise Refused(f"« data.{key} » doit être une formule écrite en texte")
        return v

    def formula(self, key, required=True, **ctx):
        text = self.field(key, required)
        if text is None:
            return None
        try:
            return parse(text, self.env.context(**ctx))
        except (Unreadable, Ambiguous) as e:
            raise Refused(f"« data.{key} » illisible : {e}")

    def value_of(self, node):
        try:
            return expr(node, self.env)
        except (Unreadable, Ambiguous) as e:
            raise Refused(f"formule illisible : {e}")

    def var(self):
        if len(self.env.symbols) != 1:
            raise Refused("ce type d'exercice demande exactement une variable dans « vars »")
        name = next(iter(self.env.symbols))
        return name, self.env.symbols[name]

    def context(self):
        return self.env.context(solution=self.solution, params=self.params)

    def parse_answer(self, text):
        return parse(text, self.context())

    def build(self, node):
        return expr(node, self.env)

    def check_form(self, node):
        if not self.form:
            return True
        try:
            return forms.check(self.form, node, self.env)
        except Exception:
            return None

    def intro(self):
        text = self.ex.get('intro')
        return (text.strip() + ' ') if isinstance(text, str) and text.strip() else ''

    def extra_checks(self, ref):
        pass

    def mutations(self, ref, claimed):
        return []


def near_miss(stu, ref):
    """Whether a decimal answer is close to the exact one (a rounding, not a mistake)."""
    try:
        a, b = value(stu, None, 30), value(ref, None, 30)
        if a is None or b is None or a is UNDEF or b is UNDEF:
            return False
        return abs(a - b) <= mpmath.mpf('0.01') * (1 + abs(b))
    except Exception:
        return False


# value: compute, simplify, write in a form.

TEXTS = {
    'calculer': "Calculer ${E}$.",
    'simplifier': "Simplifier ${E}$.",
    'developper': "Développer ${E}$.",
    'factoriser': "Factoriser ${E}$.",
    'forme_algebrique': "Écrire ${E}$ sous forme algébrique.",
    'forme_exponentielle': "Écrire ${E}$ sous forme exponentielle.",
    'forme_trigonometrique': "Écrire ${E}$ sous forme trigonométrique.",
    'module': "Calculer le module de $z = {E}$.",
    'conjugue': "Donner le conjugué de $z = {E}$.",
    'partie_reelle': "Donner la partie réelle de $z = {E}$.",
    'partie_imaginaire': "Donner la partie imaginaire de $z = {E}$.",
    'probabilite': "Calculer la probabilité ${E}$.",
}
TRANSFORMS = {'module': sp.Abs, 'conjugue': sp.conjugate, 'partie_reelle': sp.re, 'partie_imaginaire': sp.im}


class Value(Kind):
    exact_value = True

    def reference(self):
        self.node = self.formula('expr')
        e = self.value_of(self.node)
        t = self.ex.get('texte') or 'calculer'
        if t not in TEXTS:
            raise Refused(f"texte inconnu « {t} » ; possibles : {', '.join(TEXTS)}")
        if t in TRANSFORMS:
            e = TRANSFORMS[t](e)
        if isinstance(e, sp.Basic) and e.has(sp.zoo, sp.nan):
            raise Refused("l'expression n'est pas définie")
        return e

    def compare(self, stu, ref):
        return eq(stu, ref, self.env)

    def statement(self):
        t = self.ex.get('texte') or 'calculer'
        text = TEXTS[t].replace('{E}', tex(self.node))
        doms = [f'${n} \\in {statement_domain(self.env, n)}$' for n in self.env.symbols]
        if doms:
            text = text[:-1] + ', pour ' + ' et '.join(doms) + '.'
        return self.intro() + text

    def mutations(self, ref, claimed):
        if isinstance(ref, (sp.MatrixBase, sp.Tuple)):
            return []
        out = [ref + 1]
        if ref != 0:
            out += [-ref, 2 * ref]
        return out


# solve: equations and inequations on a domain.

RELATIONS = {'=': sp.Eq, '<': sp.Lt, '>': sp.Gt, '<=': sp.Le, '>=': sp.Ge, '!=': sp.Ne}


class Solution:
    """A set of solutions: a tree of real pieces, families α + kT, or complex points."""

    def __init__(self, tree=None, families=None, points=None, complex_=False):
        self.tree = tree or ('pieces', [])
        self.families = families or []
        self.points = points or []
        self.complex = complex_

    def finite_points(self):
        if self.complex:
            return list(self.points)
        out = []
        stack = [self.tree]
        while stack:
            t = stack.pop()
            if t[0] == 'pieces':
                out += [p[1] for p in t[1] if p[0] == 'pt']
            else:
                stack += [t[1], t[2]]
        return out


def from_sympy(s, complex_):
    """The Solution of what solveset returned."""
    if complex_:
        if isinstance(s, sp.FiniteSet):
            return Solution(points=list(s.args), complex_=True)
        if s == sp.S.EmptySet:
            return Solution(complex_=True)
        raise Unsupported(f"ensemble de solutions complexes non fini : {s}")
    families = []

    def tree(s):
        if s == sp.S.EmptySet:
            return ('pieces', [])
        if s == sp.S.Reals:
            return ('pieces', [('iv', -sp.oo, sp.oo, True, True)])
        if isinstance(s, sp.FiniteSet):
            return ('pieces', [('pt', v) for v in s.args])
        if isinstance(s, sp.Interval):
            return ('pieces', [('iv', s.start, s.end, bool(s.left_open), bool(s.right_open))])
        if isinstance(s, sp.Union):
            out = ('pieces', [])
            for a in s.args:
                t = tree(a)
                out = ('union', out, t)
            return out
        if isinstance(s, sp.Complement):
            return ('minus', tree(s.args[0]), tree(s.args[1]))
        if isinstance(s, sp.Intersection):
            a, b = s.args[0], s.args[1:]
            out = tree(a)
            for x in b:
                out = ('inter', out, tree(x))
            return out
        if isinstance(s, sp.ImageSet) and s.base_sets == (sp.S.Integers,) or (
                isinstance(s, sp.ImageSet) and s.base_set == sp.S.Integers):
            lam = s.lamda
            n = lam.variables[0]
            e = lam.expr
            period = sp.diff(e, n)
            if period.free_symbols or sp.diff(e, n, 2) != 0:
                raise Unsupported(f"famille non linéaire : {s}")
            families.append((e.subs(n, 0), period))
            return ('pieces', [])
        raise Unsupported(f"ensemble de solutions que je ne sais pas comparer : {s}")

    t = tree(s)
    return Solution(tree=t, families=families)


class Solve(Kind):
    solution = True
    params = 'family'

    def relation(self):
        node = self.formula('equation')
        if node[0] != 'rel' or len(node[1]) != 3 or node[1][1] not in RELATIONS:
            raise Refused("« data.equation » doit être une seule égalité ou inégalité, ex. « x^2 = 1 »")
        lhs, op, rhs = node[1]
        return node, self.value_of(lhs), op, self.value_of(rhs)

    def reference(self):
        name, x = self.var()
        self.node, lhs, op, rhs = self.relation()
        self.x, self.lhs, self.op, self.rhs = x, lhs, op, rhs
        dom = self.env.domains[name]
        self.complex = dom == 'C'
        if dom in ('Z', 'N', 'N*'):
            raise Refused("résolution dans ℤ ou ℕ : pas encore vérifiable")
        domain = sp.S.Complexes if self.complex else dom
        if self.complex and op != '=':
            raise Refused("une inéquation se résout dans ℝ")
        rel = RELATIONS[op](lhs, rhs)
        s = attempt(lambda: sp.solveset(rel, x, domain), 15)
        if s is None:
            raise Refused("je n'arrive pas à résoudre cette équation (trop long ou trop difficile)")
        if s.has(sp.ConditionSet) or isinstance(s, sp.ConditionSet):
            raise Refused("je n'arrive pas à résoudre cette équation exactement")
        try:
            return from_sympy(s, self.complex)
        except Unsupported as e:
            raise Refused(str(e))

    def read(self, node, name):
        """The Solution a student wrote."""
        x = self.env.symbols[name]
        if node[0] == 'dne':
            raise Unreadable("« n'existe pas » ne décrit pas un ensemble de solutions")
        if self.complex:
            return Solution(points=self.complex_points(node, name), complex_=True)
        families = []
        tree = self.real_tree(node, name, families)
        return Solution(tree=tree, families=families)

    def complex_points(self, node, name):
        k = node[0]
        if k in ('or', 'points'):
            out = []
            for n in node[1]:
                out += self.complex_points(n, name)
            return out
        if k == 'empty':
            return []
        if k == 'union':
            return self.complex_points(node[1], name) + self.complex_points(node[2], name)
        if k == 'rel':
            items = node[1]
            if len(items) == 3 and items[1] == '=' and items[0] == ('sym', name):
                return self.complex_points(items[2], name)
            if len(items) == 3 and items[1] == '=' and items[2] == ('sym', name):
                return self.complex_points(items[0], name)
            if len(items) == 3 and items[1] == '∈' and items[0] == ('sym', name):
                return self.complex_points(items[2], name)
            raise Unreadable("dans ℂ, écris les solutions : z = … ou z = …, ou {… ; …}")
        if k == 'mult':
            return [v for v in self.complex_points(node[1], name) for _ in range(node[2])]
        return [self.constant(n) for n in expand_pm(node)]

    def constant(self, node):
        v = expr(node, self.env)
        if v.free_symbols:
            raise Unreadable("une solution ne doit pas contenir de variable")
        return v

    def real_tree(self, node, name, families):
        k = node[0]
        if k == 'or':
            out = ('pieces', [])
            for n in node[1]:
                out = ('union', out, self.real_tree(n, name, families))
            return out
        if k == 'and':
            out = None
            for n in node[1]:
                t = self.real_tree(n, name, families)
                out = t if out is None else ('inter', out, t)
            return out
        if k in ('union', 'inter', 'minus'):
            return (k, self.real_tree(node[1], name, families), self.real_tree(node[2], name, families))
        if k == 'empty':
            return ('pieces', [])
        if k == 'setconst':
            s = real_set(node, self.env)
            return from_sympy(s, False).tree
        if k == 'interval':
            lo, hi = expr(node[1], self.env), expr(node[2], self.env)
            if lo.free_symbols or hi.free_symbols:
                raise Unreadable("bornes d'intervalle non numériques")
            return ('pieces', [('iv', lo, hi, node[3] or lo == -sp.oo, node[4] or hi == sp.oo)])
        if k == 'points':
            out = ('pieces', [])
            for n in node[1]:
                out = ('union', out, self.real_tree(n, name, families))
            return out
        if k == 'rel':
            return self.relation_tree(node[1], name, families)
        if k == 'mult':
            return self.real_tree(node[1], name, families)
        return self.value_tree(node, families)

    def value_tree(self, node, families):
        pieces = []
        for n in expand_pm(node):
            if n[0] == 'mod':
                alpha, period = expr(n[1], self.env), expr(n[2], self.env)
                families.append((alpha, period))
                continue
            v = expr(n, self.env)
            params = [s for s in v.free_symbols if s.name in self.env.params]
            if params:
                if len(params) != 1:
                    raise Unreadable("une seule lettre entière par famille de solutions")
                kk = params[0]
                period = sp.diff(v, kk)
                if period.free_symbols or sp.diff(v, kk, 2) != 0:
                    raise Unreadable("famille de solutions attendue sous la forme α + kT")
                families.append((v.subs(kk, 0), period))
                continue
            if v.free_symbols:
                raise Unreadable("une solution ne doit pas contenir de variable")
            pieces.append(('pt', v))
        return ('pieces', pieces)

    def relation_tree(self, items, name, families):
        x = ('sym', name)
        if len(items) == 3 and items[1] == '∈' and items[0] == x:
            return self.real_tree(items[2], name, families)
        if len(items) == 3 and items[1] == '=':
            if items[0] == x:
                return self.value_tree(items[2], families)
            if items[2] == x:
                return self.value_tree(items[0], families)
        # Inequalities: a < x, x <= b, a < x < b, x != a.
        positions = [j for j in range(0, len(items), 2) if items[j] == x]
        if len(positions) != 1 or any(items[j] in ('=', '∈') for j in range(1, len(items), 2)):
            raise Unreadable("relation non comprise : écris x < …, … < x < …, x = … ou un intervalle")
        out = ('pieces', [('iv', -sp.oo, sp.oo, True, True)])
        p = positions[0]
        for j in range(1, len(items), 2):
            left, op, right = items[j - 1], items[j], items[j + 1]
            if left != x and right != x:
                raise Unreadable("chaque comparaison doit porter sur la variable")
            if left == x:
                bound, op = right, op
            else:
                bound, op = left, {'<': '>', '>': '<', '<=': '>=', '>=': '<=', '!=': '!='}[op]
            b = expr(bound, self.env)
            if b.free_symbols:
                raise Unreadable("borne non numérique")
            piece = {
                '<': ('iv', -sp.oo, b, True, True), '<=': ('iv', -sp.oo, b, True, False),
                '>': ('iv', b, sp.oo, True, True), '>=': ('iv', b, sp.oo, False, True),
            }.get(op)
            if op == '!=':
                out = ('minus', out, ('pieces', [('pt', b)]))
            else:
                out = ('inter', out, ('pieces', [piece]))
        return out

    def parse_answer(self, text):
        return parse(text, self.context())

    def build(self, node):
        name, _ = self.var()
        return self.read(node, name)

    def compare(self, stu, ref):
        try:
            if ref.complex:
                return compare_points(stu.points, ref.points)
            fam = compare_families(stu.families, ref.families)
            if fam.ok is not True:
                return fam
            # Points already counted by the families are not more.
            st, rt = absorb(stu.tree, stu.families), absorb(ref.tree, ref.families)
            return compare_real(st, rt)
        except Undecidable as e:
            return Verdict(None, str(e))
        except Unsupported as e:
            return Verdict(None, str(e))

    def statement(self):
        name, _ = self.var()
        return self.intro() + f"Résoudre dans ${statement_domain(self.env, name)}$ : ${tex(self.node)}$."

    def extra_checks(self, ref):
        x = self.x
        f = self.lhs - self.rhs
        for p in ref.finite_points():
            if self.op == '=':
                if eq_const(self.lhs.subs(x, p), self.rhs.subs(x, p)) is not True:
                    raise Refused(f"la solution trouvée {p} ne vérifie pas exactement l'équation")
        if ref.complex:
            return
        scan(self, ref, f)

    def mutations(self, ref, claimed):
        out = []
        pts = ref.finite_points()
        if ref.complex:
            if pts:
                out.append(Solution(points=pts[1:], complex_=True))
            out.append(Solution(points=pts + [sp.Integer(7) + sp.I], complex_=True))
            return out
        # A point of the set taken out, a point outside added: both must be refused.
        probes = pts + [sp.Rational(n, 7) for n in (1000003, -1000003, 1, -1, 22, -22, 3, 0)]
        inside = [p for p in probes if member(ref, float(sp.re(sp.N(p))))]
        outside = [p for p in probes if not member(ref, float(sp.re(sp.N(p))))]
        if inside:
            out.append(Solution(tree=('minus', ref.tree, ('pieces', [('pt', inside[0])])), families=ref.families))
        if outside:
            out.append(Solution(tree=('union', ref.tree, ('pieces', [('pt', outside[0])])), families=ref.families))
        if ref.families:
            out.append(Solution(tree=ref.tree, families=ref.families[1:] or [(ref.families[0][0] + sp.pi / 7, ref.families[0][1])]))
        return out


def absorb(tree, families):
    if not families:
        return tree
    if tree[0] == 'pieces':
        return ('pieces', [p for p in tree[1] if not (p[0] == 'pt' and in_families(p[1], families))])
    return (tree[0], absorb(tree[1], families), absorb(tree[2], families))


def expand_pm(node):
    """A tree with ± as the list of its values."""
    if node[0] == 'pm':
        out = []
        for n in expand_pm(node[1]):
            out += [('pos', n), ('neg', n)]
        return out
    for j, c in enumerate(node):
        if j and isinstance(c, tuple):
            variants = expand_pm(c)
            if len(variants) > 1:
                out = []
                for v in variants:
                    out += expand_pm(node[:j] + (v,) + node[j + 1:])
                return out
    return [node]


def member(sol, v):
    """Whether the float v is in the solution set, numerically (for the scans only)."""
    for alpha, period in sol.families:
        a, t = float(alpha), float(period)
        q = (v - a) / t
        if abs(q - round(q)) < 1e-6:
            return True

    def inside(tree):
        if tree[0] == 'pieces':
            for p in tree[1]:
                if p[0] == 'pt':
                    if abs(complex(sp.N(p[1], 20)).real - v) < 1e-6:
                        return True
                else:
                    lo = -1e300 if p[1] == -sp.oo else float(sp.re(sp.N(p[1], 20)))
                    hi = 1e300 if p[2] == sp.oo else float(sp.re(sp.N(p[2], 20)))
                    if lo - 1e-9 <= v <= hi + 1e-9:
                        return True
            return False
        a, b = inside(tree[1]), inside(tree[2])
        return {'union': a or b, 'inter': a and b, 'minus': a and not b}[tree[0]]
    return inside(sol.tree)


def scan(kind, ref, f):
    """Look for what solveset may have missed: roots of an equation, points of an inequation."""
    x = kind.x
    dom = kind.env.domains[str(x)]
    fn = attempt(lambda: sp.lambdify(x, f, 'mpmath'), 4)
    if fn is None:
        return
    mpmath.mp.dps = 30

    def at(v):
        try:
            if dom.contains(sp.Float(v, 20)) != sp.true:
                return None
            r = fn(mpmath.mpf(v))
            if isinstance(r, mpmath.mpc):
                if abs(r.imag) > 1e-12:
                    return None
                r = r.real
            return r
        except Exception:
            return None

    lo, hi, n = -50.0, 50.0, 4001
    grid = [lo + (hi - lo) * j / (n - 1) for j in range(n)]
    try:
        if kind.op == '=':
            prev = None
            for v in grid:
                y = at(v)
                if y is None:
                    prev = None
                    continue
                if prev is not None and prev[1] * y < 0:
                    a, b, ya = prev[0], v, prev[1]
                    for _ in range(80):
                        m = (a + b) / 2
                        ym = at(m)
                        if ym is None:
                            break
                        if ya * ym <= 0:
                            b = m
                        else:
                            a, ya = m, ym
                    r = (a + b) / 2
                    yr = at(r)
                    if yr is not None and abs(yr) < 1e-8 and not member(ref, r):
                        raise Refused(f"une solution vers x ≈ {r:.6g} n'est pas dans l'ensemble trouvé : exercice refusé par prudence")
                prev = (v, y)
        else:
            rel = {'<': lambda y: y < 0, '>': lambda y: y > 0, '<=': lambda y: y <= 0,
                   '>=': lambda y: y >= 0, '!=': lambda y: y != 0}[kind.op]
            rng = random.Random(7)
            for _ in range(300):
                v = rng.uniform(lo, hi)
                y = at(v)
                if y is None or abs(y) < 1e-9:
                    continue
                if rel(y) != member(ref, v):
                    raise Refused(f"en x ≈ {v:.6g}, l'ensemble trouvé et l'inéquation ne s'accordent pas : exercice refusé par prudence")
    finally:
        mpmath.mp.dps = 80


# derivative and antiderivative.

class Derivative(Kind):
    def reference(self):
        name, x = self.var()
        self.node = self.formula('expr')
        f = self.value_of(self.node)
        d = attempt(lambda: sp.diff(f, x), 10)
        if d is None:
            raise Refused("dérivée impossible à calculer")
        return d

    def compare(self, stu, ref):
        return eq(stu, ref, self.env)

    def statement(self):
        name, _ = self.var()
        return self.intro() + (f"Calculer la dérivée de $f({name}) = {tex(self.node)}$ "
                               f"sur ${statement_domain(self.env, name)}$.")

    def mutations(self, ref, claimed):
        _, x = self.var()
        return [ref + 1, ref + x, 2 * ref] if ref != 0 else [ref + 1, ref + x]


class Antiderivative(Kind):
    def reference(self):
        name, x = self.var()
        self.node = self.formula('expr')
        self.f = self.value_of(self.node)
        if self.env.domains[name] == 'C':
            raise Refused("une primitive se cherche sur un intervalle de ℝ")
        return self.f

    def parse_answer(self, text):
        return parse(strip_constant(text), self.context())

    def compare(self, stu, ref):
        name, x = self.var()
        if not stu.free_symbols <= {x}:
            return Verdict(False, "la primitive ne doit dépendre que de " + name)
        for p in samples(self.env, [x]):
            v, v2 = value(stu, p, 30), value(stu, p, 60)
            if v is UNDEF or v2 is UNDEF:
                return Verdict(False, f"n'est pas définie en {name} = {p[x]}, sur l'intervalle demandé", 'DOMAINE')
            if v is not None and v2 is not None and nonreal(v, v2):
                return Verdict(False, f"n'est pas réelle en {name} = {p[x]}", 'DOMAINE')
        d = attempt(lambda: sp.diff(stu, x), 6)
        if d is None:
            return Verdict(None, "dérivée de la réponse impossible à calculer")
        r = eq(d, ref, self.env)
        if r.ok is False:
            return Verdict(False, "sa dérivée n'est pas la fonction donnée")
        return r

    def statement(self):
        name, _ = self.var()
        return self.intro() + (f"Donner une primitive de $f({name}) = {tex(self.node)}$ "
                               f"sur ${statement_domain(self.env, name)}$.")

    def mutations(self, ref, claimed):
        _, x = self.var()
        return [claimed + x, 2 * claimed + x] if claimed != 0 else [x]


# limit.

class Limit(Kind):
    def reference(self):
        name, x = self.var()
        self.node = self.formula('expr')
        self.point_node = self.formula('point')
        f = self.value_of(self.node)
        a = self.value_of(self.point_node)
        self.direction = self.data.get('dir') or '±'
        if self.direction not in ('+', '-', '±'):
            raise Refused("« data.dir » vaut +, - ou ±")

        def lim(d):
            r = attempt(lambda: sp.limit(f, x, a, d), 15)
            if r is None or isinstance(r, sp.Limit) or (isinstance(r, sp.Basic) and r.has(sp.Limit)):
                raise Refused("limite impossible à calculer exactement")
            if isinstance(r, sp.AccumBounds):
                return DNE
            if r == sp.zoo or r == sp.nan:
                raise Refused("limite non déterminée (∞ sans signe)")
            return r
        if a in (sp.oo, -sp.oo) or self.direction != '±':
            return lim('-' if (a == sp.oo or self.direction == '-') else '+')
        left, right = lim('-'), lim('+')
        if DNE in (left, right):
            return DNE
        same = left == right if (is_infinite(left) or is_infinite(right)) else eq_const(left, right)
        if same is None:
            raise Refused("impossible de comparer les limites à gauche et à droite")
        return left if same else DNE

    def build(self, node):
        if node[0] == 'dne':
            return DNE
        return expr(node, self.env)

    def compare(self, stu, ref):
        if ref is DNE or stu is DNE:
            return Verdict(stu is ref, '' if stu is ref else ("la limite n'existe pas" if ref is DNE else "la limite existe"))
        if stu.free_symbols:
            return Verdict(False, "une limite ne dépend pas de la variable")
        if is_infinite(stu) or is_infinite(ref):
            return Verdict(stu == ref, '' if stu == ref else "valeur différente")
        r = eq_const(stu, ref)
        return Verdict(r, '' if r is not False else "valeur différente")

    def statement(self):
        name, _ = self.var()
        a = tex(self.point_node)
        if self.point_node == ('const', 'oo') or self.point_node[0] == 'pos':
            a = r'+\infty' if 'infty' in a else a
        side = {'+': '^{+}', '-': '^{-}', '±': ''}[self.direction]
        return self.intro() + f"Calculer $\\displaystyle\\lim_{{{name} \\to {a}{side}}} {tex(self.node)}$."

    def mutations(self, ref, claimed):
        if ref is DNE:
            return [sp.Integer(0), sp.oo]
        return [DNE] + ([ref + 1] if not is_infinite(ref) else [-ref])


# roots of a polynomial, with or without multiplicity.

class Roots(Kind):
    solution = True

    def reference(self):
        name, x = self.var()
        self.node = self.formula('poly')
        p = self.value_of(self.node)
        try:
            P = sp.Poly(p, x)
        except sp.PolynomialError:
            raise Refused("« data.poly » doit être un polynôme")
        if P.degree() < 1:
            raise Refused("polynôme constant")
        self.complex = self.env.domains[name] == 'C'
        rs = attempt(lambda: sp.roots(P, multiple=True), 15)
        if rs is None or len(rs) != P.degree() or any(isinstance(r, sp.CRootOf) for r in rs):
            raise Refused("je ne trouve pas toutes les racines exactement")
        if self.complex:
            return rs
        out = []
        for r in rs:
            im = attempt(lambda: sp.simplify(sp.im(sp.expand_complex(r))), 5)
            if im is None:
                raise Refused(f"impossible de savoir si {r} est réelle")
            if im == 0:
                out.append(r)
        return out

    def build(self, node):
        out = []
        for n in flatten_list(node):
            m = 1
            if n[0] == 'mult':
                n, m = n[1], n[2]
            for v in expand_pm(n):
                c = expr(v, self.env)
                if c.free_symbols:
                    raise Unreadable("une racine ne contient pas la variable")
                out += [c] * m
        return out

    def compare(self, stu, ref):
        try:
            return compare_points(stu, ref, bool(self.ex.get('multiplicity')))
        except Undecidable as e:
            return Verdict(None, str(e))

    def statement(self):
        name, _ = self.var()
        where = statement_domain(self.env, name)
        mult = " avec leur multiplicité" if self.ex.get('multiplicity') else ""
        return self.intro() + f"Donner les racines dans ${where}$ de $P({name}) = {tex(self.node)}${mult}."

    def mutations(self, ref, claimed):
        out = [ref[1:], ref + [sp.Integer(1000003)]]
        if self.ex.get('multiplicity') and ref:
            out.append(ref + [ref[0]])
        return out


def flatten_list(node):
    if node[0] in ('or', 'points'):
        out = []
        for n in node[1]:
            out += flatten_list(n)
        return out
    if node[0] == 'empty':
        return []
    if node[0] == 'rel' and len(node[1]) == 3 and node[1][1] == '=' and node[1][0][0] == 'sym':
        return flatten_list(node[1][2])
    return [node]


# argument of a complex number, modulo 2π.

class Argument(Kind):
    def reference(self):
        self.node = self.formula('z')
        z = self.value_of(self.node)
        if z.free_symbols:
            raise Refused("« data.z » doit être un nombre")
        if eq_const(z, sp.Integer(0)) is not False:
            raise Refused("0 n'a pas d'argument")
        theta = attempt(lambda: sp.simplify(sp.arg(z)), 10)
        if theta is None or theta.has(sp.arg):
            raise Refused("argument impossible à calculer exactement")
        return theta

    def compare(self, stu, ref):
        if stu.free_symbols:
            return Verdict(False, "un argument est un nombre")
        q = attempt(lambda: sp.simplify((stu - ref) / (2 * sp.pi)), 6)
        if q is not None and q.is_Integer:
            return Verdict(True)
        if q is not None and q.is_Rational:
            return Verdict(False, "pas le même angle modulo 2π")
        v, v2 = value((stu - ref) / (2 * sp.pi), None, 30), value((stu - ref) / (2 * sp.pi), None, 60)
        if v is None or v2 is None or v is UNDEF or v2 is UNDEF:
            return Verdict(None, "comparaison non décidée")
        d1, d2 = abs(v.real - mpmath.nint(v.real)), abs(v2.real - mpmath.nint(v2.real))
        if d1 > mpmath.mpf('1e-15') and d2 > mpmath.mpf('1e-15') and abs(v.imag) < 1e-20:
            return Verdict(False, "pas le même angle modulo 2π")
        return Verdict(None, "égalité modulo 2π non démontrée")

    def statement(self):
        return self.intro() + f"Donner un argument de $z = {tex(self.node)}$."

    def mutations(self, ref, claimed):
        return [ref + sp.pi, -ref + sp.pi / 3, ref + sp.pi / 2]


# approximate value, with a declared tolerance.

class Approx(Kind):
    def reference(self):
        tol = self.ex.get('tol') or self.data.get('tol')
        if not tol:
            raise Refused("« tol » manquant, ex. « 10^-3 »")
        try:
            self.tol_node = parse(str(tol), self.env.context())
            self.tol = expr(self.tol_node, self.env)
        except (Unreadable, Ambiguous) as e:
            raise Refused(f"« tol » illisible : {e}")
        if not (self.tol.is_positive and self.tol.is_number):
            raise Refused("« tol » doit être un nombre positif")
        if 'equation' in self.data:
            return self.root()
        self.node = self.formula('expr')
        e = self.value_of(self.node)
        if e.free_symbols:
            raise Refused("« data.expr » doit être un nombre")
        v = value(e, None, 50)
        if v is None or v is UNDEF or abs(v.imag) > 1e-30:
            raise Refused("valeur impossible à calculer")
        return sp.Float(mpmath.nstr(v.real, 45), 45)

    def root(self):
        name, x = self.var()
        self.node = self.formula('equation')
        if self.node[0] != 'rel' or len(self.node[1]) != 3 or self.node[1][1] != '=':
            raise Refused("« data.equation » : une seule égalité")
        dom = self.env.domains[name]
        if not isinstance(dom, sp.Interval) or not (dom.start.is_finite and dom.end.is_finite):
            raise Refused("la variable doit avoir un intervalle borné comme domaine, ex. « [0;1] »")
        f = self.value_of(self.node[1][0]) - self.value_of(self.node[1][2])
        fn = sp.lambdify(x, f, 'mpmath')
        mpmath.mp.dps = 50
        try:
            a, b = float(dom.start), float(dom.end)
            n = 2001
            grid = [a + (b - a) * j / (n - 1) for j in range(n)]
            vals = []
            for v in grid:
                try:
                    y = fn(mpmath.mpf(v))
                    vals.append((v, y.real if isinstance(y, mpmath.mpc) else y))
                except Exception:
                    raise Refused("fonction non définie sur tout l'intervalle")
            changes = [(p, q) for p, q in zip(vals, vals[1:]) if p[1] * q[1] < 0 or q[1] == 0]
            if len(changes) != 1:
                raise Refused(f"il faut exactement une solution sur l'intervalle, j'en vois {len(changes)}")
            (lo, ylo), (hi, yhi) = changes[0]
            r = mpmath.findroot(lambda t: fn(t), (mpmath.mpf(lo), mpmath.mpf(hi)), solver='anderson')
            if abs(fn(r)) > mpmath.mpf('1e-40'):
                raise Refused("racine mal localisée")
            return sp.Float(mpmath.nstr(r, 45), 45)
        finally:
            mpmath.mp.dps = 80

    def compare(self, stu, ref):
        if stu.free_symbols:
            return Verdict(False, "un nombre est attendu")
        v = value(stu, None, 50)
        if v is None or v is UNDEF:
            return Verdict(None, "valeur impossible à évaluer")
        if abs(v.imag) > 1e-30:
            return Verdict(False, "un réel est attendu")
        d = abs(v.real - mpmath.mpf(str(ref)))
        t = mpmath.mpf(sp.N(self.tol, 50)._mpf_)
        if d <= t * (1 - mpmath.mpf('1e-6')):
            return Verdict(True)
        if d > t * (1 + mpmath.mpf('1e-6')):
            return Verdict(False, "hors de la précision demandée")
        return Verdict(None, "à la limite de la précision demandée")

    def statement(self):
        t = tex(self.tol_node)
        if 'equation' in self.data:
            name, _ = self.var()
            return self.intro() + (f"Donner une valeur approchée à ${t}$ près de la solution de "
                                   f"${tex(self.node)}$ sur ${statement_domain(self.env, name)}$.")
        return self.intro() + f"Donner une valeur approchée de ${tex(self.node)}$ à ${t}$ près."

    def mutations(self, ref, claimed):
        return [ref + 3 * self.tol, ref - 3 * self.tol]


# matrices.

class Matrix(Kind):
    solution = False

    def reference(self):
        self.op = self.data.get('op')
        ops = ('det', 'inverse', 'rank', 'eigen', 'product', 'transpose', 'power')
        if self.op not in ops:
            raise Refused(f"« data.op » parmi {', '.join(ops)}")
        self.node = self.formula('A')
        A = self.value_of(self.node)
        if not isinstance(A, sp.MatrixBase):
            raise Refused("« data.A » doit être une matrice [[…], […]]")
        self.A = A
        if self.op == 'det':
            return A.det()
        if self.op == 'rank':
            return sp.Integer(A.rank(simplify=True))
        if self.op == 'transpose':
            return A.T
        if self.op == 'inverse':
            d = sp.simplify(A.det())
            if d == 0:
                return DNE
            return sp.simplify(A.inv())
        if self.op == 'eigen':
            ev = attempt(lambda: A.eigenvals(), 15)
            if ev is None or any(isinstance(r, sp.CRootOf) for r in ev):
                raise Refused("valeurs propres impossibles à trouver exactement")
            return [r for r, m in ev.items() for _ in range(m)]
        if self.op == 'product':
            self.node_b = self.formula('B')
            B = self.value_of(self.node_b)
            if not isinstance(B, sp.MatrixBase) or A.shape[1] != B.shape[0]:
                raise Refused("« data.B » : matrice de taille compatible")
            return A * B
        n = self.field('n')
        try:
            n = int(n)
        except ValueError:
            raise Refused("« data.n » : un entier")
        self.n = n
        return A ** n

    def parse_answer(self, text):
        return parse(text, self.env.context(solution=self.op == 'eigen'))

    def build(self, node):
        if node[0] == 'dne':
            return DNE
        if self.op == 'eigen':
            return Roots.build(self, node)
        return expr(node, self.env)

    def compare(self, stu, ref):
        if ref is DNE or stu is DNE:
            return Verdict(stu is ref, '' if stu is ref else ("la matrice n'est pas inversible" if ref is DNE else "la matrice est inversible"))
        if self.op == 'eigen':
            try:
                return compare_points(stu, ref, bool(self.ex.get('multiplicity')))
            except Undecidable as e:
                return Verdict(None, str(e))
        return eq(stu, ref, self.env)

    def statement(self):
        A = tex(self.node)
        text = {
            'det': f"Calculer le déterminant de $A = {A}$.",
            'rank': f"Donner le rang de $A = {A}$.",
            'transpose': f"Donner la transposée de $A = {A}$.",
            'inverse': f"Calculer l'inverse de $A = {A}$, s'il existe.",
            'eigen': f"Donner les valeurs propres de $A = {A}$" + (" avec leur multiplicité." if self.ex.get('multiplicity') else "."),
            'product': f"Calculer $AB$ pour $A = {A}$ et $B = {tex(self.node_b) if self.op == 'product' else ''}$.",
            'power': f"Calculer $A^{{{getattr(self, 'n', '')}}}$ pour $A = {A}$.",
        }[self.op]
        return self.intro() + text

    def mutations(self, ref, claimed):
        if ref is DNE:
            return [sp.eye(self.A.shape[0])]
        if self.op == 'eigen':
            return [ref[1:], ref + [sp.Integer(1000003)]]
        if isinstance(ref, sp.MatrixBase):
            m = ref.as_mutable()
            m[0, 0] += 1
            return [m, DNE] if self.op == 'inverse' else [m]
        return [ref + 1]


# linear systems.

class LinearSystem(Kind):
    def reference(self):
        unknowns = self.data.get('unknowns') or list(self.env.symbols)
        if not isinstance(unknowns, list) or any(u not in self.env.symbols for u in unknowns):
            raise Refused("« data.unknowns » : la liste des inconnues, déclarées dans « vars »")
        self.unknowns = [self.env.symbols[u] for u in unknowns]
        eqs = self.data.get('equations')
        if not isinstance(eqs, list) or not eqs:
            raise Refused("« data.equations » : la liste des équations")
        self.nodes = []
        self.eqs = []
        for j, text in enumerate(eqs):
            try:
                node = parse(str(text), self.env.context())
            except (Unreadable, Ambiguous) as e:
                raise Refused(f"équation {j + 1} illisible : {e}")
            if node[0] != 'rel' or len(node[1]) != 3 or node[1][1] != '=':
                raise Refused(f"équation {j + 1} : une égalité")
            self.nodes.append(node)
            self.eqs.append(sp.Eq(self.value_of(node[1][0]), self.value_of(node[1][2])))
        try:
            self.Am, self.bm = sp.linear_eq_to_matrix([e.lhs - e.rhs for e in self.eqs], self.unknowns)
        except Exception:
            raise Refused("le système n'est pas linéaire")
        sol = sp.linsolve((self.Am, self.bm), self.unknowns)
        return sol

    def context(self):
        return self.env.context(solution=True, params='any', tuples=True)

    def build(self, node):
        if node[0] == 'empty':
            return 'empty'
        if node[0] == 'and' or node[0] == 'rel':
            items = node[1] if node[0] == 'and' else [node]
            values = {}
            for it in items:
                if it[0] != 'rel' or len(it[1]) != 3 or it[1][1] != '=' or it[1][0][0] != 'sym':
                    raise Unreadable("écris x = … et y = … ou (…, …)")
                values[it[1][0][1]] = expr(it[1][2], self.env)
            if set(values) != {u.name for u in self.unknowns}:
                raise Unreadable("donne la valeur de chaque inconnue")
            return sp.Tuple(*[values[u.name] for u in self.unknowns])
        if node[0] == 'points' and len(node[1]) == 1:
            node = node[1][0]
        v = expr(node, self.env)
        if not isinstance(v, sp.Tuple):
            raise Unreadable("un n-uplet (…, …) est attendu")
        return v

    def compare(self, stu, ref):
        if ref == sp.S.EmptySet or stu == 'empty':
            same = (ref == sp.S.EmptySet) == (stu == 'empty')
            return Verdict(same, '' if same else ("le système n'a pas de solution" if ref == sp.S.EmptySet else "le système a des solutions"))
        n = len(self.unknowns)
        if len(stu) != n:
            return Verdict(False, f"{n} composantes attendues")
        # The unknowns written in the answer, like sympy's (1 - y, y), are parameters too.
        fresh = {u: sp.Symbol('param_' + u.name) for u in self.unknowns}
        stu = sp.Tuple(*[c.subs(fresh) for c in stu])
        params = sorted(set().union(*[c.free_symbols for c in stu]), key=lambda s: s.name)
        try:
            M = sp.Matrix(list(stu))
            p = M.subs({t: 0 for t in params})
            vs = [M.diff(t) for t in params]
            for v in vs:
                if any(c.free_symbols & set(params) for c in v):
                    return Verdict(False, "la solution doit être affine en ses paramètres")
            rest = sp.simplify(M - p - sum((v * t for v, t in zip(vs, params)), sp.zeros(n, 1)))
            if rest != sp.zeros(n, 1):
                return Verdict(False, "la solution doit être affine en ses paramètres")
            if sp.simplify(self.Am * p - self.bm) != sp.zeros(self.Am.shape[0], 1):
                return Verdict(False, "ne vérifie pas le système")
            for v in vs:
                if sp.simplify(self.Am * v) != sp.zeros(self.Am.shape[0], 1):
                    return Verdict(False, "ne vérifie pas le système pour toute valeur du paramètre")
            dim = n - self.Am.rank(simplify=True)
            got = sp.Matrix.hstack(*vs).rank(simplify=True) if vs else 0
            if got != dim:
                return Verdict(False, "il manque des solutions" if got < dim else "paramètres en trop")
            return Verdict(True)
        except Exception as e:
            return Verdict(None, f"comparaison non décidée ({type(e).__name__})")

    def statement(self):
        rows = r' \\ '.join(tex(n) for n in self.nodes)
        names = ', '.join(u.name for u in self.unknowns)
        return self.intro() + f"Résoudre le système $\\begin{{cases}} {rows} \\end{{cases}}$ d'inconnues ${names}$."

    def mutations(self, ref, claimed):
        if ref == sp.S.EmptySet:
            return [sp.Tuple(*[sp.Integer(0)] * len(self.unknowns))]
        out = ['empty']
        sol = list(ref)[0]
        out.append(sp.Tuple(*[c + 1 for c in sol]))
        return out


KINDS = {
    'value': Value, 'solve': Solve, 'derivative': Derivative, 'antiderivative': Antiderivative,
    'limit': Limit, 'roots': Roots, 'argument': Argument, 'approx': Approx, 'matrix': Matrix,
    'linsys': LinearSystem,
}


def kind_of(ex):
    if not isinstance(ex, dict):
        raise Refused("l'exercice est un objet JSON")
    k = ex.get('kind')
    if k not in KINDS:
        raise Refused(f"type inconnu « {k} » ; types possibles : {', '.join(KINDS)}")
    if not isinstance(ex.get('answer'), str) or not ex['answer'].strip():
        raise Refused("« answer » : la réponse attendue, écrite comme un élève l'écrirait")
    return KINDS[k](ex)


def judge(k, ref, text):
    """The verdict on one answer: dict with verdict, forme_ok, note, raison."""
    try:
        node = k.parse_answer(text)
        stu = k.build(node)
    except Ambiguous as e:
        return {'verdict': 'indetermine', 'note': 'PARSE', 'raison': f"écriture ambiguë : {e}"}
    except Unreadable as e:
        return {'verdict': 'indetermine', 'note': 'PARSE', 'raison': f"écriture non comprise : {e}"}
    except (Undecidable, Unsupported) as e:
        return {'verdict': 'indetermine', 'note': 'PARSE', 'raison': str(e)}
    v = k.compare(stu, ref)
    out = {'verdict': {True: 'juste', False: 'faux', None: 'indetermine'}[v.ok], 'raison': v.reason, 'note': v.note}
    if v.ok is False and k.exact_value and has_decimal(node) and isinstance(stu, sp.Basic) and isinstance(ref, sp.Basic) \
            and not stu.free_symbols and not ref.free_symbols and near_miss(stu, ref):
        out = {'verdict': 'indetermine', 'note': 'APPROCHE',
               'raison': "valeur approchée : la valeur exacte est demandée"}
    if v.ok is True:
        f = k.check_form(node)
        out['forme_ok'] = f is True
        if f is not True:
            out['note'] = 'FORME'
            out['raison'] = f"valeur juste, mais pas sous la {forms.FORMS[k.form]}"
    return out


def register(ex):
    """The exercise checked: dict with ok, enonce, raison."""
    k = kind_of(ex)
    ref = k.reference()
    v = judge(k, ref, ex['answer'])
    if v['verdict'] != 'juste':
        raise Refused(f"la réponse donnée ne correspond pas à la solution que je trouve ({v['verdict']}"
                      + (f" : {v['raison']}" if v.get('raison') else '') + ")")
    # The answer of a drawn exercise is a formula of its parameters, not worked out: its form is not
    # the student's to match.
    if v.get('forme_ok') is False and 'params_values' not in ex:
        raise Refused(f"la réponse donnée n'est pas écrite sous la {forms.FORMS[k.form]}")
    k.extra_checks(ref)
    node = k.parse_answer(ex['answer'])
    claimed = k.build(node)
    for wrong in k.mutations(ref, claimed):
        r = k.compare(wrong, ref)
        if r.ok is True:
            raise Refused("le vérificateur accepterait aussi une réponse fausse pour cet exercice : reformule-le")
    return {'ok': True, 'enonce': k.statement()}


def check(ex, text):
    k = kind_of(ex)
    try:
        ref = k.reference()
    except Refused as e:
        return {'verdict': 'indetermine', 'note': 'EXERCICE', 'raison': str(e)}
    return judge(k, ref, text)


def render(ex):
    k = kind_of(ex)
    k.reference()
    return {'enonce': k.statement()}


# Banks of exercises with parameters: « {a} » in any text is replaced by a drawn value.

def instantiate(template, seed):
    rng = random.Random(seed)
    params = template.get('params') or {}
    values = {}
    for name, spec in params.items():
        if not re.fullmatch(r'[a-z][a-z0-9_]*', name):
            raise Refused(f"paramètre « {name} » : lettres minuscules")
        if isinstance(spec, list):
            values[name] = str(rng.choice(spec))
            continue
        lo, hi = int(spec.get('min', -9)), int(spec.get('max', 9))
        exclude = set(int(e) for e in spec.get('exclude', []))
        choices = [n for n in range(lo, hi + 1) if n not in exclude]
        if not choices:
            raise Refused(f"paramètre « {name} » sans valeur possible")
        values[name] = str(rng.choice(choices))

    def fill(x):
        if isinstance(x, str):
            def sub(m):
                v = values.get(m.group(1))
                if v is None:
                    raise Refused(f"paramètre « {m.group(1)} » non déclaré")
                return '(' + v + ')' if v.startswith('-') else v
            return re.sub(r'\{([a-z][a-z0-9_]*)\}', sub, x)
        if isinstance(x, list):
            return [fill(y) for y in x]
        if isinstance(x, dict):
            return {k: fill(v) for k, v in x.items() if k != 'params'}
        return x
    out = fill(template)
    out['params_values'] = values
    return tidy(out)


def tidy(x):
    """What drawing parameters leaves: « + (-4) » is « - 4 », « 1x » is « x »."""
    if isinstance(x, str):
        # Not before a power or a factorial: - (-3)^2 is -9.
        x = re.sub(r'\+\s*\(-([^()]+)\)(?!\s*[\^!²³])', r'- \1', x)
        x = re.sub(r'-\s*\(-([^()]+)\)(?!\s*[\^!²³])', r'+ \1', x)
        x = re.sub(r'(^|[\s+\-*/(=;,{])1\s*(?=[a-zA-Zπ(√])(?!n\b)', r'\1', x)
        return x
    if isinstance(x, list):
        return [tidy(y) for y in x]
    if isinstance(x, dict):
        return {k: tidy(v) if k != 'params_values' else v for k, v in x.items()}
    return x


def draw(template, seed, tries=6):
    """An exercise of a bank, verified: dict with ok, exercise, enonce, raison."""
    last = None
    for j in range(tries):
        ex = instantiate(template, seed * 1000 + j)
        try:
            r = register(ex)
            return {'ok': True, 'exercise': ex, 'enonce': r['enonce']}
        except Refused as e:
            last = str(e)
            if not template.get('params'):
                break
    return {'ok': False, 'raison': last}

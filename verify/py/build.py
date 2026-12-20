"""Turns the trees of parse.py into sympy objects, and domains into symbols with assumptions."""

import sympy as sp

from parse import Ambiguous, Unreadable, Context, parse

MAX_EXPONENT = 10000


class Env:
    """The symbols of one exercise: each declared variable with what its domain says of it."""

    def __init__(self, variables=None):
        self.domains = {}   # name -> sympy Set (real) or 'C', 'Z', 'N', 'N*'
        self.symbols = {}   # name -> Symbol
        self.params = {}    # name -> Symbol (integer for families)
        for name, domain in (variables or {}).items():
            self.declare(name, domain)

    def declare(self, name, domain):
        dom = read_domain(domain)
        self.domains[name] = dom
        if dom == 'C':
            sym = sp.Symbol(name)
        elif dom in ('Z', 'N', 'N*'):
            sym = sp.Symbol(name, integer=True, nonnegative=dom == 'N' or None, positive=dom == 'N*' or None)
        else:
            assume = {'real': True}
            if dom.is_subset(sp.Interval.open(0, sp.oo)):
                assume = {'positive': True}
            elif dom.is_subset(sp.Interval(0, sp.oo)):
                assume = {'nonnegative': True}
            elif dom.is_subset(sp.Interval.open(-sp.oo, 0)):
                assume = {'negative': True}
            sym = sp.Symbol(name, **assume)
        self.symbols[name] = sym

    @property
    def real(self):
        return all(d != 'C' for d in self.domains.values())

    def context(self, **kw):
        kw.setdefault('real', self.real)
        return Context(variables=list(self.symbols), **kw)

    def param(self, name, integer=True):
        if name not in self.params:
            self.params[name] = sp.Symbol(name, integer=True) if integer else sp.Symbol(name, real=True)
        return self.params[name]


SET_NAMES = {
    'R': sp.S.Reals, 'R+': sp.Interval(0, sp.oo), 'R+*': sp.Interval.open(0, sp.oo),
    'R*+': sp.Interval.open(0, sp.oo), 'R-': sp.Interval(-sp.oo, 0), 'R-*': sp.Interval.open(-sp.oo, 0),
    'R*-': sp.Interval.open(-sp.oo, 0), 'R*': sp.Complement(sp.S.Reals, sp.FiniteSet(0)),
}


def read_domain(text):
    """'R', 'C', 'Z', 'N', 'N*', 'R+*', 'R\\{1}', ']0;+∞[' … as a sympy Set, or a name for C, Z, N."""
    text = (text or 'R').strip()
    if text in ('C', 'ℂ'):
        return 'C'
    if text in ('Z', 'ℤ', 'N', 'ℕ', 'N*', 'ℕ*'):
        return {'ℤ': 'Z', 'ℕ': 'N', 'ℕ*': 'N*'}.get(text, text)
    node = parse(text, Context(solution=True))
    s = real_set(node, Env())
    if not isinstance(s, sp.Set) or not s.is_subset(sp.S.Reals):
        raise Unreadable(f"domaine inconnu « {text} »")
    return s


def real_set(node, env):
    """A set tree (intervals, points, R…) as a sympy Set of reals."""
    kind = node[0]
    if kind == 'setconst':
        if node[1] in SET_NAMES:
            return SET_NAMES[node[1]]
        raise Unreadable(f"ensemble « {node[1]} » inattendu ici")
    if kind == 'empty':
        return sp.S.EmptySet
    if kind == 'interval':
        lo, hi = expr(node[1], env), expr(node[2], env)
        return sp.Interval(lo, hi, node[3] or lo == -sp.oo, node[4] or hi == sp.oo)
    if kind == 'points':
        return sp.FiniteSet(*[expr(n, env) for n in node[1]])
    if kind in ('union', 'inter', 'minus'):
        a, b = real_set(node[1], env), real_set(node[2], env)
        return {'union': sp.Union, 'inter': sp.Intersection, 'minus': sp.Complement}[kind](a, b)
    raise Unreadable("ensemble attendu")


FUNCTIONS = {
    'sin': sp.sin, 'cos': sp.cos, 'tan': sp.tan, 'cot': sp.cot, 'sec': sp.sec, 'csc': sp.csc,
    'asin': sp.asin, 'acos': sp.acos, 'atan': sp.atan, 'sinh': sp.sinh, 'cosh': sp.cosh, 'tanh': sp.tanh,
    'asinh': sp.asinh, 'acosh': sp.acosh, 'atanh': sp.atanh, 'exp': sp.exp, 'log': sp.log,
    'log10': lambda a: sp.log(a, 10), 'sqrt': sp.sqrt, 'abs': sp.Abs, 're': sp.re, 'im': sp.im,
    'arg': sp.arg, 'conj': sp.conjugate, 'floor': sp.floor, 'ceiling': sp.ceiling,
    'factorial': sp.factorial,
}
TWO = {'binomial': sp.binomial, 'gcd': sp.gcd, 'lcm': sp.lcm}


def nodes(node):
    """Every subtree of a tree, itself first."""
    yield node
    for c in node[1:]:
        if isinstance(c, tuple):
            yield from nodes(c)
        elif isinstance(c, list):
            for x in c:
                if isinstance(x, tuple):
                    yield from nodes(x)
                elif isinstance(x, list):
                    for y in x:
                        yield from nodes(y)


def has_decimal(node):
    return any(n[0] == 'num' and n[2] for n in nodes(node))


def expr(node, env):
    """One value: a sympy expression, Matrix or Tuple."""
    kind = node[0]
    if kind == 'num':
        return sp.Rational(node[1])
    if kind == 'sym':
        return env.symbols[node[1]]
    if kind == 'param':
        return env.param(node[1])
    if kind == 'const':
        return {'pi': sp.pi, 'e': sp.E, 'i': sp.I, 'oo': sp.oo}[node[1]]
    if kind == 'paren':
        return expr(node[1], env)
    if kind == 'neg':
        return -expr(node[1], env)
    if kind == 'pos':
        return expr(node[1], env)
    if kind == 'add':
        return expr(node[1], env) + expr(node[2], env)
    if kind == 'sub':
        return expr(node[1], env) - expr(node[2], env)
    if kind == 'mul':
        return expr(node[1], env) * expr(node[2], env)
    if kind == 'div':
        b = expr(node[2], env)
        if b == 0:
            raise Unreadable("division par zéro")
        return expr(node[1], env) / b
    if kind == 'pow':
        return power(expr(node[1], env), expr(node[2], env), env)
    if kind == 'mod':
        a, b = expr(node[1], env), expr(node[2], env)
        if a.is_integer and b.is_integer:
            return sp.Mod(a, b)
        raise Unreadable("« mod » entre des entiers seulement")
    if kind == 'abs':
        return sp.Abs(expr(node[1], env))
    if kind == 'sqrt':
        return sp.sqrt(expr(node[1], env))
    if kind == 'cbrt':
        a = expr(node[1], env)
        if a.is_real or env.real:
            return sp.real_root(a, 3)
        raise Ambiguous("« ∛ » d'un complexe : écris (…)^(1/3) pour la racine principale")
    if kind == 'call':
        name, args = node[1], [expr(a, env) for a in node[2]]
        if name in TWO:
            if len(args) != 2:
                raise Unreadable(f"{name} attend deux arguments")
            return TWO[name](*args)
        if name == 'det':
            return args[0].det()
        if name == 'trace':
            return args[0].trace()
        if len(args) != 1:
            raise Unreadable(f"{name} attend un seul argument")
        return FUNCTIONS[name](args[0])
    if kind == 'tuple':
        return sp.Tuple(*[expr(n, env) for n in node[1]])
    if kind == 'matrix':
        return sp.Matrix([[expr(n, env) for n in row] for row in node[1]])
    raise Unreadable("valeur attendue")


def power(base, exp, env):
    if exp.is_Integer and abs(exp) > MAX_EXPONENT:
        raise Unreadable("exposant trop grand")
    if base.is_number and exp.is_number and base.is_Integer and exp.is_Integer and exp > 0:
        if abs(base) > 1 and exp * sp.log(abs(base), 10) > 2000:
            raise Unreadable("nombre trop grand")
    # (-8)^(1/3) is a complex number for sympy, -2 for a student working in R.
    if env.real and exp.is_Rational and not exp.is_Integer and exp.q % 2 == 1 and base.is_nonnegative is not True:
        raise Ambiguous("puissance fractionnaire d'un nombre peut-être négatif : écris ∛(…) pour la racine cubique réelle")
    return base ** exp

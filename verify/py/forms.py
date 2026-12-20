"""Whether an answer is written in the form asked, read on its tree as written (not computed)."""

import sympy as sp

from build import expr, nodes, has_decimal
from compare import attempt, eq_const

FORMS = {
    'algebrique': "forme algébrique a + ib",
    'exponentielle': "forme exponentielle r·e^(iθ) avec r > 0",
    'trigonometrique': "forme trigonométrique r(cos θ + i sin θ) avec r > 0",
    'fraction_irreductible': "fraction irréductible",
    'factorisee_R': "forme factorisée dans ℝ",
    'factorisee_C': "forme factorisée dans ℂ",
    'developpee': "forme développée",
    'exacte': "valeur exacte, sans décimale",
}


def unparen(node):
    while node[0] == 'paren':
        node = node[1]
    return node


def has_i(node):
    return any(n == ('const', 'i') for n in nodes(node))


def real_constant(node, env):
    """A real number written without i (√2/2, 3, -π…)."""
    if has_i(node) or any(n[0] in ('sym', 'param') for n in nodes(node)):
        return False
    try:
        v = expr(node, env)
    except Exception:
        return False
    return v.is_real is True


def terms(node, sign=1, top=True):
    """The terms of a sum as written, with their sign (a sum in parentheses is one term)."""
    if top:
        node = unparen(node)
    if node[0] == 'add':
        return terms(node[1], sign, False) + terms(node[2], sign, False)
    if node[0] == 'sub':
        return terms(node[1], sign, False) + terms(node[2], -sign, False)
    if node[0] == 'neg':
        return terms(node[1], -sign, False)
    if node[0] == 'pos':
        return terms(node[1], sign, False)
    return [(sign, node)]


def factors(node):
    node = unparen(node)
    if node[0] == 'mul':
        return factors(node[1]) + factors(node[2])
    if node[0] == 'neg':
        return [('num', '-1', False)] + factors(node[1])
    return [node]


def imaginary_term(node, env):
    """b·i, i·b, bi/c, i: a real b times i."""
    node = unparen(node)
    if node == ('const', 'i'):
        return True
    if node[0] == 'div':
        return imaginary_term(node[1], env) and real_constant(node[2], env)
    fs = factors(node)
    with_i = [f for f in fs if f == ('const', 'i')]
    rest = [f for f in fs if f != ('const', 'i')]
    return len(with_i) == 1 and all(real_constant(f, env) for f in rest)


def algebraic(node, env):
    ts = terms(node)
    reals = [t for _, t in ts if not has_i(t)]
    imags = [t for _, t in ts if has_i(t)]
    return len(reals) <= 1 and len(imags) <= 1 and all(real_constant(t, env) for t in reals) and all(imaginary_term(t, env) for t in imags)


def exp_of_i(node, env):
    """e^(iθ) or exp(iθ): θ, or None."""
    node = unparen(node)
    if node[0] == 'pow' and unparen(node[1]) == ('const', 'e'):
        arg = unparen(node[2])
    elif node[0] == 'call' and node[1] == 'exp':
        arg = unparen(node[2][0])
    else:
        return None
    if arg[0] == 'div':
        top = imaginary_part(arg[1], env)
        if top is None or not real_constant(arg[2], env):
            return None
        return ('div', top, arg[2])
    return imaginary_part(arg, env)


def imaginary_part(node, env):
    """θ when node is iθ (θ real, written without i)."""
    node = unparen(node)
    if node == ('const', 'i'):
        return ('num', '1', False)
    fs = factors(node)
    with_i = [f for f in fs if f == ('const', 'i')]
    rest = [f for f in fs if f != ('const', 'i')]
    if len(with_i) != 1 or not rest or not all(real_constant(f, env) for f in rest):
        return None
    out = rest[0]
    for f in rest[1:]:
        out = ('mul', out, f)
    return out


def exponential(node, env):
    node = unparen(node)
    fs = factors(node)
    exps = [f for f in fs if exp_of_i(f, env) is not None]
    rest = [f for f in fs if exp_of_i(f, env) is None]
    if len(exps) != 1 or not all(real_constant(f, env) for f in rest):
        return False
    r = sp.Integer(1)
    for f in rest:
        r *= expr(f, env)
    return r.is_positive is True


def trigonometric(node, env):
    node = unparen(node)
    fs = factors(node)
    sums = [f for f in fs if unparen(f)[0] in ('add', 'sub')]
    rest = [f for f in fs if unparen(f)[0] not in ('add', 'sub')]
    if len(sums) != 1 or not all(real_constant(f, env) for f in rest):
        return False
    r = sp.Integer(1)
    for f in rest:
        r *= expr(f, env)
    if r.is_positive is not True:
        return False
    ts = terms(sums[0])
    if len(ts) != 2 or any(s < 0 for s, _ in ts):
        return False
    (_, c), (_, s) = ts
    c = unparen(c)
    if not (c[0] == 'call' and c[1] == 'cos'):
        return False
    sf = factors(s)
    sins = [f for f in sf if f[0] == 'call' and f[1] == 'sin']
    if len(sins) != 1 or [f for f in sf if f not in sins] != [('const', 'i')]:
        return False
    t1, t2 = expr(c[2][0], env), expr(sins[0][2][0], env)
    return t1.is_real is True and eq_const(t1, t2) is True


def irreducible_fraction(node, env):
    node = unparen(node)
    if node[0] == 'neg':
        node = unparen(node[1])
    if node[0] == 'num':
        return not node[2]
    if node[0] == 'div':
        a, b = unparen(node[1]), unparen(node[2])
        if a[0] == 'neg':
            a = unparen(a[1])
        if a[0] != 'num' or b[0] != 'num' or a[2] or b[2]:
            return False
        p, q = int(a[1]), int(b[1])
        return q > 1 and sp.gcd(p, q) == 1
    return False


def factored(value, var_symbols, field):
    if not var_symbols:
        return False
    x = var_symbols[0]
    parts = sp.Mul.make_args(value)
    for part in parts:
        base, e = part.as_base_exp()
        if not base.free_symbols:
            continue
        try:
            p = sp.Poly(base, x)
        except sp.PolynomialError:
            return False
        if p.degree() == 1:
            continue
        if field == 'C':
            return False
        if p.degree() == 2:
            a, b, c = p.all_coeffs()
            if (b * b - 4 * a * c).is_negative is True:
                continue
        return False
    return True


def check(form, node, env):
    """True when the answer is written in the form, False when not, None when unknown form."""
    if form is None:
        return True
    if form not in FORMS:
        return None
    if form == 'exacte':
        return not has_decimal(node)
    if form == 'developpee':
        return developed(node)
    if form == 'algebrique':
        return algebraic(node, env)
    if form == 'exponentielle':
        return exponential(node, env)
    if form == 'trigonometrique':
        return trigonometric(node, env)
    if form == 'fraction_irreductible':
        return irreducible_fraction(node, env)
    value = expr(node, env)
    symbols = [env.symbols[n] for n in env.symbols]
    if form in ('factorisee_R', 'factorisee_C'):
        return factored(value, symbols, form[-1])
    if form == 'developpee':
        return developed(node)
    return None


def developed(node):
    """No product or power of a sum, as written."""
    def sum_(n):
        return unparen(n)[0] in ('add', 'sub')
    for n in nodes(node):
        if n[0] in ('mul', 'div') and (sum_(n[1]) or (n[0] == 'mul' and sum_(n[2]))):
            return False
        if n[0] == 'pow' and sum_(n[1]):
            return False
    return True

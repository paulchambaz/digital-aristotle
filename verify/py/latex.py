"""LaTeX of a tree of parse.py, as it was written: nothing is computed, nothing reordered."""

FUNCS = {
    'sin': r'\sin', 'cos': r'\cos', 'tan': r'\tan', 'cot': r'\operatorname{cotan}', 'sec': r'\sec',
    'csc': r'\csc', 'asin': r'\arcsin', 'acos': r'\arccos', 'atan': r'\arctan', 'sinh': r'\operatorname{sh}',
    'cosh': r'\operatorname{ch}', 'tanh': r'\operatorname{th}', 'asinh': r'\operatorname{argsh}',
    'acosh': r'\operatorname{argch}', 'atanh': r'\operatorname{argth}', 'exp': r'\exp', 'log': r'\ln',
    'log10': r'\log_{10}', 're': r'\operatorname{Re}', 'im': r'\operatorname{Im}', 'arg': r'\arg',
    'floor': r'\operatorname{E}', 'ceiling': r'\operatorname{ceil}', 'gcd': r'\operatorname{pgcd}',
    'lcm': r'\operatorname{ppcm}', 'det': r'\det', 'trace': r'\operatorname{tr}',
}
SETS = {'R': r'\mathbb{R}', 'C': r'\mathbb{C}', 'Z': r'\mathbb{Z}', 'N': r'\mathbb{N}', 'Q': r'\mathbb{Q}'}
RELS = {'=': '=', '<': '<', '>': '>', '<=': r'\leq', '>=': r'\geq', '!=': r'\neq', '∈': r'\in'}

# Binding of each kind of node, to know where parentheses are needed.
PREC = {'or': 1, 'and': 2, 'rel': 5, 'union': 7, 'inter': 7, 'minus': 7, 'add': 10, 'sub': 10,
        'mul': 20, 'div': 20, 'mod': 20, 'neg': 25, 'pos': 25, 'pm': 25, 'pow': 30}


def prec(node):
    return PREC.get(node[0], 100)


def wrap(node, at_least):
    s = tex(node)
    return r'\left(' + s + r'\right)' if prec(node) < at_least else s


def num(text):
    return text.replace('.', '{,}')


def tex(node):
    k = node[0]
    if k == 'num':
        return num(node[1])
    if k in ('sym', 'param'):
        name = node[1]
        greek = {'theta': r'\theta', 'alpha': r'\alpha', 'beta': r'\beta', 'lambda': r'\lambda', 'mu': r'\mu',
                 'omega': r'\omega', 'phi': r'\varphi', 'λ': r'\lambda', 'θ': r'\theta', 'μ': r'\mu'}
        return greek.get(name, name if len(name) == 1 else r'\mathrm{' + name + '}')
    if k == 'const':
        return {'pi': r'\pi', 'e': r'\mathrm{e}', 'i': r'\mathrm{i}', 'oo': r'\infty'}[node[1]]
    if k == 'paren':
        return r'\left(' + tex(node[1]) + r'\right)'
    if k == 'neg':
        return '-' + wrap(node[1], 26)
    if k == 'pos':
        return '+' + wrap(node[1], 26)
    if k == 'pm':
        return r'\pm ' + wrap(node[1], 26)
    if k == 'add':
        right = node[2]
        if right[0] == 'pm':
            return tex(node[1]) + r' \pm ' + wrap(right[1], 11)
        return tex(node[1]) + ' + ' + wrap(right, 10)
    if k == 'sub':
        return tex(node[1]) + ' - ' + wrap(node[2], 11)
    if k == 'mul':
        a, b = node[1], node[2]
        left = wrap(a, 20)
        right = wrap(b, 21)
        # 2x, 2\pi, x\sin x without a sign; 2 \times 3 between two numbers.
        if b[0] == 'num' or (b[0] in ('neg', 'pos')) or (a[0] in ('num',) and b[0] == 'num'):
            return left + r' \times ' + right
        return left + ' ' + right
    if k == 'div':
        return r'\frac{' + tex(strip(node[1])) + '}{' + tex(strip(node[2])) + '}'
    if k == 'pow':
        base = node[1]
        b = tex(base)
        if prec(base) <= 30 or base[0] in ('call',) or (base[0] == 'num' and base[1].startswith('-')):
            b = r'\left(' + b + r'\right)'
        return '{' + b + '}^{' + tex(strip(node[2])) + '}'
    if k == 'mod':
        return wrap(node[1], 20) + r' \pmod{' + tex(node[2]) + '}'
    if k == 'abs':
        return r'\left|' + tex(node[1]) + r'\right|'
    if k == 'sqrt':
        return r'\sqrt{' + tex(strip(node[1])) + '}'
    if k == 'cbrt':
        return r'\sqrt[3]{' + tex(strip(node[1])) + '}'
    if k == 'call':
        name, args = node[1], node[2]
        inner = ', '.join(tex(strip(a)) for a in args)
        if name == 'sqrt':
            return r'\sqrt{' + inner + '}'
        if name == 'abs':
            return r'\left|' + inner + r'\right|'
        if name == 'conj':
            return r'\overline{' + inner + '}'
        if name == 'factorial':
            return wrap(args[0], 31) + '!'
        if name == 'binomial':
            return r'\binom{' + tex(args[0]) + '}{' + tex(args[1]) + '}'
        if name == 'exp':
            return r'\mathrm{e}^{' + inner + '}'
        return FUNCS.get(name, r'\operatorname{' + name + '}') + r'\left(' + inner + r'\right)'
    if k == 'tuple':
        return r'\left(' + ', '.join(tex(x) for x in node[1]) + r'\right)'
    if k == 'matrix':
        rows = r' \\ '.join(' & '.join(tex(x) for x in row) for row in node[1])
        return r'\begin{pmatrix} ' + rows + r' \end{pmatrix}'
    if k == 'points':
        return r'\left\{' + ' ; '.join(tex(x) for x in node[1]) + r'\right\}'
    if k == 'interval':
        lo, hi = node[1], node[2]
        return (']' if node[3] else '[') + tex(lo) + ' ; ' + tex(hi) + ('[' if node[4] else ']')
    if k == 'setconst':
        name = node[1]
        base, rest = SETS.get(name[0], name[0]), name[1:]
        sign = ''.join({'+': '+', '-': '-', '*': '*'}[c] for c in rest)
        return base + ('^{' + sign.replace('*', r'\ast') + '}' if sign else '')
    if k == 'empty':
        return r'\varnothing'
    if k in ('union', 'inter', 'minus'):
        op = {'union': r' \cup ', 'inter': r' \cap ', 'minus': r' \setminus '}[k]
        return wrap(node[1], 7) + op + wrap(node[2], 8)
    if k == 'rel':
        items = node[1]
        out = tex(items[0])
        for j in range(1, len(items), 2):
            out += ' ' + RELS[items[j]] + ' ' + tex(items[j + 1])
        return out
    if k == 'or':
        return r' \text{ ou } '.join(tex(x) for x in node[1])
    if k == 'and':
        return r' \text{ et } '.join(tex(x) for x in node[1])
    if k == 'mult':
        return tex(node[1]) + r' \text{ (multiplicité ' + str(node[2]) + ')}'
    if k == 'dne':
        return r'\text{n\'existe pas}'
    raise ValueError(k)


def strip(node):
    """Parentheses that a fraction bar or a root already make."""
    return node[1] if node[0] == 'paren' else node

"""Reads mathematics as a French student types it, without ever calling eval.

The result is a small tree of tuples (see the node kinds below), turned into sympy by build.py,
into LaTeX by latex.py, and inspected as written by forms.py. Whatever could be read two ways
raises Ambiguous, whatever cannot be read raises Unreadable: the verdict is then
« indéterminé », never « faux ».

Nodes:
    ('num', text, decimal)        a number, exact: '1.5' is 3/2, decimal says it was written so
    ('sym', name)                 a declared variable
    ('param', name)               an integer parameter of a family (k) or of a system (t)
    ('const', 'pi'|'e'|'i'|'oo')
    ('add', a, b) ('sub', a, b) ('mul', a, b) ('div', a, b) ('pow', a, b) ('mod', a, b)
    ('neg', a) ('pos', a) ('pm', a)
    ('call', name, [args]) ('abs', a) ('sqrt', a) ('cbrt', a)
    ('paren', a)                  written between parentheses (kept for the forms and the LaTeX)
    ('tuple', [items]) ('matrix', [[items]])
    ('points', [items]) ('interval', lo, hi, lo_open, hi_open) ('setconst', name) ('empty',)
    ('union', a, b) ('inter', a, b) ('minus', a, b)
    ('rel', [a, op, b, op, c...])  x = 3, -1 < x < 3, x ∈ S
    ('or', [items]) ('and', [items])
    ('mult', a, n)                a value with its multiplicity (« 2 double »)
    ('dne',)                      « n'existe pas »
"""

import re
import unicodedata

MAX_LENGTH = 600
MAX_DEPTH = 40


class Unreadable(Exception):
    """The text is not mathematics this parser knows."""


class Ambiguous(Exception):
    """The text can be read two ways; the message says how to write it."""


FUNCS = {
    'sin': 'sin', 'cos': 'cos', 'tan': 'tan', 'tg': 'tan', 'cot': 'cot', 'cotan': 'cot',
    'sec': 'sec', 'csc': 'csc', 'cosec': 'csc',
    'arcsin': 'asin', 'asin': 'asin', 'arccos': 'acos', 'acos': 'acos', 'arctan': 'atan', 'atan': 'atan',
    'sinh': 'sinh', 'sh': 'sinh', 'cosh': 'cosh', 'ch': 'cosh', 'tanh': 'tanh', 'th': 'tanh',
    'argsh': 'asinh', 'arcsinh': 'asinh', 'asinh': 'asinh', 'argch': 'acosh', 'arccosh': 'acosh',
    'acosh': 'acosh', 'argth': 'atanh', 'arctanh': 'atanh', 'atanh': 'atanh',
    'exp': 'exp', 'ln': 'log', 'log': 'log', 'log10': 'log10', 'lg': 'log10',
    'sqrt': 'sqrt', 'racine': 'sqrt', 'cbrt': 'cbrt', 'abs': 'abs',
    're': 're', 'Re': 're', 'im': 'im', 'Im': 'im', 'arg': 'arg', 'conj': 'conj', 'conjugate': 'conj',
    'floor': 'floor', 'ent': 'floor', 'ceil': 'ceiling', 'fact': 'factorial', 'factorial': 'factorial',
    'binom': 'binomial', 'binomial': 'binomial', 'pgcd': 'gcd', 'gcd': 'gcd', 'ppcm': 'lcm', 'lcm': 'lcm',
    'det': 'det', 'tr': 'trace',
}
CONSTS = {'pi': 'pi', 'π': 'pi', 'e': 'e', 'i': 'i', 'inf': 'oo', 'oo': 'oo', 'infini': 'oo'}
SETCONSTS = {'R', 'C', 'Z', 'N', 'Q'}
WORDS = {'ou': 'OU', 'or': 'OU', 'et': 'ET', 'and': 'ET', 'mod': 'MOD', 'modulo': 'MOD',
         'simple': ('MULT', 1), 'double': ('MULT', 2), 'triple': ('MULT', 3), 'quadruple': ('MULT', 4)}

SUPERSCRIPTS = str.maketrans({'⁰': '0', '¹': '1', '²': '2', '³': '3', '⁴': '4', '⁵': '5', '⁶': '6',
                              '⁷': '7', '⁸': '8', '⁹': '9', '⁻': '-'})


def normalize(text):
    """The same text with one spelling for each sign."""
    if len(text) > MAX_LENGTH:
        raise Unreadable(f"réponse trop longue (plus de {MAX_LENGTH} caractères)")
    # Superscripts first: NFKC would turn x² into x2.
    text = re.sub(r'([⁻⁰¹²³⁴⁵⁶⁷⁸⁹]+)', lambda m: '^(' + m.group(1).translate(SUPERSCRIPTS) + ')', text)
    text = unicodedata.normalize('NFKC', text)
    for a, b in [('−', '-'), ('–', '-'), ('—', '-'), ('×', '*'), ('·', '*'), ('⋅', '*'), ('÷', '/'),
                 ('**', '^'), ('≤', '<='), ('⩽', '<='), ('≥', '>='), ('⩾', '>='), ('≠', '!='),
                 ('=<', '<='), ('=>', '>='), ('∖', '\\'), ('’', "'"), (' ', ' '), (' ', ' '),
                 ('+-', '±'), ('+/-', '±'), ('→', '->')]:
        text = text.replace(a, b)
    return text.strip()


def decimal_commas(text, tuples=False):
    """Commas between two digits written without space: decimal or separator?

    With a semicolon in the text, the commas are decimal; without brackets at all, too. Inside
    parentheses or braces, without semicolon, « {1,5} » could be a set of two numbers or one
    number: it is ambiguous. Inside square brackets alone it is a separator: [1,5] is an interval.
    """
    if not re.search(r'\d,\d', text):
        return text
    has_semicolon = ';' in text
    out = []
    stack = []
    for j, c in enumerate(text):
        if c in '({':
            stack.append(c)
        elif c in ')}':
            if stack:
                stack.pop()
        if c == ',' and 0 < j < len(text) - 1 and text[j - 1].isdigit() and text[j + 1].isdigit():
            if has_semicolon or not re.search(r'[\[\]{}()]', text):
                out.append('.')
                continue
            if stack and not (tuples and stack[-1] == '('):
                raise Ambiguous("la virgule dans « " + text[max(0, j - 3):j + 4] + " » : écris 1,5 avec un "
                                "point-virgule entre les éléments ({1,5 ; 2}) ou des espaces ({1, 5})")
            out.append(',')
            continue
        out.append(c)
    return ''.join(out)


TOKEN = re.compile(r"""
    (?P<space>\s+)
  | (?P<num>\d+(?:\.\d+)?)
  | (?P<name>log_?10|[A-Za-zα-ωΑ-Ω_]+)
  | (?P<op><=|>=|!=|->|[-+*/^()\[\]{};,|=<>±√∛∞∅∪∩\\∈!'])
""", re.VERBOSE)


class Tok:
    __slots__ = ('kind', 'value', 'space')

    def __init__(self, kind, value, space):
        self.kind, self.value, self.space = kind, value, space

    def __repr__(self):
        return f'{self.kind}:{self.value}'


class Context:
    """What names mean in one exercise.

    variables: the declared names; params: which undeclared letters are parameters, False, 'family'
    (k, n, p of « π/4 + kπ ») or 'any' (the t of a system); solution: whether sets, relations and ±
    are expected; tuples: whether (1,5) is a pair rather than an ambiguous number.
    """

    def __init__(self, variables=(), params=False, solution=False, real=True, tuples=False):
        self.variables = list(variables)
        self.params = params
        self.solution = solution
        self.real = real
        self.tuples = tuples


def split_name(word, ctx):
    """A run of letters as names: xy is x then y when both are declared, sinx is sin x."""
    if word in ctx.variables:
        return [('sym', word)]
    if word in WORDS:
        return [('word', WORDS[word])]
    if word in FUNCS:
        return [('func', FUNCS[word])]
    if word in CONSTS:
        return [('const', CONSTS[word])]
    if word in SETCONSTS and word not in ctx.variables:
        return [('setconst', word)]
    if word == 'U':
        return [('op', '∪')]
    out = []
    p = 0
    names = ([(v, 'sym') for v in ctx.variables] + [(f, 'func') for f in FUNCS] + [(c, 'const') for c in CONSTS])
    names.sort(key=lambda n: -len(n[0]))
    while p < len(word):
        for name, kind in names:
            if word.startswith(name, p):
                if kind == 'func':
                    out.append(('func', FUNCS[name]))
                elif kind == 'const':
                    out.append(('const', CONSTS[name]))
                else:
                    out.append(('sym', name))
                p += len(name)
                break
        else:
            letter = word[p]
            if ctx.params == 'family' and letter in 'knp':
                out.append(('param', letter))
                p += 1
            elif ctx.params == 'any' and letter.isalpha() and letter not in CONSTS:
                out.append(('param', letter))
                p += 1
            else:
                raise Unreadable(f"je ne connais pas « {word} »")
    return out


def tokenize(text, ctx):
    toks = []
    pos = 0
    space = False
    while pos < len(text):
        m = TOKEN.match(text, pos)
        if not m:
            raise Unreadable(f"caractère inattendu « {text[pos]} »")
        pos = m.end()
        kind = m.lastgroup
        value = m.group(kind)
        if kind == 'space':
            space = True
            continue
        if kind == 'num':
            if len(value) > 1000:
                raise Unreadable("nombre trop grand")
            toks.append(Tok('num', value, space))
        elif kind == 'name':
            value = 'log10' if value in ('log_10', 'log10') else value
            for k, v in split_name(value, ctx):
                toks.append(Tok(k, v, space))
                space = False
        else:
            if value == '∞':
                toks.append(Tok('const', 'oo', space))
            elif value == '∅':
                toks.append(Tok('empty', '∅', space))
            else:
                toks.append(Tok('op', value, space))
        space = False
    return toks


IMPLICIT_START = ('num', 'sym', 'param', 'const', 'func')


class Parser:
    def __init__(self, toks, ctx):
        self.toks = toks
        self.i = 0
        self.ctx = ctx
        self.abs_depth = 0
        self.no_congruence = 0
        self.depth = 0

    def peek(self, k=0):
        j = self.i + k
        return self.toks[j] if j < len(self.toks) else None

    def next(self):
        t = self.peek()
        if t is None:
            raise Unreadable("écriture incomplète")
        self.i += 1
        return t

    def expect(self, *values):
        t = self.next()
        if t.kind != 'op' or t.value not in values:
            raise Unreadable(f"« {' ou '.join(values)} » attendu")
        return t

    def is_op(self, t, *values):
        return t is not None and t.kind == 'op' and t.value in values

    def starts_implicit(self, t):
        if t is None:
            return False
        if t.kind in IMPLICIT_START:
            return True
        if t.kind == 'op' and t.value in ('(', '√', '∛'):
            return True
        if t.kind == 'op' and t.value == '|' and self.abs_depth == 0:
            return True
        return False

    def glued(self, operand):
        """Whether a factor follows right after the operand of /, ^ or √, without a space: 1/2x, e^2x, √2x.

        With a space (1/2 x, e^x sin(x)) or a parenthesis after ((x-1)^2(x+2)), the product is read
        the usual way. After a parenthesized operand (e^(2x)y) too.
        """
        t = self.peek()
        if operand[0] == 'paren' or not self.starts_implicit(t) or t.space:
            return False
        return not self.is_op(t, '(')

    def lbp(self, t):
        if t is None:
            return 0
        if t.kind == 'word':
            if t.value == 'OU':
                return 1
            if t.value == 'ET':
                return 2
            if t.value == 'MOD':
                return 20
            if isinstance(t.value, tuple):
                return 35
        if t.kind == 'op':
            v = t.value
            if v in ('=', '<', '>', '<=', '>=', '!=', '∈'):
                return 5
            if v == '[' and not self.no_congruence:
                return 6
            if v in ('∪', '∩', '\\'):
                return 7
            if v in ('+', '-', '±'):
                return 10
            if v in ('*', '/'):
                return 20
            if v == '^':
                return 30
            if v == '!':
                return 40
            if v == '|':
                return 0 if self.abs_depth > 0 else 20
        if self.starts_implicit(t):
            return 20
        return 0

    def parse(self, rbp=0):
        self.depth += 1
        if self.depth > MAX_DEPTH:
            raise Unreadable("expression trop imbriquée")
        left = self.nud(self.next())
        while self.lbp(self.peek()) > rbp:
            left = self.led(self.peek(), left)
        self.depth -= 1
        return left

    # Prefix positions.
    def nud(self, t):
        if t.kind == 'num':
            return ('num', t.value, '.' in t.value)
        if t.kind == 'sym':
            return ('sym', t.value)
        if t.kind == 'param':
            return ('param', t.value)
        if t.kind == 'const':
            return ('const', t.value)
        if t.kind == 'empty':
            return ('empty',)
        if t.kind == 'setconst':
            return self.setconst(t.value)
        if t.kind == 'func':
            return self.call(t.value)
        if t.kind == 'word':
            raise Unreadable("mot inattendu")
        v = t.value
        if v == '-':
            return ('neg', self.parse(25))
        if v == '+':
            return ('pos', self.parse(25))
        if v == '±':
            if not self.ctx.solution:
                raise Ambiguous("« ± » donne deux valeurs : écris-les toutes les deux")
            return ('pm', self.parse(25))
        if v == '(':
            return self.paren()
        if v == '{':
            return self.braces()
        if v == '[':
            if self.is_op(self.peek(), '['):
                return self.matrix()
            return self.interval(False)
        if v == ']':
            return self.interval(True)
        if v == '|':
            self.abs_depth += 1
            inner = self.parse(0)
            self.abs_depth -= 1
            self.expect('|')
            return ('abs', inner)
        if v in ('√', '∛'):
            kind = 'sqrt' if v == '√' else 'cbrt'
            nxt = self.peek()
            if self.is_op(nxt, '('):
                self.next()
                arg = self.paren_inner()
                return (kind, ('paren', arg))
            arg = self.atom()
            if self.glued(arg) or (self.is_op(self.peek(), '^') and not self.peek().space):
                raise Ambiguous(f"« {v} » suivi de plusieurs facteurs : écris {v}(…) avec des parenthèses")
            return (kind, arg)
        raise Unreadable(f"« {v} » inattendu")

    def atom(self):
        t = self.next()
        if t.kind in ('num', 'sym', 'param', 'const'):
            return self.nud(t)
        if self.is_op(t, '(', '|', '√', '∛'):
            return self.nud(t)
        raise Unreadable("valeur attendue")

    def setconst(self, name):
        # R+*, R-, R*, N*, Z* written right after the letter.
        suffix = ''
        while True:
            t = self.peek()
            if t is not None and t.kind == 'op' and t.value in ('+', '-', '*') and not t.space and len(suffix) < 2:
                after = self.peek(1)
                # R - {1} is a difference, not R-: only a sign with nothing after it, or before *.
                if t.value in ('+', '-') and after is not None and not (self.is_op(after, '*', ')', ']', '[', ';', ',', '\\', '∪', '∩', '}') or after.kind == 'word'):
                    break
                suffix += t.value
                self.next()
            else:
                break
        return ('setconst', name + suffix)

    def call(self, name):
        power = None
        if self.is_op(self.peek(), '^'):
            # sin^2(x), sin²x
            self.next()
            power = self.atom()
        if self.is_op(self.peek(), '('):
            self.next()
            args = [self.parse(0)]
            while self.is_op(self.peek(), ',', ';'):
                self.next()
                args.append(self.parse(0))
            self.expect(')')
            node = ('call', name, args)
        else:
            arg = self.atom()
            nxt = self.peek()
            if self.starts_implicit(nxt) or self.is_op(nxt, '^', '!'):
                raise Ambiguous(f"« {name} » sans parenthèses devant plusieurs facteurs : écris {name}(…)")
            node = ('call', name, [arg])
        if power is not None:
            node = ('pow', node, power)
        return node

    def paren_inner(self):
        saved = self.abs_depth
        self.abs_depth = 0
        inner = self.parse(0)
        self.abs_depth = saved
        if self.is_op(self.peek(), ',', ';'):
            items = [inner]
            while self.is_op(self.peek(), ',', ';'):
                self.next()
                self.abs_depth = 0
                items.append(self.parse(0))
                self.abs_depth = saved
            self.expect(')')
            return ('tuple', items)
        self.expect(')')
        return inner

    def paren(self):
        inner = self.paren_inner()
        if inner[0] == 'tuple':
            return inner
        return ('paren', inner)

    def braces(self):
        if self.is_op(self.peek(), '}'):
            self.next()
            return ('empty',)
        items = [self.parse(0)]
        while self.is_op(self.peek(), ',', ';'):
            self.next()
            items.append(self.parse(0))
        self.expect('}')
        return ('points', items)

    def matrix(self):
        rows = []
        while True:
            self.expect('[')
            row = [self.parse(10 - 1)]
            while self.is_op(self.peek(), ',', ';'):
                self.next()
                row.append(self.parse(9))
            self.expect(']')
            rows.append(row)
            if self.is_op(self.peek(), ',', ';'):
                self.next()
                continue
            self.expect(']')
            break
        if len({len(r) for r in rows}) != 1:
            raise Unreadable("les lignes de la matrice n'ont pas la même longueur")
        return ('matrix', rows)

    def interval(self, lo_open):
        self.no_congruence += 1
        lo = self.parse(9)
        if not self.is_op(self.peek(), ';', ','):
            self.no_congruence -= 1
            raise Unreadable("intervalle attendu : [a ; b]")
        self.next()
        hi = self.parse(9)
        self.no_congruence -= 1
        t = self.next()
        if not self.is_op(t, ']', '['):
            raise Unreadable("intervalle non fermé")
        return ('interval', lo, hi, lo_open, t.value == '[')

    # Infix positions.
    def led(self, t, left):
        if t.kind == 'word':
            self.next()
            if t.value == 'OU':
                right = self.parse(1)
                items = (left[1] if left[0] == 'or' else [left]) + [right]
                return ('or', items)
            if t.value == 'ET':
                right = self.parse(2)
                items = (left[1] if left[0] == 'and' else [left]) + [right]
                return ('and', items)
            if t.value == 'MOD':
                right = self.parse(20)
                return ('mod', left, right)
            if isinstance(t.value, tuple):
                return ('mult', left, t.value[1])
        if t.kind == 'op':
            v = t.value
            if v in ('=', '<', '>', '<=', '>=', '!=', '∈'):
                self.next()
                right = self.parse(5)
                if left[0] == 'rel':
                    return ('rel', left[1] + [v, right])
                return ('rel', [left, v, right])
            if v == '[' and not self.no_congruence:
                self.next()
                period = self.parse(0)
                self.expect(']')
                return ('mod', left, period)
            if v in ('∪', '∩', '\\'):
                self.next()
                right = self.parse(7)
                return ({'∪': 'union', '∩': 'inter', '\\': 'minus'}[v], left, right)
            if v in ('+', '-', '±'):
                self.next()
                right = self.parse(10)
                if v == '±':
                    if not self.ctx.solution:
                        raise Ambiguous("« ± » donne deux valeurs : écris-les toutes les deux")
                    return ('add', left, ('pm', right))
                return ('add' if v == '+' else 'sub', left, right)
            if v == '*':
                self.next()
                return ('mul', left, self.parse(20))
            if v == '/':
                self.next()
                right = self.parse(20)
                if self.glued(right):
                    raise Ambiguous("« a/bc » : écris (a/b)c ou a/(bc)")
                return ('div', left, right)
            if v == '^':
                self.next()
                right = self.parse(29)
                if self.glued(right):
                    raise Ambiguous("« a^bc » : écris a^(bc) ou (a^b)c")
                return ('pow', left, right)
            if v == '!':
                self.next()
                return ('call', 'factorial', [left])
        if self.starts_implicit(t):
            right = self.parse(20)
            return ('mul', left, right)
        raise Unreadable(f"« {t.value} » inattendu")


ANSWER_WORDS = [
    (r"^(il n'y a |)(aucune|pas de|0) (solution|racine)s?\.?$", ('empty',)),
    (r"^(la limite )?n'existe pas\.?$", ('dne',)),
    (r"^(il n'y a )?pas de limite\.?$", ('dne',)),
    (r"^(ensemble )?vide\.?$", ('empty',)),
]


def parse(text, ctx):
    """The tree of one answer or one formula of an exercise."""
    text = normalize(text)
    low = text.lower().replace('’', "'")
    for pattern, node in ANSWER_WORDS:
        if re.match(pattern, low):
            return node
    if ctx.solution:
        # « S = … », « (k ∈ Z) », « , k entier », « + C » of a primitive.
        text = re.sub(r'^\s*S\s*=\s*', '', text)
        text = re.sub(r'[,;]?\s*\(?\s*(?:avec\s+)?[knp]\s*(?:∈|appartient à|dans)\s*(?:Z|ℤ)\s*\)?', '', text)
        text = re.sub(r'[,;]?\s*\(?\s*[knp]\s+(?:entier( relatif)?|∈ ?Z)\s*\)?', '', text)
        text = re.sub(r'\(\s*(simple|double|triple|quadruple)\s*\)', r' \1', text)
    text = decimal_commas(text, ctx.tuples)
    if not text:
        raise Unreadable("réponse vide")
    toks = tokenize(text, ctx)
    p = Parser(toks, ctx)
    node = p.parse(0)
    # A list at the top: « 1 ; -1 », « x = 1, x = -1 ».
    if p.peek() is not None and p.is_op(p.peek(), ';', ','):
        items = [node]
        while p.is_op(p.peek(), ';', ','):
            p.next()
            items.append(p.parse(0))
        node = ('or', items)
    if p.peek() is not None:
        raise Unreadable(f"« {p.peek().value} » inattendu")
    return node


def strip_constant(text):
    """A primitive without its « + C »."""
    return re.sub(r'\s*\+\s*(C|K|c|cste|constante)\s*(\(.*\))?\s*$', '', text)

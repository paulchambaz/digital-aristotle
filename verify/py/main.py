"""The verifier of Digital Aristotle: one JSON request on stdin, one JSON answer on stdout.

    {"op": "register", "exercise": {...}}            -> {"ok": true, "enonce": "..."} or {"ok": false, "raison": "..."}
    {"op": "check", "exercise": {...}, "answer": "..."} -> {"verdict": "juste|faux|indetermine", "forme_ok", "note", "raison"}
    {"op": "draw", "template": {...}, "seed": 3}     -> {"ok", "exercise", "enonce", "raison"}
    {"op": "render", "exercise": {...}}              -> {"enonce": "..."}
    {"op": "calc", "code": "..."}                    -> {"output": "..."}   (free computation, never a verdict)
    {"op": "batch", "requests": [...]}               -> {"responses": [...]}
"""

import io
import json
import os
import resource
import sys
import traceback
from contextlib import redirect_stdout

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
sys.setrecursionlimit(5000)

VERSION = 1

TIMES = {'register': 25, 'check': 8, 'draw': 40, 'render': 15, 'calc': 15}


def limit_memory():
    try:
        gib = 3 << 30
        resource.setrlimit(resource.RLIMIT_AS, (gib, gib))
    except (ValueError, OSError):
        pass


def answer(req):
    import compare
    import kinds
    op = req.get('op')
    seconds = min(float(req.get('seconds') or TIMES.get(op, 15)), 120)
    compare.set_deadline(seconds)
    try:
        if op == 'register':
            try:
                return kinds.register(req.get('exercise'))
            except kinds.Refused as e:
                return {'ok': False, 'raison': str(e)}
        if op == 'check':
            try:
                return kinds.check(req.get('exercise'), str(req.get('answer') or ''))
            except kinds.Refused as e:
                return {'verdict': 'indetermine', 'note': 'EXERCICE', 'raison': str(e)}
        if op == 'draw':
            try:
                return kinds.draw(req.get('template'), int(req.get('seed') or 0), int(req.get('tries') or 6))
            except kinds.Refused as e:
                return {'ok': False, 'raison': str(e)}
        if op == 'render':
            try:
                return kinds.render(req.get('exercise'))
            except kinds.Refused as e:
                return {'ok': False, 'raison': str(e)}
        if op == 'calc':
            out = io.StringIO()
            scope = {}
            exec('from sympy import *\nimport mpmath, sympy\n'
                 "x, y, z, t = symbols('x y z t')\nn, k = symbols('n k', integer=True)\n", scope)
            with redirect_stdout(out):
                exec(str(req.get('code') or ''), scope)
            return {'output': out.getvalue()}
        return {'ok': False, 'verdict': 'indetermine', 'raison': f"opération inconnue « {op} »"}
    except compare.Timeout:
        return {'ok': False, 'verdict': 'indetermine', 'note': 'TIMEOUT', 'raison': "trop long à vérifier"}
    except Exception as e:
        return {'ok': False, 'verdict': 'indetermine', 'note': 'ERREUR',
                'raison': f"erreur du vérificateur : {type(e).__name__}: {e}",
                'trace': traceback.format_exc(limit=6)}
    finally:
        compare.set_deadline(3600)


def main():
    limit_memory()
    try:
        req = json.load(sys.stdin)
    except json.JSONDecodeError as e:
        json.dump({'ok': False, 'verdict': 'indetermine', 'raison': f"requête illisible : {e}"}, sys.stdout)
        return
    if req.get('op') == 'batch':
        out = {'responses': [answer(r) for r in req.get('requests') or []]}
    else:
        out = answer(req)
    import sympy
    out['versions'] = {'verificateur': VERSION, 'sympy': sympy.__version__}
    json.dump(out, sys.stdout, ensure_ascii=False)
    sys.stdout.write('\n')


if __name__ == '__main__':
    main()

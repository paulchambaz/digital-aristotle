#!/usr/bin/env python3
"""Paquets de vocabulaire au-delà des 997 mots Dickinson, depuis Collatinus (GPL, biblissima).
Sources : source/vocab/lemmes.la (formes, quantités, fréquence en dernière colonne) et lemmes.fr (sens).
Rien n'est traduit ni inventé : tri par fréquence décroissante, sans noms propres, sans les mots déjà dans Dickinson.
Usage : collatinus.py [--min 10]
  fréquence >= MIN : decks/vocab-041.md ... (paquets de 25) ; fréquence < MIN : decks/rare-001.md ... (à part).
  Lancer ensuite reverse.py."""
import json, re, sys, unicodedata, collections, os
MIN = int(sys.argv[sys.argv.index('--min') + 1]) if '--min' in sys.argv else 10
D = os.path.dirname(os.path.abspath(__file__))
def bared(s):  # sans quantités, minuscules, u/v i/j, chiffres d'homographe conservés
    s = ''.join(c for c in unicodedata.normalize('NFD', s) if unicodedata.category(c) != 'Mn')
    return s.lower().replace('v', 'u').replace('j', 'i').strip()
def bare(s): return re.sub(r'\d+$', '', bared(s))
def nobreve(s):  # on garde les macrons, on retire les brèves
    return unicodedata.normalize('NFC', ''.join(c for c in unicodedata.normalize('NFD', s) if c != '̆'))
known = set()
for r in json.load(open(f'{D}/dickinson.json')):
    for t in re.split(r'[ ,]+', r['head']):
        if t.isalpha(): known.add(bare(t))
fr, fr_count = {}, collections.Counter()
for l in open(f'{D}/lemmes.fr', encoding='utf-8'):
    if l.startswith('!') or ':' not in l: continue
    k, g = l.rstrip('\n').split(':', 1)
    fr.setdefault(bared(k), g.strip()); fr_count[bare(k)] += 1
def lookup(plain):
    g = fr.get(bared(plain))                      # clé exacte (avec chiffre d'homographe)
    if g is None and fr_count[bare(plain)] == 1:  # sinon seulement si la clé sans chiffre est unique
        g = fr.get(bare(plain))
    return g
rows, seen = [], set()
for l in open(f'{D}/lemmes.la', encoding='utf-8'):
    if l.startswith('!') or '|' not in l: continue
    f = l.rstrip('\n').split('|')
    if len(f) < 6: continue
    key = f[0]; forms = key.split('=')
    lemma_q = forms[0]; plain = forms[0]
    if plain[:1].isupper(): continue                      # noms propres : écartés
    b = bare(plain)
    if any(bare(v) in known for v in re.split(r'[,\s]+', plain)) or b in seen: continue
    gloss = lookup(plain)
    if not gloss: continue
    try: freq = int(f[5])
    except ValueError: continue
    head = nobreve(lemma_q) + (', ' + f[4].strip() if f[4].strip() and not f[4].startswith('cf.') else '')
    rows.append((freq, b, head, gloss)); seen.add(b)
rows.sort(key=lambda r: (-r[0], r[1]))
common = [r for r in rows if r[0] >= MIN]
rare = [r for r in rows if r[0] < MIN]
def card(head, gloss):
    first, *rest = [s.strip() for s in gloss.split(';')]
    return f"{head}\n**{first}**" + (' ; ' + ' ; '.join(rest) if rest else '')
import glob
for f in glob.glob('decks/vocab-[0-9][0-9][0-9].md') + glob.glob('decks/rare-[0-9][0-9][0-9]*.md'):
    n = int(re.search(r'-(\d{3})', f).group(1))
    if f.startswith('decks/rare') or n >= 41: os.remove(f)
for rs, prefix, start in ((common, 'vocab', 41), (rare, 'rare', 1)):
    for p in range((len(rs) + 24) // 25):
        chunk = rs[p * 25:(p + 1) * 25]
        open(f'decks/{prefix}-{start + p:03d}.md', 'w', encoding='utf-8').write(
            '\n\n'.join(card(h, g) for _, _, h, g in chunk) + '\n')
    print(prefix, len(rs), 'mots,', (len(rs) + 24) // 25, 'paquets')

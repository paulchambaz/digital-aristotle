#!/usr/bin/env python3
"""decks/vocab-NNN.md (latin -> fr) => decks/vocab-NNN-fr.md (fr -> latin)."""
import glob, re
for f in sorted(glob.glob('decks/vocab-[0-9][0-9][0-9].md') + glob.glob('decks/rare-[0-9][0-9][0-9].md')):
    out, seen = [], set()
    for blk in open(f, encoding='utf-8').read().strip().split('\n\n'):
        lines = blk.strip().split('\n')
        if len(lines) < 2: continue
        fr = lines[1].replace('**', '').replace('*', '').split(' ; ')[0].strip()
        if len(fr) > 100 and ' (' in fr: fr = fr.split(' (')[0].strip()
        while len(fr) > 100 and ',' in fr: fr = fr.rsplit(',', 1)[0].strip()
        base, k = fr, 2
        while fr.lower() in seen: fr, k = f'{base} [{k}]', k + 1
        seen.add(fr.lower())
        out.append(f"{fr}\n**{lines[0].strip()}**")
    open(f.replace('.md', '-fr.md'), 'w', encoding='utf-8').write('\n\n'.join(out) + '\n')

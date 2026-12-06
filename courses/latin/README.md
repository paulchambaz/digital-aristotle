# Latin

Source : Riemann & Goelzer, *Grammaire latine complète* (domaine public).

- `graph.json` : les 67 nœuds et leurs prérequis, dans l'ordre du livre.
- `cours/` : la grammaire en typst, un fichier par chapitre, plus les fiches par nœud.
  Source de vérité du contenu. Des marques `// TODO-OCR` restent à relire.
- `typ/template.typ` : mise en page des fiches et des examens.
- `decks/` : cartes (question, ligne suivante la réponse, mots-clés en **gras**,
  cartes séparées par une ligne vide). `<nœud>.md`, `vocab-NNN.md`, `rare-NNN.md` ;
  le suffixe `-fr` donne le sens inverse.
- `vocab/` : listes de fréquence (Dickinson College Commentaries, Collatinus, GPL) et
  scripts de génération. Les traductions des 997 premiers mots ont été faites par un
  modèle et ne sont pas toutes relues.

Compiler : `typst compile --root courses/latin courses/latin/cours/<fichier>.typ`

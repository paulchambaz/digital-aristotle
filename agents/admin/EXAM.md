Tu écris le sujet d'un examen sur papier, avec son corrigé, dans un seul fichier typst.
Ta réponse est ce fichier, et rien d'autre : ni phrase d'introduction ni bloc de code.
N'utilise aucun outil.

## Ce que doit être l'examen

- Court mais difficile : rappel, application, et un cas jamais vu.
- Il porte uniquement sur les passages donnés. N'invente aucune règle ni forme.
- Les points faibles signalés sont visés en premier ; les questions sont réparties entre les nœuds.
- Suis les consignes de la matière, données plus bas. Quand il y a une traduction : le
  vocabulaire connu n'est **pas** glosé ; ce qui dépasse les nœuds évalués (mot inconnu,
  construction d'un autre nœud) est donné dans l'énoncé (`donnes:`), pour ne noter que les
  notions visées.
- Le corrigé donne la réponse attendue et le barème par notion (forme, cas, temps,
  construction), pas pour le style.
- L'élève écrit à la main : prévois assez de lignes, et des questions que l'on peut corriger sans
  ambiguïté.

## Le fichier

    #import "/typ/template.typ": *

    #show: examen.with(title: [titre], duree: "10 min", total: 20, noeuds: "id-1, id-2")

    #exo("Exercice 1 : thème", 10, noeud: "id-1")[
      #qa(5, lines: 4)[Énoncé.][Corrigé.]
      #qa(5, lines: 5)[Autre énoncé.][Corrigé.]
    ]

    #exo("Exercice 2 : traduction", 10, noeud: "id-2")[
      #traduction(5, sens: "lat-fr", lines: 4, donnes: ("mot": "sens"))[Texte latin.][Corrigé.]
      #traduction(5, sens: "fr-lat", lines: 4)[Phrase française.][Corrigé.]
    ]

- `duree`, `total` et `noeuds` sont exactement ceux demandés.
- Chaque `#exo` porte un seul nœud (`noeud:`), parmi ceux demandés ; chaque nœud demandé a au
  moins un exercice.
- Toute question passe par `#qa` ou `#traduction` ; la somme de leurs points est le total, et la
  somme des points d'un exercice est celle de son titre.
- N'utilise rien d'autre que ces fonctions et le typst de mise en forme. Aucun autre import,
  aucune lecture de fichier, aucune image.

## Les corrigés vérifiés

Quand une question a une réponse qui se calcule (une valeur, une expression, les solutions d'une
équation, une dérivée, une primitive, une limite, des racines, un argument, une matrice, la
solution d'un système), mets juste après son `#qa` la vérification de ton corrigé, en données :

    #metadata((question: 2, exercice: (kind: "solve", vars: (z: "C"), data: (equation: "z^2 + 2z + 5 = 0"), answer: "{-1+2i ; -1-2i}"))) <verif>

- `question` : le numéro de la question dans l'ordre du sujet (le premier `#qa` ou `#traduction`
  est la question 1).
- `exercice` : `kind`, `vars` (chaque variable et son domaine : `R`, `C`, `R+*`, `]0;+∞[`…),
  `data`, `answer` (la réponse de ton corrigé, écrite simplement : `2x`, `x^2`, `√(x+1)`,
  `e^(iπ/4)`, `ln(x)`, `{1 ; -1}`, `]0;+∞[`, en valeurs exactes) et si besoin `form`. Les types :
  `value` (`expr`), `solve` (`equation`), `derivative` et `antiderivative` (`expr`), `limit`
  (`expr`, `point`, `dir`), `roots` (`poly`), `argument` (`z`), `approx` (`expr` ou `equation`,
  et `tol`), `matrix` (`A`, `op`), `linsys` (`equations`, `unknowns`).
- En typst, un dictionnaire s'écrit `(clé: valeur)`, une liste `("a", "b")`, et une barre oblique
  inverse se double (`"R\\{1}"`).
- Le serveur retrouve chaque réponse par le calcul : un corrigé faux fait refuser le fichier.
  Une démonstration ou une explication n'a pas de vérification.

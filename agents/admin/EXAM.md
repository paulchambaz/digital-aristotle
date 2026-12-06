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

# Digital Aristotle : idées fondamentales

Document de passation. Il décrit la méthode conçue et outillée pour le latin
(`~/dev/learn/latin`) et ce que le site doit reprendre.

Implémentation de référence, à lire avant de recoder quoi que ce soit :

- `~/.claude/skills/study/SKILL.md` : consignes du tuteur.
- `~/.claude/skills/study/scripts/study.py` : graphe, états, gate, decks, profil, carte.
- `~/.claude/skills/study/scripts/exam.py` : impression, chrono, scan, découpe.
- `~/.claude/skills/study/templates/` : typst des fiches, exercices, examens.
- `~/dev/go/flash` : le logiciel de cartes (CLI, serveur, web, Android).

## But

Une maîtrise réelle, et prouvée. Pour le latin : lire les auteurs dans le texte au bout
d'un an. À terme, d'autres matières, et peut-être un site ouvert à d'autres personnes
(une fois la méthode éprouvée).

## Demandes de l'utilisateur

- Un tuteur socratique, strict, qui ne fait pas confiance. "No stone unturned."
- Aucune honte à poser une question évidente.
- Lire avant d'être interrogé : commencer à froid avec le tuteur ne marche pas.
- Le vocabulaire est une piste à part entière, par fréquence.
- Les cartes dans les deux sens.
- Des examens papier, chronométrés, fréquents et courts, avec de la traduction.
- Une carte de progression à la manière d'un jeu vidéo, avec de grands caractères.
- Suivre l'ordre du livre. Le graphe ne doit pas être cassé, il peut être linéaire.
- Tout est sauvegardé automatiquement.
- Documents papier en noir et blanc.

## Principes

1. Un livre de référence est la seule source de vérité. Rien n'est inventé.
2. De petites compétences testables, reliées par des prérequis.
3. Rien de neuf tant que des révisions sont dues.
4. Un niveau se gagne par des preuves, et peut se reperdre.
5. Le papier, sans aide, prime sur l'oral.

## Graphe

- 67 nœuds pour le latin (`courses/latin/graph.json`) : `id`, `title`, `source`,
  `requires`.
- Construit depuis la table des matières, 15 à 70 nœuds, approuvé par l'élève. Vérifié :
  pas de cycle, pas de prérequis placé après le nœud dans l'ordre du livre.
- États : verrouillé, disponible, en cours, maîtrisé. Verrouillé tant qu'un prérequis
  n'est pas maîtrisé. On ne peut pas sauvegarder un nœud verrouillé.
- Maîtrisé exige les trois : chaque sous-compétence (4 à 10 par nœud) à 4/5 ou plus,
  le deck du nœud validé, `mastered: yes`. La sauvegarde refuse sinon.
- Un nœud maîtrisé non vu depuis 7 jours est dû pour une révision, avant tout nouveau.
- Graphe complet : tous les nœuds maîtrisés ET un examen couvrant tout, réussi (70 %).

## Boucle par nœud

1. **Lire** une fiche de 1 à 2 pages, concise, tirée du livre, sans question.
2. **Cartes** : 15 à 25, seulement ce qui s'apprend par cœur, le jour même.
3. **Tuteur** : questions sur ce qui vient d'être lu. Si l'élève dit déjà connaître,
   diagnostic de 3 à 5 questions.
4. **Lendemain** : révisions, puis 2 ou 3 questions surprises.

Budget : environ un nœud et 20 mots par jour, 50 à 100 cartes révisions comprises.
L'utilisateur veut intégrer ses propres réflexions aux fiches et cartes, écrites au fil
de l'eau.

## Ouverture d'une séance

1. Lire le graphe.
2. Gate.
3. Choisir le nœud : demande de l'élève, sinon révision due, sinon suivant.
4. Charger l'état et la courbe ; en reprise, résumé de 5 lignes et une question de
   rappel surprise.
5. Relire le passage source du nœud, jamais de mémoire.

## Le tuteur

- Dans la langue de l'élève, comme à un débutant complet : une idée à la fois.
- UNE question par message, puis il s'arrête : ni indice ni exemple de réponse.
- Questions qui font prédire, expliquer, trouver la faille, appliquer à un cas neuf,
  produire une forme.
- **Jamais la solution.** En cas d'erreur, découper en plus petites questions. Seul un
  contenu nouveau non déductible est présenté, en 2 ou 3 phrases, puis retesté.
- Avocat du diable de temps en temps sur les bonnes réponses.
- Rappels surprises des sous-compétences et nœuds antérieurs.
- Vérifier une production réelle plutôt qu'une description.
- Pas de flatterie. Partiellement juste n'est pas juste. Ne jamais créditer une idée que
  l'élève n'a pas exprimée.
- En langue : décliner, conjuguer, analyser, et traduire dans les deux sens à chaque
  séance, d'abord sur les exemples du livre, avec des mots censés connus.
- **Questions de côté** : toujours bienvenues, réponse directe et patiente (le seul
  moment où il explique), sans jugement. Chacune, comme tout oubli, signale une lacune :
  la sous-compétence tombe à 2 au plus, un nœud maîtrisé est rouvert, la lacune est
  notée puis retestée à l'improviste. Il dit seulement « noté, on y reviendra ».
- Commandes à tout moment : progression, profil, plus dur, plus facile, « dis-le-moi »
  (lève la règle pour la question en cours), sauvegarder, reprendre, sortir du nœud.

## Évaluation et sauvegarde

- Échelle : 0 ignore, 1 a entendu parler, 2 suit, 3 fait avec aide, 4 autonome,
  5 peut enseigner et gère les cas limites.
- Monter exige au moins 2 vérifications indépendantes, dont un rappel non sollicité.
  Un échec en révision baisse le niveau et rouvre le nœud.
- Les notes écrites faibles l'emportent sur un oral assuré. Nœud faible : sous 60 %.
- Barres de niveau montrées après chaque changement, courbe aux jalons.
- Sauvegarde automatique après la carte des compétences, chaque changement de niveau,
  au moins tous les 5 échanges, après une digression, après tout document produit et en
  fin de séance. Écriture atomique, copie `.bak`, historique en ajout seul.
- État d'un nœud : en-tête (dates, séances, pourcentage, maîtrisé), Structure, Skill
  map (`nom | niveau | preuve | dernière vérification`), Misconceptions, Covered,
  Parking lot, Next step.
- Résumé global de la progression, 128 mots au plus, réécrit en fin de séance.

## Gate

Vérifié au début de chaque séance. Le tuteur ne le lève jamais, même si l'élève affirme
avoir fait ses cartes. Il bloque la séance, pas le déverrouillage des nœuds.

- Vocabulaire : le paquet courant entièrement commencé et aucune révision due (règle
  exacte : `cmd_vocab` dans `study.py`).
- Grammaire : aucune carte due dans les decks de nœuds.
- Il dit exactement quoi faire (commande, nombre de cartes).
- Serveur de cartes injoignable : bloqué (`STUDY_LOCAL=1` force le mode local).

## Cartes

- Format : cartes séparées par une ligne vide, première ligne la question, suivantes la
  réponse, **mots-clés** en gras. Une carte = un fait, réponse d'une phrase.
- flash compare les mots-clés par recherche floue et un petit LLM juge le sens.
- Pas de mode inverse dans flash : le sens français vers latin est un second deck `-fr`.
- Deck validé : chaque carte révisée au moins 2 fois et dernière réponse juste. En mode
  serveur : aucune carte nouvelle ni en apprentissage.
- Synchronisation téléphone : l'état vit sur le serveur flash. Le gate pousse le paquet
  courant et les decks des nœuds débloqués, et retire les decks non commencés. Un deck
  commencé n'est jamais supprimé (cela détruirait la progression).

## Vocabulaire

- Paquets de 25 mots par fréquence. Formes complètes avec quantités d'un côté, sens
  français en gras de l'autre.
- `vocab-001` à `040` : liste Dickinson (997 mots). Traductions faites par un petit
  modèle, à relire (douteuses : quālis, quantus, quō, cōgnōscō, prius, iniūria, fore).
- `vocab-041` à `271` : Collatinus, mots vus au moins 10 fois (5768 mots).
- `rare-001` à `407` : le reste (10166 mots), hors gate. Fermés, et absents de la liste, tant que tout
  le vocabulaire n'est pas validé dans les deux sens.
- Le deck `-fr` démarre une fois le sens latin vers français validé.
- Les mots des paquets validés sont censés connus pour le tuteur et les examens.

## Examens et exercices

**Cadence** : mini-examen de 10 à 15 min (20 points, dur : rappel, application, un cas
jamais vu) tous les 2 ou 3 nœuds, nœuds faibles d'abord. Un de 30 à 45 min environ tous
les 15 nœuds. Jamais plus de 60 min. L'examen final est découpé en séances de 45 min.

**Sujet** : fixé avant la séance, avec son corrigé produit par la même source et jamais
montré. On annonce les nœuds couverts et la durée.

**Traduction** : version et thème en alternance, passage court isolant les notions
évaluées. Le vocabulaire censé connu n'est pas glosé (un échec est noté comme lacune de
vocabulaire). Ce qui dépasse les nœuds évalués est donné dans l'énoncé. Barème par
notion (forme, cas, temps, construction), pas pour le style.

**Déroulé** : montrer le PDF et demander avant d'imprimer. Le chrono part quand la
dernière feuille est sortie. Notification à 5 min de la fin et à la fin. Pénalité :
1 point par minute entamée de dépassement. Le premier scan arrête le chrono. Réponses
manuscrites.

**Correction** : lire les images directement (vision), jamais d'OCR sur l'écriture.
Stricte, question par question, pas de points pour le vague, pénalité soustraite.
Au profil : score, maximum, durées, score par nœud, notes. Puis baisser les nœuds faibles.

**Mise en page** (`template.typ`) :

- Cadres de réponse à points gris ronds, pas de 0,6 cm, rayon 0,7 pt, parfaitement
  centrés, bordure noire. Seul le nombre de lignes change. Points placés un par un
  (le motif répété de typst dérive).
- 4 cibles, toutes obligatoires : 2 cercles imbriqués (6 et 3 mm) en damier, centre
  inversé, centres à 10 mm des bords, avec 1 à 4 petits points selon le coin.
- Positions des cadres exportées par typst (métadonnées `<answer-box>`).

**Scan** : à plat, 200 dpi, un seul scan par page, 20 s entre les pages, sans nouvel essai
automatique, `--only N` pour refaire. Détection des cibles, rotation de 180° si besoin,
homographie, reconnaissance de la page par ressemblance (ordre libre), découpe des seuls
cadres de réponse.

**Impression** (matériel de l'utilisateur) : la Brother DCP-J1050DW imprime en Letter via
CUPS et coupe le haut ; envoyer en IPP direct, JPEG 300 dpi A4 sans mise à l'échelle.
L'imprimante de la maison (DCP-L2530DW) n'est pas testée.

## Suivi

- Carte de progression radiale (prérequis du centre vers l'extérieur, 5 anneaux), état
  de chaque nœud, grands caractères. Variante en colonnes.
- Courbes par nœud, profil du travail écrit, retards.

## Plusieurs matières

Le moteur ne connaît aucune matière. Ce qui est propre à une matière vit dans
`courses/<matière>/`. La piste vocabulaire, la traduction et les decks `-fr` sont propres
aux langues : en faire des options de la matière.

Pour une autre matière : un livre fiable, son graphe, ses fiches, ses cartes ; pour une
langue, une liste de fréquence en plus.

## État et lacunes

Le site existe : comptes, plusieurs matières, tuteur, cartes, fiches, examens papier, carte et
suivi (voir README). La navigation a six entrées ; Progrès réunit la carte, les statistiques et les
lacunes.

- Aucune vraie séance, aucun vrai examen corrigé : rien n'est éprouvé en conditions réelles.
- Fiche et deck de grammaire pour une partie seulement des 67 nœuds du latin.
- Des marques `// TODO-OCR` peuvent rester dans les cours.
- Pas encore de piste de lecture de vrais textes (par exemple César).
- Le tuteur pose beaucoup de questions fermées (oui ou non) : à revoir dans `agents/aristotle`.
- Le graphe du latin laisse disponibles dès le début des annexes sans prérequis (noms romains, poids
  et mesures, calendrier) : à vérifier dans `courses/latin/graph.json`.
- Pas de préférences par élève (objectif quotidien, rappels).

## Questions ouvertes pour le site

Tranché : le tuteur passe par Claude Code et l'abonnement Claude,
avec toutes les permissions (usage local et personnel).

Non tranchées avec l'utilisateur : qui
écrit fiches, cartes et sujets ; intégrer les cartes ou parler au serveur flash ; un ou
plusieurs utilisateurs ; stockage de l'état ; impression et scan depuis un site (agent
local ou envoi de photos).

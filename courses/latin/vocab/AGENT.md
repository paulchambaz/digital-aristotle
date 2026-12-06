Tâche : écrire des decks de vocabulaire latin pour `flash`, à partir de `source/vocab/dickinson.json`
(liste triée par fréquence ; champs n, head, en, pos, group). Tu traites les entrées n=A..B qu'on te donne.
Pour chaque paquet de 25 entrées consécutives, écris `decks/vocab-NNN.md` (NNN = numéro du paquet sur 3 chiffres :
paquet = (n-1)//25 + 1).
Format d'une carte (cartes séparées par UNE ligne vide) :
    <head tel quel, avec macrons>
    **mot français principal**, autres sens courts ; précision utile (cas, construction, genre).
- Ligne 1 = exactement `head` (formes complètes : génitif, parfait, supin, etc.). Rien d'autre.
- Ligne 2 = traduction FRANÇAISE (pas d'anglais), 1 à 3 sens, les mots-clés en **gras**. Garde les indications
  utiles de `en` (+ abl., + acc., fém., etc.) en français. Pas de phrase d'exemple. Une seule ligne de réponse.
- Une carte = une seule ligne de question + une ligne de réponse. Pas de ligne vide à l'intérieur.
- Pas d'en-tête, pas de commentaire dans le fichier. Traduis avec soin, sens classiques exacts.
Vérifie à la fin : `grep -c . decks/vocab-NNN.md` doit donner 50 par paquet complet. Réponds « fini » seulement.

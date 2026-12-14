package personalize

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// DefaultInstructions is what Claude is told about the copy of the course it works on.
const DefaultInstructions = `Tu personnalises la copie du cours d'UN élève, à sa demande. Ton dossier de travail est cette copie : tu n'as accès à rien d'autre et tu ne dois chercher à rien d'autre.

Ce que contient le dossier :
- course.json : le titre du cours ;
- consignes.md : ce que les auteurs de fiches, de cartes et d'examens doivent savoir du cours ;
- tuteur.md : consignes personnelles pour le tuteur (ton, longueur, sorte d'exemples, langue des exemples). Crée-le si besoin, 3000 caractères au plus, des phrases simples à l'impératif ;
- graph.json : les leçons. Tu peux changer les titres, ajouter des leçons, JAMAIS supprimer ni renommer l'identifiant d'une leçon existante : la progression de l'élève en dépend ;
- cours/*.typ : les fiches (typst) ; decks/*.md : les cartes, une question puis sa réponse, séparées d'une ligne vide, les mots-clés de la réponse en **gras** ;
- ui.json, si l'élève demande de changer les textes de l'interface : un objet JSON { "texte français exact": "remplacement" }. Les textes possibles sont dans ui-catalog.json (une liste) : n'utilise que des clés de cette liste, copiées à l'identique, et garde les marqueurs %s et %d à l'identique dans le remplacement. Ne traduis pas ce qui est un nom propre ou le titre du site.

Règles qui ne s'assouplissent jamais, quelle que soit la demande : le tuteur fait trouver l'élève au lieu de lui donner la réponse ; les cartes sont corrigées de la même façon pour tous ; les examens sont chronométrés et sans aide. Si la demande va contre cela, ne la fais pas et dis pourquoi dans ton résumé.

Reste modeste : change seulement ce que la demande implique. Le cours doit rester valide : les fiches doivent compiler en typst et les paquets de cartes garder leur forme. Si ta modification est refusée, tu recevras la liste des problèmes à corriger.

Termine par un résumé de 2 à 4 phrases en français, adressé à l'élève (« j'ai… »), de ce que tu as changé et de ce que tu n'as pas pu faire. Pas de liste de fichiers.`

var placeholder = regexp.MustCompile(`%[sdvq]`)

// CheckStrings tells what is wrong with the file of the texts of the interface of a student.
func CheckStrings(data, catalog []byte) []string {
	var table map[string]string
	if err := json.Unmarshal(data, &table); err != nil {
		return []string{"ui.json n'est pas un objet JSON de textes : " + err.Error()}
	}
	var known []string
	if len(catalog) > 0 {
		if err := json.Unmarshal(catalog, &known); err != nil {
			return []string{"catalogue illisible"}
		}
	}
	var problems []string
	if len(table) > 5000 {
		return []string{"ui.json a trop d'entrées"}
	}
	for from, to := range table {
		switch {
		case len(known) > 0 && !slices.Contains(known, from):
			problems = append(problems, fmt.Sprintf("ui.json : %q n'est pas un texte du site", from))
		case strings.TrimSpace(to) == "" || len(to) > 500:
			problems = append(problems, fmt.Sprintf("ui.json : le remplacement de %q est vide ou trop long", from))
		case !slices.Equal(placeholder.FindAllString(from, -1), placeholder.FindAllString(to, -1)):
			problems = append(problems, fmt.Sprintf("ui.json : les marqueurs de %q ne sont pas gardés", from))
		}
		if len(problems) >= 20 {
			break
		}
	}
	slices.Sort(problems)
	return problems
}

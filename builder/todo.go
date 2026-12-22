package builder

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// The to-do list of a course is <workdir>/TODO.md, outside matiere so that it is
// never seen by the students. Claude edits it as a file; the admin edits it on the page.

// maintenanceTodo is the list of a course that had a graph already when it was first opened here.
const maintenanceTodo = `# À faire

- [ ] Relire le cours et la vérification, noter ici ce qui manque ou est faux
- [ ] Ajouter ou transcrire les ressources manquantes (sources/ puis matiere/cours/)
- [ ] Compléter les fiches et les cartes des leçons qui n'en ont pas
- [ ] Écrire goals.json s'il manque : au moins 10 objectifs sur 3 thèmes, aux cibles atteignables
- [ ] Créer l'icône 3D si elle manque (matiere/icon.glb)
- [ ] La vérification passe
`

const defaultTodo = `# À faire

- [ ] Cadrer la matière avec l'administrateur : public, niveau, étendue, langue enseignée
- [ ] Trouver les sources (libres de droits ou déposées dans sources/), dire d'où vient chacune et sous quelle licence
- [ ] Transcrire le texte source fidèlement dans matiere/cours/, un fichier par chapitre, et relire les passages douteux
- [ ] Écrire course.json : titre, auteur du livre et, pour une langue, la salutation de l'accueil (« Ciao ! »)
- [ ] Proposer le découpage en nœuds et obtenir l'accord de l'administrateur
- [ ] Écrire graph.json : les nœuds, leur passage du livre et leurs prérequis
- [ ] Écrire consignes.md : public, notations, et une puce par rôle (Tuteur, Cartes, Fiches, Examens)
- [ ] Écrire goals.json : au moins 10 objectifs sur 3 thèmes, aux cibles atteignables et aux titres propres à la matière
- [ ] Écrire la fiche de chaque nœud
- [ ] Écrire les cartes de chaque nœud
- [ ] Langues seulement : le vocabulaire, paquets vocab-NNN et leur sens inverse vocab-NNN-fr
- [ ] Créer l'icône 3D de la matière (matiere/icon.glb) : un objet simple qui la représente
- [ ] La vérification passe
- [ ] Essayer un nœud comme un élève : fiche, cartes, tuteur, examen
`

// Item is one line of the list.
type Item struct {
	Text string
	Done bool
}

func (s *Service) todoFile(name string) (string, error) {
	dir, err := s.workdir(name)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "TODO.md"), nil
}

// Todo reads the list, creating it the first time.
func (s *Service) Todo(name string) ([]Item, error) {
	file, err := s.todoFile(name)
	if err != nil {
		return nil, err
	}
	text, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		text = []byte(defaultTodo)
		if s.visible(name) {
			text = []byte(maintenanceTodo)
		}
		err = os.WriteFile(file, text, 0o600)
	}
	if err != nil {
		return nil, err
	}
	var items []Item
	for _, line := range strings.Split(string(text), "\n") {
		switch {
		case strings.HasPrefix(line, "- [ ] "):
			items = append(items, Item{Text: line[6:]})
		case strings.HasPrefix(line, "- [x] "), strings.HasPrefix(line, "- [X] "):
			items = append(items, Item{Text: line[6:], Done: true})
		}
	}
	return items, nil
}

// EditTodo changes the list: toggle or delete the item at index, or add one.
// Other lines of the file, notes included, are kept.
func (s *Service) EditTodo(name, action string, index int, text string) error {
	if _, err := s.Todo(name); err != nil {
		return err
	}
	file, _ := s.todoFile(name)
	raw, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	lines := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
	isItem := func(l string) bool {
		return strings.HasPrefix(l, "- [ ] ") || strings.HasPrefix(l, "- [x] ") || strings.HasPrefix(l, "- [X] ")
	}
	at, n := -1, 0
	for i, l := range lines {
		if isItem(l) {
			if n == index {
				at = i
			}
			n++
		}
	}
	text = strings.Join(strings.Fields(text), " ")
	switch action {
	case "add":
		if text == "" {
			return refuse("la tâche est vide")
		}
		lines = append(lines, "- [ ] "+text)
	case "toggle", "delete":
		if at < 0 {
			return refuse("cette tâche n'existe plus")
		}
		if action == "delete" {
			lines = append(lines[:at], lines[at+1:]...)
		} else if strings.HasPrefix(lines[at], "- [ ] ") {
			lines[at] = "- [x] " + lines[at][6:]
		} else {
			lines[at] = "- [ ] " + lines[at][6:]
		}
	default:
		return refuse("action inconnue")
	}
	return os.WriteFile(file, []byte(strings.Join(lines, "\n")+"\n"), 0o600)
}

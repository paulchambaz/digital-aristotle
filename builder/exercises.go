package builder

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"digital-aristotle/study"
	"digital-aristotle/verify"
)

// seeds are the draws of parameters each template of a bank must pass, each at the first try: a
// template that is wrong for some values is wrong.
var seeds = []int{1, 2, 3}

// bankProblems reads the banks of exercises (exercices/<node>.json): readable, of a node of
// the graph. It says how many templates there are.
func bankProblems(course string, graph study.Graph) (problems []string, templates int) {
	files, _ := filepath.Glob(filepath.Join(course, "exercices", "*.json"))
	for _, file := range files {
		node := strings.TrimSuffix(filepath.Base(file), ".json")
		if _, ok := graph.Node(node); !ok {
			problems = append(problems, fmt.Sprintf("exercices %s : pas de nœud %q dans le graphe", node, node))
			continue
		}
		bank, err := study.Bank(course, node)
		if err != nil {
			problems = append(problems, fmt.Sprintf("exercices %s : %v", node, err))
			continue
		}
		if len(bank) == 0 {
			problems = append(problems, fmt.Sprintf("exercices %s : aucun exercice dans « exercices »", node))
		}
		templates += len(bank)
	}
	return problems, templates
}

// verifyBanks draws every template of every bank and has the verifier check each draw. What
// passed is remembered in exercices/.verifie, so that a check run again only verifies what changed.
func verifyBanks(ctx context.Context, course string, graph study.Graph, v verify.Checker) []string {
	cacheFile := filepath.Join(course, "exercices", ".verifie")
	passed := map[string]bool{}
	if data, err := os.ReadFile(cacheFile); err == nil {
		for _, line := range strings.Fields(string(data)) {
			passed[line] = true
		}
	}
	version := verify.Version()
	type job struct {
		node     string
		n, seed  int
		template json.RawMessage
		key      string
	}
	var jobs []job
	for _, n := range graph.Nodes {
		bank, err := study.Bank(course, n.ID)
		if err != nil {
			continue // said by bankProblems
		}
		for j, t := range bank {
			sum := sha256.Sum256(t)
			for _, seed := range seeds {
				key := fmt.Sprintf("%s-%s-%d", version, hex.EncodeToString(sum[:12]), seed)
				if !passed[key] {
					jobs = append(jobs, job{n.ID, j + 1, seed, t, key})
				}
			}
		}
	}
	var (
		mu       sync.Mutex
		problems []string
		wg       sync.WaitGroup
		next     = make(chan job)
	)
	for range parallel {
		wg.Go(func() {
			for jb := range next {
				res, err := v.Run(ctx, verify.Request{Op: "draw", Template: jb.template, Seed: jb.seed, Tries: 1})
				mu.Lock()
				switch {
				case err != nil:
					problems = append(problems, fmt.Sprintf("exercices %s n° %d : %v", jb.node, jb.n, err))
				case !res.OK:
					problems = append(problems, fmt.Sprintf("exercices %s n° %d (tirage %d) : %s", jb.node, jb.n, jb.seed, res.Reason))
				default:
					passed[jb.key] = true
				}
				mu.Unlock()
			}
		})
	}
	for _, jb := range jobs {
		if ctx.Err() != nil {
			break
		}
		next <- jb
	}
	close(next)
	wg.Wait()
	if len(jobs) > 0 {
		var keys []string
		for k := range passed {
			if strings.HasPrefix(k, version) {
				keys = append(keys, k)
			}
		}
		_ = os.WriteFile(cacheFile, []byte(strings.Join(keys, "\n")+"\n"), 0o644)
	}
	// One problem per template is enough.
	seen := map[string]bool{}
	var out []string
	for _, p := range problems {
		head, _, _ := strings.Cut(p, " (tirage")
		if !seen[head] {
			seen[head] = true
			out = append(out, p)
		}
	}
	return out
}

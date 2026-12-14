package claude

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// What can go wrong when Claude is asked something, told apart so that the page can say it plainly.
var (
	ErrNotConnected = errors.New("compte Claude non connecté")
	ErrExpired      = errors.New("connexion à Claude expirée")
	ErrLimit        = errors.New("limite de l'abonnement Claude atteinte")
	ErrUnavailable  = errors.New("Claude est injoignable")
	ErrTimeout      = errors.New("Claude a mis trop de temps")
	ErrSandbox      = errors.New("bac à sable indisponible")
)

// Failure is an error reported by Claude Code. Its text is for the log: the page shows Explain.
type Failure struct {
	Kind error // one of the errors above, nil when unknown
	Text string
}

func (f *Failure) Error() string { return "claude: " + f.Text }
func (f *Failure) Unwrap() error { return f.Kind }

var (
	notConnected = regexp.MustCompile(`(?i)not logged in|please run /login|no credentials|log in to claude`)
	expired      = regexp.MustCompile(`(?i)token (has )?expired|login (has )?expired|authentication[_ ]error|invalid (api key|token|bearer)|oauth token|\b401\b|invalid x-api-key`)
	limited      = regexp.MustCompile(`(?i)usage limit|limit reached|rate[ _-]limit|\b429\b|quota|credit balance|resets? (at|in)|too many requests`)
	unreachable  = regexp.MustCompile(`(?i)overloaded|\b(502|503|504|529)\b|econnrefused|econnreset|enotfound|etimedout|network|fetch failed|unable to connect|socket hang up|api_error|service unavailable`)
	noSession    = regexp.MustCompile(`(?i)no conversation found`)
)

// classify names what Claude Code said went wrong.
func classify(text string) error {
	switch {
	case notConnected.MatchString(text):
		return ErrNotConnected
	case expired.MatchString(text):
		return ErrExpired
	case limited.MatchString(text):
		return ErrLimit
	case unreachable.MatchString(text):
		return ErrUnavailable
	}
	return nil
}

// failure is the error of a refused answer or of a process that died with this on stderr.
func failure(text string) error {
	return &Failure{Kind: classify(text), Text: text}
}

// Known reports whether err is one of the failures Explain has a precise sentence for.
func Known(err error) bool {
	for _, k := range []error{ErrNotConnected, ErrExpired, ErrLimit, ErrUnavailable, ErrTimeout, ErrSandbox} {
		if errors.Is(err, k) {
			return true
		}
	}
	return false
}

// Text is what a page shows of err: the sentence of Explain when Claude failed in a way it knows,
// otherwise other, which must not give technical detail either.
func Text(err error, other string) string {
	var f *Failure
	if Known(err) || errors.As(err, &f) {
		return Explain(err)
	}
	return other
}

// Explain tells a student, in French and without technical detail, why Claude did not answer.
func Explain(err error) string {
	switch {
	case errors.Is(err, ErrNotConnected):
		return "Ton compte Claude n'est pas connecté. Connecte-le depuis la page Compte, puis recommence."
	case errors.Is(err, ErrExpired):
		return "Ta connexion à Claude a expiré. Reconnecte-la depuis la page Compte, puis recommence."
	case errors.Is(err, ErrLimit):
		return "Tu as atteint la limite de ton abonnement Claude. Elle revient dans quelques heures. Tes cartes restent disponibles."
	case errors.Is(err, ErrTimeout):
		return "Claude a mis trop de temps à répondre. Recommence dans un instant."
	case errors.Is(err, ErrSandbox):
		return "Claude ne peut pas démarrer sur ce serveur pour l'instant. Préviens l'administrateur."
	case errors.Is(err, ErrUnavailable):
		return "Claude est injoignable pour le moment. Recommence dans quelques minutes."
	}
	return "Claude n'a pas pu répondre. Recommence, et préviens l'administrateur si cela continue."
}

// Sandbox runs Claude in bubblewrap: the system is read-only and only the listed folders exist.
// Nothing else of the server is visible, so a student's Claude cannot read what belongs to others.
type Sandbox struct {
	Write []string // folders Claude may change (the working folder of each message is added)
	Read  []string // folders Claude may only read
}

// systemDirs are bound read-only when they exist: programs, certificates, the name service.
var systemDirs = []string{"/nix", "/etc", "/bin", "/usr", "/lib", "/lib64", "/sbin"}

// bwrap is the command line that runs bin inside the sandbox of the client.
func (c Client) bwrap(dir string) (string, []string, error) {
	exe, err := exec.LookPath("bwrap")
	if err != nil {
		return "", nil, fmt.Errorf("%w: bwrap introuvable", ErrSandbox)
	}
	args := []string{"--unshare-all", "--share-net", "--die-with-parent", "--new-session"}
	for _, d := range systemDirs {
		if _, err := os.Stat(d); err == nil {
			args = append(args, "--ro-bind", d, d)
		}
	}
	args = append(args, "--proc", "/proc", "--dev", "/dev", "--tmpfs", "/tmp")
	seen := map[string]bool{}
	bind := func(flag, p string) {
		p = filepath.Clean(p)
		if p == "." || seen[p] {
			return
		}
		if _, err := os.Stat(p); err != nil {
			return
		}
		seen[p] = true
		args = append(args, flag, p, p)
	}
	write := append([]string{dir}, c.Sandbox.Write...)
	if c.Home != "" {
		write = append(write, c.Home)
	}
	for _, p := range write {
		bind("--bind", p)
	}
	for _, p := range c.Sandbox.Read {
		bind("--ro-bind", p)
	}
	if dir != "" {
		args = append(args, "--chdir", dir)
	}
	return exe, args, nil
}

// command prepares a process of Claude Code: in the folder of the student's account, and in the
// sandbox when there is one. The sandbox is mandatory once asked for: without bwrap nothing runs.
func (c Client) command(ctx context.Context, dir string, env []string, args ...string) (*exec.Cmd, error) {
	bin := c.Bin
	if c.Sandbox == nil {
		cmd := exec.CommandContext(ctx, bin, args...)
		cmd.Dir = dir
		cmd.Env = env
		return cmd, nil
	}
	// Inside the sandbox PATH may not mean the same: the executable is looked up here.
	if p, err := exec.LookPath(bin); err == nil {
		if r, err := filepath.EvalSymlinks(p); err == nil {
			bin = r
		}
	}
	exe, wrap, err := c.bwrap(dir)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, exe, append(append(wrap, "--", bin), args...)...)
	cmd.Dir = dir
	cmd.Env = env
	return cmd, nil
}

// env is the environment of the process: the account of the student, not the one of the server.
func (c Client) env() ([]string, error) {
	env := environ(os.Environ())
	if c.Home == "" {
		return env, nil
	}
	config, home := filepath.Join(c.Home, "claude"), filepath.Join(c.Home, "home")
	for _, d := range []string{config, home} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return nil, err
		}
	}
	env = slicesDeleteEnv(env, "CLAUDE_CONFIG_DIR", "HOME")
	return append(env, "CLAUDE_CONFIG_DIR="+config, "HOME="+home), nil
}

func slicesDeleteEnv(env []string, names ...string) []string {
	out := env[:0:0]
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		drop := false
		for _, n := range names {
			drop = drop || name == n
		}
		if !drop {
			out = append(out, kv)
		}
	}
	return out
}

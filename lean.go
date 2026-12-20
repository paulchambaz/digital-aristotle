package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Lean and Mathlib let the builder prove what a course states. They are fetched once, in
// <data>/lean: the toolchain by elan (the official one, whose compiled Mathlib can be
// downloaded), and a project depending on Mathlib at the same version.
const (
	leanVersion = "v4.35.0"
	leanUsage   = `usage: digital-aristotle lean install [-data dir]
       digital-aristotle lean check [-dir project] file.lean`
)

// leanProject is the project with Mathlib, under the data.
func leanProject(data string) string { return filepath.Join(data, "lean", "projet") }

// leanReady says whether Lean and Mathlib were installed in the data.
func leanReady(data string) bool {
	_, err := os.Stat(filepath.Join(leanProject(data), ".lake", "packages", "mathlib", ".lake", "build"))
	return err == nil
}

// leanEnv is the environment of elan and lake for a project: their own home, beside it.
func leanEnv(project string) []string {
	return append(os.Environ(), "ELAN_HOME="+filepath.Join(filepath.Dir(project), "elan"), "MATHLIB_NO_CACHE_ON_UPDATE=1")
}

func leanCommand(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(leanUsage)
	}
	flags := flag.NewFlagSet("lean "+args[0], flag.ContinueOnError)
	data := flags.String("data", "data", "directory of the data, where lean/ is made")
	dir := flags.String("dir", "", "the Lean project with Mathlib (default: <data>/lean/projet)")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	abs, err := filepath.Abs(*data)
	if err != nil {
		return err
	}
	switch args[0] {
	case "install":
		return leanInstall(abs, out)
	case "check":
		if flags.NArg() != 1 {
			return errors.New(leanUsage)
		}
		project := *dir
		if project == "" {
			project = leanProject(abs)
		}
		ok, report, err := leanCheck(context.Background(), project, flags.Arg(0))
		if err != nil {
			return err
		}
		fmt.Fprint(out, report)
		if !ok {
			return errors.New("la preuve ne passe pas")
		}
		return nil
	}
	return errors.New(leanUsage)
}

// leanInstall makes <data>/lean: the toolchain, the project, and the compiled Mathlib (several
// gigabytes, downloaded rather than compiled).
func leanInstall(data string, out io.Writer) error {
	if _, err := exec.LookPath("elan"); err != nil {
		return errors.New("elan introuvable : il vient de la flake (nix develop), ou de https://github.com/leanprover/elan")
	}
	project := leanProject(data)
	if err := os.MkdirAll(project, 0o755); err != nil {
		return err
	}
	files := map[string]string{
		"lean-toolchain": "leanprover/lean4:" + leanVersion + "\n",
		"lakefile.toml": `name = "projet"
defaultTargets = []

[[require]]
name = "mathlib"
scope = "leanprover-community"
rev = "` + leanVersion + `"
`,
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(project, name), []byte(text), 0o644); err != nil {
			return err
		}
	}
	env := leanEnv(project)
	run := func(dir, name string, args ...string) error {
		fmt.Fprintf(out, "$ %s %s\n", name, strings.Join(args, " "))
		cmd := exec.Command(name, args...)
		cmd.Dir, cmd.Env, cmd.Stdout, cmd.Stderr = dir, env, out, out
		return cmd.Run()
	}
	steps := [][]string{
		{"elan", "toolchain", "install", "leanprover/lean4:" + leanVersion},
		{"elan", "run", "leanprover/lean4:" + leanVersion, "lake", "update"},
		{"elan", "run", "leanprover/lean4:" + leanVersion, "lake", "exe", "cache", "get"},
	}
	for _, s := range steps {
		if err := run(project, s[0], s[1:]...); err != nil {
			return fmt.Errorf("%s : %w", strings.Join(s, " "), err)
		}
	}
	test := filepath.Join(project, "Essai.lean")
	if err := os.WriteFile(test, []byte("import Mathlib\n\nexample (x : ℝ) : x ^ 2 ≥ 0 := by positivity\n\nexample (z : ℂ) : z * 1 = z := by simp\n"), 0o644); err != nil {
		return err
	}
	ok, report, err := leanCheck(context.Background(), project, test)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("Mathlib installé mais l'essai ne passe pas :\n%s", report)
	}
	fmt.Fprintf(out, "Lean et Mathlib prêts dans %s\n", project)
	return nil
}

// leanCheck compiles a file against Mathlib. A proof passes when Lean says nothing wrong: no
// error, and no sorry left.
func leanCheck(ctx context.Context, project, file string) (bool, string, error) {
	file, err := filepath.Abs(file)
	if err != nil {
		return false, "", err
	}
	if _, err := os.Stat(file); err != nil {
		return false, "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "elan", "run", "leanprover/lean4:"+leanVersion, "lake", "env", "lean", file)
	cmd.Dir, cmd.Env = project, leanEnv(project)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	var output bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &output
	err = cmd.Run()
	text := strings.TrimSpace(output.String())
	if ctx.Err() != nil {
		return false, "trop long : la preuve n'a pas fini en 10 minutes\n", nil
	}
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return false, "", err
	}
	if strings.Contains(text, "declaration uses 'sorry'") || strings.Contains(text, "declaration uses `sorry`") {
		return false, text + "\nrefusé : la preuve contient sorry\n", nil
	}
	if err != nil || strings.Contains(text, ": error") {
		return false, text + "\n", nil
	}
	if text == "" {
		text = "OK : la preuve passe"
	}
	return true, text + "\n", nil
}

// Package verify checks the mathematics of the tutor: an exercise is kept only once its solution has
// been found again from its statement, and an answer is judged by computation, never by eye.
//
// The work is done by a Python program (sympy, mpmath), embedded here and written next to the
// command of the tutor; each request is one process, given a few seconds. The tutor writes data,
// never code: the kind of exercise, its variables and their domains, its formulas, the answer
// it claims. See py/kinds.py for the kinds and py/compare.py for the rules of comparison.
package verify

import (
	"bytes"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

//go:embed py/*.py
var files embed.FS

// The verdicts of Check.
const (
	Right   = "juste"
	Wrong   = "faux"
	Unknown = "indetermine"
)

// Checker runs the verifier.
type Checker struct {
	Python string // the interpreter, with sympy and mpmath
	Dir    string // where Install wrote the program
}

// Request is one question to the verifier.
type Request struct {
	Op       string          `json:"op"`
	Exercise json.RawMessage `json:"exercise,omitempty"`
	Answer   string          `json:"answer,omitempty"`
	Template json.RawMessage `json:"template,omitempty"`
	Seed     int             `json:"seed,omitempty"`
	Tries    int             `json:"tries,omitempty"` // draws of parameters before giving up, 6 by default
	Code     string          `json:"code,omitempty"`
	Requests []Request       `json:"requests,omitempty"`
}

// Response is what it answered. Reason is in French, for the tutor.
type Response struct {
	OK        bool            `json:"ok"`
	Verdict   string          `json:"verdict"`
	FormOK    *bool           `json:"forme_ok"`
	Note      string          `json:"note"`
	Reason    string          `json:"raison"`
	Statement string          `json:"enonce"`
	Exercise  json.RawMessage `json:"exercise"`
	Output    string          `json:"output"`
	Responses []Response      `json:"responses"`
	Trace     string          `json:"trace"`
}

// Counts says whether an answer judged so counts as a success: right, and in the form asked.
func (r Response) Counts() bool {
	return r.Verdict == Right && (r.FormOK == nil || *r.FormOK)
}

// seconds is the time of each operation, a little more than the program gives itself.
var seconds = map[string]time.Duration{"register": 30, "check": 12, "draw": 45, "render": 20, "calc": 20}

// ErrNoPython is returned when there is no interpreter to run the verifier.
var ErrNoPython = errors.New("vérificateur indisponible : pas de python avec sympy (voir -python)")

// Find is the real path of the interpreter, so that it can be run from inside the sandbox of a
// student, which sees /nix but not the profiles that link to it. Empty when there is none.
func Find(python string) string {
	if python == "" {
		return ""
	}
	p, err := exec.LookPath(python)
	if err != nil {
		return ""
	}
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	return p
}

// Install writes the program in dir, when it changed.
func Install(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return fs.WalkDir(files, "py", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := files.ReadFile(path)
		if err != nil {
			return err
		}
		target := filepath.Join(dir, filepath.Base(path))
		if old, err := os.ReadFile(target); err == nil && bytes.Equal(old, data) {
			return nil
		}
		tmp := target + ".tmp"
		if err := os.WriteFile(tmp, data, 0o644); err != nil {
			return err
		}
		return os.Rename(tmp, target)
	})
}

// Run asks one question.
func (c Checker) Run(ctx context.Context, req Request) (Response, error) {
	if c.Python == "" {
		return Response{}, ErrNoPython
	}
	limit := seconds[req.Op]
	if limit == 0 {
		limit = 20
	}
	if req.Op == "batch" {
		limit = 0
		for _, r := range req.Requests {
			limit += max(seconds[r.Op], 10)
		}
	}
	ctx, cancel := context.WithTimeout(ctx, limit*time.Second)
	defer cancel()
	body, err := json.Marshal(req)
	if err != nil {
		return Response{}, err
	}
	cmd := exec.CommandContext(ctx, c.Python, "-I", filepath.Join(c.Dir, "main.py"))
	cmd.Stdin = bytes.NewReader(body)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	cmd.Env = append(os.Environ(), "OMP_NUM_THREADS=1", "OPENBLAS_NUM_THREADS=1", "MKL_NUM_THREADS=1", "PYTHONHASHSEED=0")
	// Whatever it started is stopped with it.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	err = cmd.Run()
	if ctx.Err() != nil {
		return Response{Verdict: Unknown, Note: "TIMEOUT", Reason: "trop long à vérifier"}, nil
	}
	var res Response
	if jerr := json.Unmarshal(out.Bytes(), &res); jerr != nil {
		detail := strings.TrimSpace(errOut.String())
		if len(detail) > 400 {
			detail = detail[len(detail)-400:]
		}
		if err == nil {
			err = jerr
		}
		return Response{}, fmt.Errorf("vérificateur : %v %s", err, detail)
	}
	return res, nil
}

// Register checks an exercise before it is asked: OK with its statement, or the reason why not.
func (c Checker) Register(ctx context.Context, exercise json.RawMessage) (Response, error) {
	return c.Run(ctx, Request{Op: "register", Exercise: exercise})
}

// Check judges an answer to a registered exercise.
func (c Checker) Check(ctx context.Context, exercise json.RawMessage, answer string) (Response, error) {
	return c.Run(ctx, Request{Op: "check", Exercise: exercise, Answer: answer})
}

// Draw makes an exercise of a template of a bank, with its parameters drawn from seed, and checks it.
func (c Checker) Draw(ctx context.Context, template json.RawMessage, seed int) (Response, error) {
	return c.Run(ctx, Request{Op: "draw", Template: template, Seed: seed})
}

// Version changes with the program: what was verified by another one is verified again.
func Version() string {
	h := sha256.New()
	_ = fs.WalkDir(files, "py", func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			data, _ := files.ReadFile(path)
			h.Write(data)
		}
		return nil
	})
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// Available says whether the verifier can run here, in a short sentence.
func (c Checker) Available(ctx context.Context) (bool, string) {
	if c.Python == "" {
		return false, "pas de python (voir -python ou MATH_PYTHON)"
	}
	res, err := c.Run(ctx, Request{Op: "check", Exercise: json.RawMessage(`{"kind":"value","data":{"expr":"e^(iπ)"},"answer":"-1"}`), Answer: "-1"})
	if err != nil {
		return false, err.Error()
	}
	if res.Verdict != Right {
		return false, "répond mal : " + res.Reason
	}
	return true, c.Python
}

package claude

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestClassify(t *testing.T) {
	for text, want := range map[string]error{
		"Not logged in · Please run /login":                        ErrNotConnected,
		"OAuth token has expired":                                  ErrExpired,
		"API Error: 401 authentication_error":                      ErrExpired,
		"Claude usage limit reached. Your limit will reset at 5pm": ErrLimit,
		"API Error: 429 rate_limit_error":                          ErrLimit,
		"API Error: 529 overloaded_error":                          ErrUnavailable,
		"getaddrinfo ENOTFOUND api.anthropic.com":                  ErrUnavailable,
		"something odd":                                            nil,
	} {
		err := failure(text)
		if !errors.Is(err, want) && want != nil {
			t.Errorf("%q: %v", text, err)
		}
		if want == nil && (errors.Is(err, ErrNotConnected) || errors.Is(err, ErrLimit) || errors.Is(err, ErrExpired) || errors.Is(err, ErrUnavailable)) {
			t.Errorf("%q classified: %v", text, err)
		}
		if !strings.HasPrefix(err.Error(), "claude: ") {
			t.Error(err)
		}
		if msg := Explain(err); strings.Contains(msg, text) || msg == "" {
			t.Errorf("technical text shown: %q", msg)
		}
	}
}

// scripted is a claude that fails the way the real one does.
func scripted(t *testing.T, body string) Client {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "claude")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
	return Client{Bin: bin}
}

func TestAskFailures(t *testing.T) {
	out := `echo '{"type":"result","subtype":"success","is_error":true,"result":"Not logged in · Please run /login","session_id":"s"}'`
	_, err := scripted(t, out).Ask(t.Context(), Request{Prompt: "x", Dir: t.TempDir()}, func(string) {})
	if !errors.Is(err, ErrNotConnected) {
		t.Fatal(err)
	}
	// Dying with the reason on stderr is told apart as well.
	_, err = scripted(t, `echo "API Error: 529 overloaded" >&2; exit 1`).Ask(t.Context(), Request{Prompt: "x", Dir: t.TempDir()}, func(string) {})
	if !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
}

func TestSessionOfAnotherAccount(t *testing.T) {
	// The first message resumes a session this account does not have: it is asked again, fresh.
	c := scripted(t, `case "$*" in *--resume*) echo '{"type":"result","subtype":"success","is_error":true,"result":"No conversation found with session ID: abc"}' ;;
*) echo '{"type":"result","subtype":"success","result":"salve","session_id":"new"}' ;; esac`)
	reply, err := c.Ask(t.Context(), Request{Prompt: "x", SessionID: "abc", Dir: t.TempDir()}, func(string) {})
	if err != nil || reply.Text != "salve" || reply.SessionID != "new" {
		t.Fatal(reply, err)
	}
}

func TestHomeEnvironment(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", "/server/claude")
	env, err := Client{Home: home}.env()
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(env, "\n")
	if !strings.Contains(joined, "CLAUDE_CONFIG_DIR="+home+"/claude") || !strings.Contains(joined, "HOME="+home+"/home") || strings.Contains(joined, "/server/claude") {
		t.Fatal(joined)
	}
	if st, err := os.Stat(filepath.Join(home, "claude")); err != nil || st.Mode().Perm() != 0o700 {
		t.Fatal(st, err)
	}
}

func TestSandboxFailsClosed(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	c := Client{Bin: "claude", Sandbox: &Sandbox{}}
	_, err := c.Ask(t.Context(), Request{Prompt: "x", Dir: t.TempDir()}, func(string) {})
	if !errors.Is(err, ErrSandbox) {
		t.Fatal("ran without a sandbox:", err)
	}
}

// TestSandboxEscape runs a real bubblewrap: the student sees their own folder and nothing else.
func TestSandboxEscape(t *testing.T) {
	bwrap, err := exec.LookPath("bwrap")
	if err != nil {
		t.Skip("no bubblewrap")
	}
	data := t.TempDir()
	mine, other := filepath.Join(data, "users", "alice"), filepath.Join(data, "users", "bob")
	for _, d := range []string{mine, other} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for path, text := range map[string]string{filepath.Join(data, "accounts.db"): "db", filepath.Join(other, "secret"): "bob", filepath.Join(mine, "mine"): "alice"} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	c := Client{Bin: "sh", Home: mine, Sandbox: &Sandbox{}}
	cmd, err := c.command(t.Context(), mine, os.Environ(), "-c",
		"cat "+filepath.Join(mine, "mine")+"; echo > "+filepath.Join(mine, "wrote")+"; cat "+filepath.Join(data, "accounts.db")+"; cat "+filepath.Join(other, "secret")+"; ls "+filepath.Join(data, "users"))
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Path != bwrap {
		t.Fatal(cmd.Path)
	}
	out, _ := cmd.CombinedOutput()
	got := string(out)
	if !strings.Contains(got, "alice") || strings.Contains(got, "db") && !strings.Contains(got, "No such file") || strings.Contains(got, "bob\n") {
		t.Fatal(got)
	}
	if strings.Count(got, "No such file") < 2 || strings.Contains(got, "bob") && !strings.Contains(got, "No such file or directory") {
		t.Fatal(got)
	}
	if _, err := os.Stat(filepath.Join(mine, "wrote")); err != nil {
		t.Fatal("cannot write in its own folder:", err)
	}
}

// Claude Code reports a conversation it does not know in "errors", with an empty "result".
func TestSessionFallbackFromErrors(t *testing.T) {
	c := scripted(t, `case "$*" in *--resume*) echo '{"type":"result","subtype":"error_during_execution","is_error":true,"errors":["No conversation found with session ID: abc"]}' ;;
*) echo '{"type":"result","subtype":"success","is_error":false,"result":"bonjour","session_id":"new"}' ;; esac`)
	reply, err := c.Ask(t.Context(), Request{Prompt: "salut", SessionID: "abc", Dir: t.TempDir()}, func(string) {})
	if err != nil || reply.Text != "bonjour" {
		t.Fatal(reply, err)
	}
}

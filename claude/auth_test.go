package claude

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// fake is a claude executable that signs in by reading a code, and tells a status.
func fake(t *testing.T) Client {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "claude")
	script := `#!/bin/sh
case "$2" in
status) echo '{"loggedIn": true, "authMethod": "claude.ai", "subscriptionType": "pro", "email": "a@b.c", "loginExpiresAt": "2030-01-02T03:04:05Z"}' ;;
login) printf 'Opening browser\nvisit:\n\033]8;;https://claude.ai/oauth/authorize?x=1\033\\https://claude.ai/oauth/authorize?x=1\033]8;;\033\\\nPaste code here > '
  read code; [ "$code" = good ] ;;
esac
`
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return Client{Bin: bin}
}

func TestStatus(t *testing.T) {
	s, err := fake(t).Status(t.Context())
	if err != nil || !s.LoggedIn || s.Plan != "pro" || s.Email != "a@b.c" || s.Expires.Year() != 2030 {
		t.Fatal(s, err)
	}
}

func TestLogin(t *testing.T) {
	c := &Connection{Client: fake(t)}
	wait := func(done func(Login) bool) Login {
		for range 100 {
			if st := c.State(); done(st) {
				return st
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatal("no progress", c.State())
		return Login{}
	}
	if err := c.Begin(); err != nil {
		t.Fatal(err)
	}
	if st := wait(func(l Login) bool { return l.URL != "" }); st.URL != "https://claude.ai/oauth/authorize?x=1" || !st.Running {
		t.Fatal(st)
	}
	if err := c.Code("good"); err != nil {
		t.Fatal(err)
	}
	if st := wait(func(l Login) bool { return !l.Running }); st.Error != "" {
		t.Fatal(st)
	}
	// A wrong code ends in a failure the page can tell.
	if err := c.Begin(); err != nil {
		t.Fatal(err)
	}
	wait(func(l Login) bool { return l.URL != "" })
	if err := c.Code("bad"); err != nil {
		t.Fatal(err)
	}
	if st := wait(func(l Login) bool { return !l.Running }); st.Error == "" {
		t.Fatal("failure not told")
	}
	// Cancelling ends one that waits.
	if err := c.Begin(); err != nil {
		t.Fatal(err)
	}
	c.Cancel()
	if c.State().Running {
		t.Fatal("still running")
	}
	if err := c.Code("x"); err == nil {
		t.Fatal("code sent to nobody")
	}
}

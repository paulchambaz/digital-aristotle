package claude

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Status is what Claude Code says of the account it is signed in to.
type Status struct {
	LoggedIn bool
	Method   string // claude.ai (a subscription) or console (API billing)
	Plan     string // pro, max…
	Email    string
	Expires  time.Time // zero if it does not expire
}

// Status asks `claude auth status`, with the environment the conversations run in.
func (c Client) Status(ctx context.Context) (Status, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	env, err := c.env()
	if err != nil {
		return Status{}, err
	}
	cmd := exec.CommandContext(ctx, c.Bin, "auth", "status", "--json")
	cmd.Dir = os.TempDir()
	cmd.Env = env
	out, err := cmd.Output()
	var reply struct {
		LoggedIn         bool   `json:"loggedIn"`
		AuthMethod       string `json:"authMethod"`
		Email            string `json:"email"`
		SubscriptionType string `json:"subscriptionType"`
		LoginExpiresAt   string `json:"loginExpiresAt"`
	}
	// A refusal (not signed in) may exit with a failure and still say so in JSON.
	if jerr := json.Unmarshal(out, &reply); jerr != nil {
		return Status{}, errors.Join(err, jerr)
	}
	s := Status{LoggedIn: reply.LoggedIn, Method: reply.AuthMethod, Plan: reply.SubscriptionType, Email: reply.Email}
	if t, err := time.Parse(time.RFC3339, reply.LoginExpiresAt); err == nil {
		s.Expires = t
	}
	return s, nil
}

// Check sends one short message, to see that conversations really work.
func (c Client) Check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	reply, err := c.Ask(ctx, Request{Prompt: "Réponds seulement : OK", Dir: os.TempDir()}, func(string) {})
	if err != nil {
		return err
	}
	if strings.TrimSpace(reply.Text) == "" {
		return errors.New("réponse vide")
	}
	return nil
}

// Login is the state of a sign-in in progress.
type Login struct {
	URL     string // the page where the student signs in, once Claude Code gave it
	Running bool
	Error   string // why the last one failed
}

// Connection runs `claude auth login` for the web page: Claude Code prints an address to open,
// and may ask for the code the page then shows.
type Connection struct {
	Client Client

	mu    sync.Mutex
	cmd   *exec.Cmd
	stdin io.WriteCloser
	state Login
	text  bytes.Buffer
}

var (
	escapes = regexp.MustCompile("\x1b\\][^\x07\x1b]*(\x07|\x1b\\\\)|\x1b\\[[0-9;?]*[A-Za-z]")
	address = regexp.MustCompile(`https://\S+`)
)

// State of the sign-in.
func (c *Connection) State() Login {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state
}

// Begin starts a sign-in, ending the one in progress.
func (c *Connection) Begin() error {
	c.Cancel()
	c.mu.Lock()
	defer c.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	cmd := exec.CommandContext(ctx, c.Client.Bin, "auth", "login")
	cmd.Dir = os.TempDir()
	// No browser opens on the machine of the server: the page gives the address.
	env, err := c.Client.env()
	if err != nil {
		cancel()
		return err
	}
	cmd.Env = append(env, "BROWSER=true")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return err
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		cancel()
		return err
	}
	c.cmd, c.stdin, c.state = cmd, stdin, Login{Running: true}
	c.text.Reset()
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := out.Read(buf)
			if n > 0 {
				c.mu.Lock()
				if c.cmd == cmd {
					c.text.Write(buf[:n])
					if c.state.URL == "" {
						clean := escapes.ReplaceAllString(c.text.String(), "")
						c.state.URL = address.FindString(clean)
					}
				}
				c.mu.Unlock()
			}
			if err != nil {
				break
			}
		}
		err := cmd.Wait()
		cancel()
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.cmd != cmd {
			return // ended by a new sign-in or a cancel
		}
		c.state.Running = false
		if err != nil {
			c.state.Error = fmt.Sprintf("la connexion a échoué (%v)", err)
			if ctx.Err() != nil {
				c.state.Error = "la connexion a pris trop de temps"
			}
		}
	}()
	return nil
}

// Code gives the code the sign-in page showed to the process that waits for it.
func (c *Connection) Code(code string) error {
	code = strings.TrimSpace(code)
	if code == "" || strings.ContainsAny(code, "\r\n") {
		return errors.New("code vide")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cmd == nil || !c.state.Running {
		return errors.New("aucune connexion en cours")
	}
	_, err := io.WriteString(c.stdin, code+"\n")
	return err
}

// Cancel ends the sign-in in progress.
func (c *Connection) Cancel() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cmd != nil && c.state.Running {
		_ = c.cmd.Process.Kill()
		c.state.Running = false
	}
	c.cmd = nil
}

// Connections keeps the sign-in of each student: everyone connects their own account.
type Connections struct {
	For func(user string) Client // the client of the account of a student

	mu sync.Mutex
	of map[string]*Connection
}

// Of is the connection of one student.
func (c *Connections) Of(user string) *Connection {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.of == nil {
		c.of = map[string]*Connection{}
	}
	if c.of[user] == nil {
		c.of[user] = &Connection{Client: c.For(user)}
	}
	return c.of[user]
}

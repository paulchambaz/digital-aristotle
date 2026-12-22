// Command digital-aristotle serves the web interface of the private tutor.
package main

import (
	"cmp"
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/a-h/templ"
	"github.com/paulchambaz/flash"

	"digital-aristotle/cards"
	"digital-aristotle/chat"
	"digital-aristotle/exam"
	"digital-aristotle/home"
	"digital-aristotle/study"
	"digital-aristotle/tutor"
	"digital-aristotle/verify"
	"digital-aristotle/web"
)

//go:embed agents
var agentFiles embed.FS

// template is the typst template every new course starts with.
//
//go:embed agents/builder/template.typ
var template []byte

// iconFiles is what the builder makes the 3D icon of a course with: emblem.py and two examples.
//
//go:embed web/model/courses/*.py
var iconFiles embed.FS

// openState opens the cards and the progress kept in data.
func openState(data, course string, grader flash.Grader) (*cards.Service, *study.Progress, func(), error) {
	collection, err := flash.OpenCollection(filepath.Join(data, "decks"), flash.DefaultParams())
	if err != nil {
		return nil, nil, nil, err
	}
	review := cards.New(collection, filepath.Join(course, "decks"), grader, threshold)
	progress, err := study.Open(course, filepath.Join(data, "progress.db"), func(node string) (study.Deck, error) {
		total, remaining, err := review.Progress(node)
		d := study.Deck{Exists: total > 0, Validated: total > 0 && remaining == 0, Total: total, Remaining: remaining}
		if err == nil && d.Exists {
			d.Blocked, _, err = review.Refusal(node)
		}
		return d, err
	})
	if err != nil {
		return nil, nil, nil, errors.Join(err, collection.Close())
	}
	progress.Cards = review.Activity
	progress.Tile = func(node string) (templ.Component, error) {
		item, ok, err := review.Item(node)
		if err != nil || !ok {
			return nil, err
		}
		return cards.DeckTile(item, false), nil
	}
	progress.Closed = func() (bool, error) {
		gate, err := review.Gate()
		return !gate.Open(), err
	}
	review.Title = func(deck string) string {
		n, _ := progress.Graph.Node(deck)
		return n.Title
	}
	review.After = func(deck string) (string, string) {
		to := func(node string) (string, string) {
			path, err := progress.Resume(node)
			if err != nil {
				return "", ""
			}
			return "Continuer", path
		}
		if v, err := progress.Show(deck); err == nil && v.Status != study.Mastered {
			if _, ok := progress.Graph.Node(deck); ok {
				return to(deck)
			}
		}
		gate, err := review.Gate()
		if err == nil && !gate.Open() && len(gate.Todo) > 0 && gate.Todo[0].Deck != deck {
			return "Continuer", "/cards/" + gate.Todo[0].Deck
		}
		views, err := progress.All()
		if err != nil {
			return "", ""
		}
		if n, _ := study.Next(views); n != nil && n.Node.ID != deck {
			return to(n.Node.ID)
		}
		return "Continuer", "/exams"
	}
	review.Unlocked = func(deck string) (bool, error) {
		if _, ok := progress.Graph.Node(deck); !ok {
			return true, nil
		}
		v, err := progress.Show(deck)
		return v.Status != study.Locked, err
	}
	return review, progress, func() { _ = progress.Close(); _ = collection.Close() }, nil
}

const threshold = 0.7 // score to accept a keyword and the meaning of a card

// routes are the pages of one course for one account.
func routes(chats *chat.Service, t tutor.Tutor, writer *study.Writer, exams *exam.Service) http.Handler {
	mux := http.NewServeMux()
	home.Mount(mux, t.Review, t.Progress, exams)
	exams.Mount(mux)
	t.Mount(mux, chats)
	chats.Mount(mux)
	t.Review.Mount(mux)
	study.Mount(mux, t.Progress, writer)
	mux.HandleFunc("/", web.NotFound)
	return mux
}

// openExams opens the written work kept in data.
func openExams(progress *study.Progress, review *cards.Service, c study.Asker, data string) (*exam.Service, error) {
	author, err := instructions(progress.Course, "agents/admin/EXAM.md")
	if err != nil {
		return nil, err
	}
	grader, err := instructions(progress.Course, "agents/admin/GRADE.md")
	if err != nil {
		return nil, err
	}
	work := filepath.Join(data, "admin")
	if err := os.MkdirAll(work, 0o700); err != nil {
		return nil, err
	}
	exams, err := exam.Open(exam.Config{Progress: progress, Claude: c, Author: author, Grader: grader,
		Database: filepath.Join(data, "progress.db"), Dir: filepath.Join(data, "exams"), Work: work,
		Known: func() ([]string, error) {
			words, err := review.Known()
			lines := make([]string, len(words))
			for i, w := range words {
				lines[i] = w.Latin + " = " + w.French
			}
			return lines, err
		}})
	if err != nil {
		return nil, err
	}
	progress.Exams = exams.Lines
	progress.Taken = func() (int, error) {
		p, err := exams.Profile()
		return len(p.Exams), err
	}
	progress.Weak = func() ([]string, error) {
		p, err := exams.Profile()
		var ids []string
		for _, n := range p.Nodes {
			if n.Weak() {
				ids = append(ids, n.Node.ID)
			}
		}
		return ids, err
	}
	return exams, nil
}

func newChats(c chat.Asker, data, workdir string, t tutor.Tutor) (*chat.Service, error) {
	files, err := fs.Sub(agentFiles, "agents")
	if err != nil {
		return nil, err
	}
	agent, err := chat.LoadAgent(files, tutor.Agent)
	if err != nil {
		return nil, err
	}
	agent.Dir = workdir
	return chat.New(c, filepath.Join(data, "chats"), "/chat", t.Chat(agent))
}

// instructions are an embedded file followed by what the course says of itself.
func instructions(course, file string) (string, error) {
	text, err := agentFiles.ReadFile(file)
	if err != nil {
		return "", err
	}
	info, err := study.LoadInfo(course)
	return string(text) + "\n" + info.About(), err
}

// localOnly refuses unknown Host headers, so a web page cannot reach the server
// by pointing its own domain at this machine (DNS rebinding).
func localOnly(hosts []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			next.ServeHTTP(w, r) // asked by address, by whoever watches the site
			return
		}
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		if !slices.Contains(hosts, host) {
			web.Error(w, r, http.StatusForbidden, "Cette adresse n'est pas autorisée (voir -hosts).")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	if len(os.Args) > 1 {
		commands := map[string]func([]string) error{
			"study":   func(args []string) error { return studyCommand(args, os.Stdin, os.Stdout) },
			"invite":  func(args []string) error { return inviteCommand(args, os.Stdout) },
			"course":  func(args []string) error { return courseCommand(args, os.Stdout) },
			"reset":   func(args []string) error { return resetCommand(args, os.Stdout) },
			"backup":  func(args []string) error { return backupCommand(args, os.Stdout) },
			"restore": func(args []string) error { return restoreCommand(args, os.Stdout) },
			"lean":    func(args []string) error { return leanCommand(args, os.Stdout) },
			// Writes the list of the texts of the site, which a student may have replaced.
			"strings": func(args []string) error {
				n, err := web.WriteCatalog(".", "web/ui-catalog.json")
				fmt.Fprintf(os.Stdout, "%d textes dans web/ui-catalog.json\n", n)
				return err
			},
		}
		if run, ok := commands[os.Args[1]]; ok {
			if err := run(os.Args[2:]); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		}
	}
	var c config
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	data := flag.String("data", "data", "directory of the accounts and of what they did")
	courses := flag.String("courses", "courses", "directory of the courses")
	hosts := flag.String("hosts", "localhost,127.0.0.1,::1", "accepted Host names, comma separated")
	flag.StringVar(&c.claude.Bin, "claude", "claude", "Claude Code executable")
	flag.StringVar(&c.claude.Model, "model", "", "Claude model of the students who chose none, empty for the CLI default")
	flag.BoolVar(&c.sandbox, "sandbox", true, "run the Claude of the students in bubblewrap, seeing only their own folder (never turn it off on a server)")
	flag.StringVar(&c.typst, "typst", "typst", "typst executable, compiling the sheets")
	flag.StringVar(&c.scanimage, "scanimage", "scanimage", "scanimage executable, scanning exam copies")
	flag.StringVar(&c.whisper, "whisper-url", os.Getenv("WHISPER_URL"), "whisper-server address, writing down what the student says (default: $WHISPER_URL, empty: no voice)")
	flag.StringVar(&c.notify, "notify", "", "command run with the warnings of the exam clock as argument")
	python := flag.String("python", cmp.Or(os.Getenv("MATH_PYTHON"), "python3"), "python with sympy, checking the mathematics of the tutor (default: $MATH_PYTHON)")
	ollama := flag.String("ollama-url", cmp.Or(os.Getenv("OLLAMA_URL"), "http://127.0.0.1:11434/v1/systemone"), "Ollama decision endpoint (d3) grading the cards (default: $OLLAMA_URL)")
	ollamaModel := flag.String("ollama-model", "d3:4b", "Ollama model grading the cards")
	flag.Parse()
	c.onboarding = true
	level := slog.LevelInfo
	_ = level.UnmarshalText([]byte(os.Getenv("LOG_LEVEL"))) // debug, info, warn or error
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})))

	var err error
	if c.data, err = filepath.Abs(*data); err != nil {
		log.Fatal(err)
	}
	if c.courses, err = filepath.Abs(*courses); err != nil {
		log.Fatal(err)
	}
	if c.exe, err = os.Executable(); err != nil {
		log.Fatal(err)
	}
	// Found here, outside the sandbox of the students, which sees /nix but not the profiles.
	c.python = verify.Find(*python)
	c.lean = leanProject(c.data)
	// The credentials stay out of the command line.
	c.ollama = *ollama
	c.grader = flash.NewEvaluator(flash.EvalConfig{OllamaURL: *ollama, Model: *ollamaModel, Threshold: threshold,
		Username: os.Getenv("OLLAMA_USER"), Password: os.Getenv("OLLAMA_PASSWORD")})
	site, err := newSite(c)
	if err != nil {
		log.Fatal(err)
	}
	if err := site.resume(); err != nil {
		log.Fatal(err)
	}
	server := &http.Server{Addr: *addr, Handler: localOnly(strings.Split(*hosts, ","), site.handler()), ReadHeaderTimeout: 10 * time.Second}
	// An update stops the site with a signal: what is being answered is finished, then the databases are closed.
	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		<-stop.Done()
		ctx, done := context.WithTimeout(context.Background(), 10*time.Second)
		defer done()
		if err := server.Shutdown(ctx); err != nil {
			slog.Warn(fmt.Sprintf("shutdown: %v", err))
		}
	}()
	slog.Info(fmt.Sprintf("listening on http://%s", *addr))
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	<-finished
	site.close()
	slog.Info("stopped")
}

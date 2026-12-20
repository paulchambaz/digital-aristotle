package verify

import (
	"cmp"
	"context"
	"encoding/json"
	"os"
	"testing"
)

// checker is the verifier of the tests, or a skip when this machine has no python with sympy
// (the dev shell gives one, as MATH_PYTHON).
func checker(t *testing.T) Checker {
	t.Helper()
	c := Checker{Python: Find(cmp.Or(os.Getenv("MATH_PYTHON"), "python3")), Dir: t.TempDir()}
	if err := Install(c.Dir); err != nil {
		t.Fatal(err)
	}
	if ok, why := c.Available(context.Background()); !ok {
		t.Skip("pas de vérificateur : " + why)
	}
	return c
}

type trap struct {
	Name     string          `json:"name"`
	Exercise json.RawMessage `json:"exercise"`
	Answer   string          `json:"answer"`
	Want     string          `json:"want"`
	Note     string          `json:"note"`
}

// TestTraps goes through the known traps of computer algebra, in both directions: a right answer
// written otherwise is accepted, a wrong one refused, and what cannot be told is « indéterminé ».
func TestTraps(t *testing.T) {
	c := checker(t)
	data, err := os.ReadFile("testdata/traps.json")
	if err != nil {
		t.Fatal(err)
	}
	var traps []trap
	if err := json.Unmarshal(data, &traps); err != nil {
		t.Fatal(err)
	}
	var reqs []Request
	for _, tr := range traps {
		reqs = append(reqs, Request{Op: "register", Exercise: tr.Exercise})
		if tr.Want != "refuse" {
			reqs = append(reqs, Request{Op: "check", Exercise: tr.Exercise, Answer: tr.Answer})
		}
	}
	res, err := c.Run(context.Background(), Request{Op: "batch", Requests: reqs})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Responses) != len(reqs) {
		t.Fatalf("%d responses for %d requests", len(res.Responses), len(reqs))
	}
	j := 0
	for _, tr := range traps {
		reg := res.Responses[j]
		j++
		if tr.Want == "refuse" {
			if reg.OK {
				t.Errorf("%s: registered, should be refused", tr.Name)
			}
			continue
		}
		got := res.Responses[j]
		j++
		if !reg.OK {
			t.Errorf("%s: exercise refused: %s %s", tr.Name, reg.Reason, reg.Trace)
			continue
		}
		if got.Verdict != tr.Want || (tr.Note != "" && got.Note != tr.Note) {
			t.Errorf("%s: %s %s (%s), want %s %s", tr.Name, got.Verdict, got.Note, got.Reason, tr.Want, tr.Note)
		}
	}
}

func TestDraw(t *testing.T) {
	c := checker(t)
	template := json.RawMessage(`{"kind":"solve","vars":{"x":"R"},"params":{"a":{"min":1,"max":5},"b":{"min":-5,"max":5,"exclude":[0]}},
		"data":{"equation":"{a}x + {b} = 0"},"answer":"x = -{b}/{a}"}`)
	res, err := c.Draw(context.Background(), template, 3)
	if err != nil || !res.OK {
		t.Fatalf("draw: %v %+v", err, res)
	}
	if res.Statement == "" || len(res.Exercise) == 0 {
		t.Fatalf("draw gave %+v", res)
	}
	// The drawn exercise is an exercise like the others.
	var ex map[string]any
	if err := json.Unmarshal(res.Exercise, &ex); err != nil {
		t.Fatal(err)
	}
	check, err := c.Check(context.Background(), res.Exercise, ex["answer"].(string))
	if err != nil || check.Verdict != Right {
		t.Fatalf("check of the drawn answer: %v %+v", err, check)
	}
	wrong := json.RawMessage(`{"kind":"solve","vars":{"x":"R"},"params":{"a":{"min":2,"max":5}},"data":{"equation":"{a}x = 1"},"answer":"x = {a}"}`)
	if res, err := c.Draw(context.Background(), wrong, 1); err != nil || res.OK {
		t.Fatalf("a wrong template was drawn: %v %+v", err, res)
	}
}

func TestTimeoutAndGarbage(t *testing.T) {
	c := checker(t)
	res, err := c.Run(context.Background(), Request{Op: "nothing"})
	if err != nil || res.OK || res.Verdict != Unknown {
		t.Fatalf("unknown operation: %v %+v", err, res)
	}
	res, err = c.Check(context.Background(), json.RawMessage(`{"kind":"nope","answer":"1"}`), "1")
	if err != nil || res.Verdict != Unknown {
		t.Fatalf("unknown kind: %v %+v", err, res)
	}
}

func TestInstallTwice(t *testing.T) {
	dir := t.TempDir()
	for range 2 {
		if err := Install(dir); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(dir + "/main.py"); err != nil {
		t.Fatal(err)
	}
}

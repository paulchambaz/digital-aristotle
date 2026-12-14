package account

import (
	"net/http"
	"net/mail"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"digital-aristotle/claude"
	"digital-aristotle/voice"
	"digital-aristotle/web"
)

// Preferences are the settings of one student. Every value is one of a short list, so that
// nothing typed ever reaches a path or a command.
type Preferences struct {
	Theme       string // auto, light or dark
	ExamMinutes int    // minutes a lesson adds to an exam of the usual length
	ExamAlert   bool   // be told five minutes before the end of an exam

	// Flashcards.
	Rhythm     string // calm, standard or intense: how often cards come back
	WorkingSet int    // cards being learned at the same time, 0 for the rhythm's own
	MaxDays    int    // longest wait between two reviews
	Criterion  int    // spaced successes that make a card learned
	Tolerance  int    // percentage of a good answer found by the correction
	Difficulty string // easy, medium or hard: how hard the cards are taken to be
	ShowDue    bool   // tell when a card comes back

	// Tutor.
	Length  string // short, normal or long answers
	Address string // tu or vous

	// Claude.
	ClaudeModel string // one of claude.Models, "" for the default of Claude Code

	// Voice.
	VoiceLang string // language of the dictation when the browser has none, "" for the first
	VoiceSend bool   // send the message when Space is released
	VoiceHold int    // milliseconds of Space that start the dictation

	// Look.
	Motion    string // auto or reduced
	TextSize  string // normal, large or xlarge
	Mascot    bool   // show the 3D mascot
	EnterSend string // enter or ctrl: the keys that send a message
}

// setting is one preference: its key, what it may be, and how it reads and writes the struct.
type setting struct {
	key     string
	choices []string
	get     func(Preferences) string
	set     func(*Preferences, string)
}

func yesno(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func number(get func(Preferences) int, set func(*Preferences, int), choices ...int) (func(Preferences) string, func(*Preferences, string), []string) {
	var names []string
	for _, n := range choices {
		names = append(names, strconv.Itoa(n))
	}
	return func(p Preferences) string { return strconv.Itoa(get(p)) },
		func(p *Preferences, v string) { n, _ := strconv.Atoi(v); set(p, n) }, names
}

func numeric(key string, get func(Preferences) int, set func(*Preferences, int), choices ...int) setting {
	g, s, names := number(get, set, choices...)
	return setting{key, names, g, s}
}

func flag(key string, get func(Preferences) bool, set func(*Preferences, bool)) setting {
	return setting{key, []string{"yes", "no"}, func(p Preferences) string { return yesno(get(p)) }, func(p *Preferences, v string) { set(p, v == "yes") }}
}

func word(key string, get func(Preferences) string, set func(*Preferences, string), choices ...string) setting {
	return setting{key, choices, get, set}
}

// Choices of each setting that a page lists.
var (
	Themes      = []string{"auto", "light", "dark"}
	ExamMinutes = []int{6, 8, 10, 12, 15}
	Rhythms     = []string{"calm", "standard", "intense"}
	WorkingSets = []int{0, 2, 3, 4, 6, 8}
	MaxDays     = []int{30, 60, 90, 180}
	Criteria    = []int{2, 3, 4}
	Tolerances  = []int{60, 70, 80}
	Difficulty  = []string{"easy", "medium", "hard"}
	Lengths     = []string{"short", "normal", "long"}
	Addresses   = []string{"tu", "vous"}
	VoiceHolds  = []int{300, 500, 800}
	Motions     = []string{"auto", "reduced"}
	TextSizes   = []string{"normal", "large", "xlarge"}
	EnterSends  = []string{"enter", "ctrl"}
)

var settings = []setting{
	word("theme", func(p Preferences) string { return p.Theme }, func(p *Preferences, v string) { p.Theme = v }, Themes...),
	numeric("exam_minutes", func(p Preferences) int { return p.ExamMinutes }, func(p *Preferences, n int) { p.ExamMinutes = n }, ExamMinutes...),
	flag("exam_alert", func(p Preferences) bool { return p.ExamAlert }, func(p *Preferences, b bool) { p.ExamAlert = b }),
	word("rhythm", func(p Preferences) string { return p.Rhythm }, func(p *Preferences, v string) { p.Rhythm = v }, Rhythms...),
	numeric("working_set", func(p Preferences) int { return p.WorkingSet }, func(p *Preferences, n int) { p.WorkingSet = n }, WorkingSets...),
	numeric("max_days", func(p Preferences) int { return p.MaxDays }, func(p *Preferences, n int) { p.MaxDays = n }, MaxDays...),
	numeric("criterion", func(p Preferences) int { return p.Criterion }, func(p *Preferences, n int) { p.Criterion = n }, Criteria...),
	numeric("tolerance", func(p Preferences) int { return p.Tolerance }, func(p *Preferences, n int) { p.Tolerance = n }, Tolerances...),
	word("difficulty", func(p Preferences) string { return p.Difficulty }, func(p *Preferences, v string) { p.Difficulty = v }, Difficulty...),
	flag("show_due", func(p Preferences) bool { return p.ShowDue }, func(p *Preferences, b bool) { p.ShowDue = b }),
	word("length", func(p Preferences) string { return p.Length }, func(p *Preferences, v string) { p.Length = v }, Lengths...),
	word("address", func(p Preferences) string { return p.Address }, func(p *Preferences, v string) { p.Address = v }, Addresses...),
	word("model", func(p Preferences) string { return p.ClaudeModel }, func(p *Preferences, v string) { p.ClaudeModel = v }, claude.ModelIDs()...),
	word("voice_lang", func(p Preferences) string { return p.VoiceLang }, func(p *Preferences, v string) { p.VoiceLang = v }, append([]string{""}, voiceLanguages()...)...),
	flag("voice_send", func(p Preferences) bool { return p.VoiceSend }, func(p *Preferences, b bool) { p.VoiceSend = b }),
	numeric("voice_hold", func(p Preferences) int { return p.VoiceHold }, func(p *Preferences, n int) { p.VoiceHold = n }, VoiceHolds...),
	word("motion", func(p Preferences) string { return p.Motion }, func(p *Preferences, v string) { p.Motion = v }, Motions...),
	word("text_size", func(p Preferences) string { return p.TextSize }, func(p *Preferences, v string) { p.TextSize = v }, TextSizes...),
	flag("mascot", func(p Preferences) bool { return p.Mascot }, func(p *Preferences, b bool) { p.Mascot = b }),
	word("enter_send", func(p Preferences) string { return p.EnterSend }, func(p *Preferences, v string) { p.EnterSend = v }, EnterSends...),
}

func voiceLanguages() []string {
	var out []string
	for _, l := range voice.Languages {
		out = append(out, l.Code)
	}
	return out
}

// Sections of the page of the account, with the settings each one holds.
var Sections = map[string][]string{
	"apparence": {"theme", "text_size", "motion", "mascot"},
	"examens":   {"exam_minutes", "exam_alert"},
	"cartes":    {"rhythm", "working_set", "max_days", "criterion", "tolerance", "difficulty", "show_due"},
	"tuteur":    {"length", "address", "enter_send"},
	"voix":      {"voice_lang", "voice_send", "voice_hold"},
}

// Apply sets the settings of one section from a form: a box not ticked is a "no".
func (p *Preferences) Apply(section string, form url.Values) error {
	keys, ok := Sections[section]
	if !ok {
		return refuse("section inconnue")
	}
	for _, key := range keys {
		for _, st := range settings {
			if st.key != key {
				continue
			}
			value := form.Get(key)
			if slices.Equal(st.choices, []string{"yes", "no"}) {
				value = yesno(form.Has(key))
			} else if !form.Has(key) {
				continue // not in the form: it keeps its value
			}
			if !slices.Contains(st.choices, value) {
				return refuse("réglage inconnu : %s", key)
			}
			st.set(p, value)
		}
	}
	return nil
}

// Default is what a student who changed nothing gets.
func Default() Preferences {
	return Preferences{Theme: "auto", ExamMinutes: 10, ExamAlert: true,
		Rhythm: "standard", MaxDays: 90, Criterion: 3, Tolerance: 70, Difficulty: "medium", ShowDue: true,
		Length: "normal", Address: "tu", VoiceSend: true, VoiceHold: 500,
		Motion: "auto", TextSize: "normal", Mascot: true, EnterSend: "enter"}
}

// Preferences returns the settings of a user; what was never set, or is not a choice any more,
// has its default.
func (s *Store) Preferences(name string) (Preferences, error) {
	p := Default()
	rows, err := s.db.Query(`SELECT key, value FROM preference WHERE user = ?`, name)
	if err != nil {
		return p, err
	}
	defer rows.Close()
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return p, err
		}
		for _, st := range settings {
			if st.key == key && slices.Contains(st.choices, value) {
				st.set(&p, value)
			}
		}
	}
	return p, rows.Err()
}

// SetPreferences saves the settings of a user, refusing a value that is not one of the choices.
func (s *Store) SetPreferences(name string, p Preferences) error {
	for _, st := range settings {
		if !slices.Contains(st.choices, st.get(p)) {
			return refuse("réglage inconnu : %s", st.key)
		}
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, st := range settings {
		if _, err := tx.Exec(`INSERT INTO preference VALUES (?, ?, ?) ON CONFLICT(user, key) DO UPDATE SET value = excluded.value`, name, st.key, st.get(p)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Onboarded reports whether the student went through the welcome tour, which ends with their Claude
// account connected.
func (s *Store) Onboarded(name string) bool {
	var value string
	return s.db.QueryRow(`SELECT value FROM preference WHERE user = ? AND key = 'onboarded'`, name).Scan(&value) == nil && value == "yes"
}

// SetOnboarded remembers that the tour was done.
func (s *Store) SetOnboarded(name string) error {
	_, err := s.db.Exec(`INSERT INTO preference VALUES (?, 'onboarded', 'yes') ON CONFLICT(user, key) DO UPDATE SET value = excluded.value`, name)
	return err
}

// EndOthers ends every session of the user but the one of token.
func (s *Store) EndOthers(name, token string) (int, error) {
	res, err := s.db.Exec(`DELETE FROM session WHERE user = ? AND token <> ?`, name, digest(token))
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

// lookCookie keeps the look chosen, so that every page is drawn with it from the first byte.
const lookCookie = "look"

// Looked gives the pages the look found in the cookie of the request.
func Looked(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(lookCookie); err == nil {
			r = r.WithContext(web.WithLook(r.Context(), parseLook(c.Value)))
		}
		next.ServeHTTP(w, r)
	})
}

// parseLook reads a cookie, keeping only values that are choices.
func parseLook(value string) web.Look {
	l := web.DefaultLook()
	q, err := url.ParseQuery(value)
	if err != nil {
		return l
	}
	pick := func(key string, choices []string, into *string) {
		if v := q.Get(key); slices.Contains(choices, v) {
			*into = v
		}
	}
	pick("theme", Themes, &l.Theme)
	pick("size", TextSizes, &l.Size)
	pick("motion", Motions, &l.Motion)
	pick("enter", EnterSends, &l.Enter)
	pick("lang", append([]string{""}, voiceLanguages()...), &l.VoiceLang)
	l.VoiceSend = q.Get("send") != "no"
	if n, err := strconv.Atoi(q.Get("hold")); err == nil && slices.Contains(VoiceHolds, n) {
		l.VoiceHold = n
	}
	l.Mascot = q.Get("mascot") != "no"
	return l
}

func setLook(w http.ResponseWriter, p Preferences) {
	v := url.Values{"theme": {p.Theme}, "size": {p.TextSize}, "motion": {p.Motion}, "enter": {p.EnterSend}, "mascot": {yesno(p.Mascot)},
		"lang": {p.VoiceLang}, "send": {yesno(p.VoiceSend)}, "hold": {strconv.Itoa(p.VoiceHold)}}
	http.SetCookie(w, &http.Cookie{Name: lookCookie, Value: v.Encode(), Path: "/", MaxAge: 365 * 24 * 3600, SameSite: http.SameSiteLaxMode})
}

// Email is the address an administrator gave, for those who want their data deleted.
func (s *Store) Email(name string) string {
	var value string
	_ = s.db.QueryRow(`SELECT value FROM preference WHERE user = ? AND key = 'email'`, name).Scan(&value)
	return value
}

// SetEmail keeps the address of an administrator, or forgets it when empty.
func (s *Store) SetEmail(name, address string) error {
	address = strings.TrimSpace(address)
	if address == "" {
		_, err := s.db.Exec(`DELETE FROM preference WHERE user = ? AND key = 'email'`, name)
		return err
	}
	if parsed, err := mail.ParseAddress(address); err != nil || parsed.Address != address || len(address) > 254 {
		return refuse("cette adresse mail n'est pas valide")
	}
	_, err := s.db.Exec(`INSERT INTO preference VALUES (?, 'email', ?) ON CONFLICT(user, key) DO UPDATE SET value = excluded.value`, name, address)
	return err
}

// Contacts are the addresses of the administrators who gave one.
func (s *Store) Contacts() ([]string, error) {
	rows, err := s.db.Query(`SELECT preference.value FROM preference JOIN user ON user.name = preference.user
		WHERE preference.key = 'email' AND user.admin = 1 ORDER BY user.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var a string
		if err := rows.Scan(&a); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

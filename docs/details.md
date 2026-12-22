# Digital Aristotle

A private tutor that knows what you have mastered and what you have not.

The method: a graph of prerequisites, short readings, Socratic testing, spaced
repetition, a gate that blocks new material while reviews are due, and timed
paper exams.

Several accounts, several courses. See [IDEAS.md](IDEAS.md).

## Accounts

Signing up takes an invitation code. The first one is made in a terminal:

    ./target/digital-aristotle invite -admin      # or: go run . invite -admin

An admin makes the other codes on `/admin` (each one comes with the link to send, `/signup?code=…`;
`invite -url https://site` prints the link instead of the code), and ticks which account may open
which course; an admin opens all of them. When the first admin signs up, what was kept in `data/` before
there were accounts is copied to `data/backup-before-accounts`, then moved to theirs, as the
course `latin`.

Nobody has a mail address: a password is reset with a link an admin makes for that person on
`/admin` (or `digital-aristotle reset -user name -url https://site`), good for 24 hours and
once. An admin can also delete an account, with its progress, its Claude login and everything it
did; the last admin cannot be deleted.

A new account first goes through a short tour with Aristotle (`/bienvenue`), which ends with the
student connecting their own Claude account. Nothing else opens before, and the tour can be seen
again from the account page.

## Courses

A course is a folder of `<-courses>`: `course.json`, `consignes.md` (what the instructions of
Claude say for this course), `graph.json`, `cours/`, `decks/`, `typ/`, and `icon.glb`, its emblem in 3D on the list of the
courses (a book is shown without it; `web/model/courses` has the Blender scripts that make them,
the page draws them in the style of the mascot). Its students share it.
What one of them does stays in `data/users/<name>/<course>`, written `<data>` below, and its
pages are under `/c/<course>/`. Only an admin has Claude write decks and sheets.

`/admin/courses` makes a new one: a name, a title, whether every account may open it, then a
conversation with Claude (`agents/builder`) that writes it straight into `<courses>/<name>`
(`data/building/<name>` keeps its to-do list and sources, `icone/` with the scripts Claude makes
the icon with, run by the Blender of the image, and `matiere`, a link to the course).
There is no publication: the students see the course as soon as it has a `graph.json`, and after
each answer of Claude that changed its files the site reads it again. The check
(`digital-aristotle course check <dir>`) can be run from the page at any time; it says what is
wrong and what is missing, and keeps nothing from being studied. A course written apart before
this, in `data/building/<name>/matiere`, is moved into the courses at start, its access unchanged.

The builder's conversation shows everything Claude does, as its terminal would (`chat.Agent.Trace`):
what it writes, each tool call with its parameters (an edit as a diff, a file written folded) and
what the tool answered, its thinking folded, and each sub-agent in a frame with its own steps, where
it stands and its report. A turn ends with its duration, cost, tokens and number of exchanges. The
steps come from the `stream-json` events of Claude Code (`claude.Request.Trace`), are kept with the
answer, and go to every page open on the conversation: a page opened during a turn shows it as it
stands. Claude Code answers more than once when sub-agents work in the background (once they are
launched, then as each ends) and ends only with the last; every answer is kept. A question sent
during a turn shows as waiting and goes next. **Stop** kills the process and what it started (its
process group); what was done stays shown, marked « Interrompu », and the next question resumes the
same session. A builder turn may last twelve hours; a student's, ten minutes. The tutor's
conversations are unchanged: answers only.

## Cards

`/cards` reviews the decks of `<course>/decks` with the [flash](https://github.com/paulchambaz/flash)
library: typed answers, spaced repetition, state in `<data>/decks`. It is independent of any
other flash installation. A deck is synced from its file each time a question is shown;
**changing the answer of a card resets its progress**, removing a card deletes it.

A deck of cards is listed with what it asks and how its cards are spread; the reverse of a pack is
shown, with the reason, until the pack is validated.

Grading needs the d3 decision model on Ollama (`d3:4b`, endpoint `/v1/systemone`): `-ollama-url` (or `OLLAMA_URL`), `-ollama-model`, and `OLLAMA_USER`/`OLLAMA_PASSWORD`
if it is behind basic auth. The dev shell reads them from `.env`, which is not committed.

## Navigation

A course has six pages: Accueil, Cartes, Cours, Tuteur, Progrès, Examens.

- **Cours** (`/lessons`) lists the lessons in the order of the book, with a filter (to review, to do,
  mastered), and leads to the next one or to a sheet to read again.
- **Progrès** (`/progress`) is the follow-up, in three views chosen by `?vue=`: the map of the lessons
  (`carte`, the default, which `/map` redirects to), the figures (`stats`: regularity, chapters,
  forecast of the reviews, goals) and the gaps (`lacunes`: lessons to review, failed at the exams,
  noted by the tutor, or still low after two sessions).

## Progress

The map of `/progress` draws the graph of `<course>/graph.json`. A node is mastered only with every
subskill at 4/5 and its deck validated. A node without a deck offers to have Claude write
one: the draft stays in `<data>/drafts` until you approve it, then goes to `<course>/decks`.
In Docker the courses live in the `/data/courses` volume, which starts empty.

## Tutor

Each node has its own conversation, `/progress/<node>/tutor`; `/tutor` leads to the node to
work on. The sheet of the node opens beside the conversation (`Fiche` switch, loaded from
`/progress/<node>/sheet?fragment=1`), the "§ N" the tutor writes show the paragraph of the book, the
sentences the method understands (plus dur, dis-moi, enregistre…) are buttons, and a toast says which
level moved after each turn. A long session is summarised by itself: after an answer, once ten
exchanges have been added since the last summary, the server has Claude run `/compact` while the
student reads. Nothing shows. Claude gets the method (`agents/aristotle`), the passage of the book, and with each
message the gate, the saved state and the cards. It records levels, gaps and the summary
with `<data>/bin/study`, written at startup (`digital-aristotle study` prints the usage),
and Go refuses what breaks the rules. A locked node has no tutor, a new one neither while the
gate is closed. These refusals are not a sandbox: Claude has every tool.

## Voice

The student can dictate to the tutor. The page records the microphone, cuts it at the pauses and
sends each piece to `POST /voice`, which has a Whisper server on this machine (whisper.cpp, MIT,
nothing leaves the computer) write it down; the text goes in the field of the conversation and
Claude only ever sees text. Two ways: the microphone button (click to start, click to stop, then read
and send), or the space bar held for half a second in the field (letting go writes down the rest and
sends the message). The language spoken is chosen with the list beside the microphone (French, English, Latin, Spanish, German, Italian; kept in the
browser), in the same button and given to Whisper as it is; Whisper gets no hint, as a list of words made it complete short
sounds with them. More languages: `voice.Languages`.

    just                        # starts whisper-server on 127.0.0.1:8178 and gives its address to the site

The Whisper server and its model (`small`, 466 MB, fetched by the flake with its hash) are part of the
flake: nothing to download by hand. The dev shell gives the model as `$WHISPER_MODEL_FILE`, and the
Docker image runs `whisper-server` beside the site and sets `WHISPER_URL`. Whisper is built with Vulkan: it
uses the graphics card by itself (AMD, Intel, Nvidia; about 15 times faster than the processor for
the part that listens) and falls back to the processor when there is none. In Docker, the card has to
be passed through (`--device /dev/dri`). For a bigger model, change
`whisperModel` in `flake.nix`.

Without `-whisper-url` (or `$WHISPER_URL`) there is no voice and no button. The first use asks the
browser for the microphone, and it is let go after a minute without use.

## Mathematics

The tutor never says by itself that a calculation is right or wrong. An exercise whose answer can
be computed is data, written by the tutor or drawn from the bank of the course: its kind
(`value`, `solve`, `derivative`, `antiderivative`, `limit`, `roots`, `argument`, `approx`,
`matrix`, `linsys`), its variables with their domains (ℝ, ℂ, intervals…), its formulas, the
answer it claims, the form asked if any. A fixed program in Python (`verify/py`, sympy and mpmath)
finds the solution again from the statement alone, refuses the exercise when the claimed answer
does not agree, tries a few wrong answers to be sure it would refuse them, and renders the
statement from the same data, so that what the student reads is what was checked.
`study exercice add`, `tirer`, `check` and `list` are the commands of the tutor; on a node that
has a bank, no level reaches 4 before one of its exercises is answered right in the form asked.

The answers of the student are read as they are typed (`2x`, `x^2`, `√(x+1)`, `e^(iπ/4)`, `ln`,
`|x|`, `]0;+∞[`, `{1 ; -1}`, `x = 3 ou x = -1`, `π/4 + kπ`, a decimal comma), by a parser of our
own, never `eval`. Equality is only concluded by exact means (reductions to 0, minimal polynomials,
exact arithmetic on sets of solutions, families modulo their period); numbers at two precisions
may only refute. What cannot be decided, or can be read two ways (`1/2x`, `e^2x`, `sin 2x`,
`{1,5}`), is « indéterminé », never « faux ». `verify/testdata/traps.json` lists the known traps,
in both directions.

A bank is `exercices/<node>.json` in the course: `{"exercices": [ … ]}`, each exercise with
`params` (`{a}` in the texts, drawn from a range or a list). `course check` draws each one three
times and verifies every draw. An exam marks its computable questions with
`#metadata((question: n, exercice: (…))) <verif>`: a wrong correction refuses the subject, the
grader gets the verified answers, and what it read is judged again by computation (a disagreement
is written in the remarks, the marks stay its own).

Formulas are written `$…$` and `$$…$$` and rendered to MathML by the server (goldmark-mathml),
in the chat, the notes and the cards. Sheets keep the MathML of typst, which drops `overline` and
`cancel`: write the conjugate `macron(z)`.

Python comes with the flake (`MATH_PYTHON`), as does elan. `digital-aristotle lean install`
fetches Lean and Mathlib for the builder, which may prove statements with
`digital-aristotle lean check`. Lean is not used by the tutor: a proof with Mathlib takes too long
for a conversation.

## Claude Code

Each message runs `claude --print --output-format stream-json`, resumes the session and
streams only the answer over a WebSocket. **Every student uses their own Claude subscription**,
connected from the tour or from their account page (it runs `claude auth login`). The server pays
for nobody: `ANTHROPIC_API_KEY` and `ANTHROPIC_AUTH_TOKEN` are removed from the environment of
Claude, and each account has its own login and sessions in `data/users/<name>/.account`
(`CLAUDE_CONFIG_DIR` and `HOME` point there). The model is a setting of the student. An image pasted (Ctrl+V) or dropped in the field of any
conversation, the tutor's or the builder's, goes with the message: the page shrinks it if it is too
big, the server keeps it beside the conversation (`<chats>/<agent>/<id>.images`, removed with
« Nouvelle conversation ») and gives it to Claude as an image, with `--input-format stream-json`. A click on a question already
sent puts it back in the field, with its images: sent again, it replaces that question and
everything after it, on the page and in the session of Claude (`--resume-session-at`, the last
message of the answer before). What Claude did meanwhile (levels saved, files written) stays done.

The tutor needs a shell (the `study` command saves what was learned), so Claude runs with
`--dangerously-skip-permissions`. **For a student it runs in bubblewrap** (`-sandbox`, on unless
told otherwise): the system is read-only and the only folders it sees are the student's own
`data/users/<name>`, the courses (read only) and the binary. It cannot read `accounts.db`, the
login or the progress of anyone else. Without `bwrap`, a student's Claude does not start at all.
Administrators, whose builder writes courses, run without it. Settings, plugins, hooks and CLAUDE.md
files are disabled.

What the student sees when Claude cannot answer (not connected, expired login, usage limit of their
subscription, network) is said in plain French; the detail is in the log. Their cards keep working.

The server listens on localhost and refuses unknown `Host` headers (`-hosts`). Behind a proxy that
terminates TLS, send `X-Forwarded-Proto: https` so that the cookie is marked secure.

## Dropping a Claude somewhere

An agent is a folder: `agents/<name>/AGENTS.md`, plus an optional `SKILL.md` that is
active from the first message. Package `chat` runs it:

    tutor, err := chat.LoadAgent(files, "helper")
    tutor.Dir = workdir                       // where claude works
    chats, err := chat.New(claude.Client{Bin: "claude"}, data, "/chat", tutor)
    chats.Mount(mux)

Then, in any templ page using `web.Layout`:

    @chats.Widget("helper", "lesson-3")    // one saved conversation per id

Both files go into the system prompt of Claude Code, which records it when a
conversation starts: after editing them, start a new conversation. Scripts shipped with
a skill are not supported yet. Agents are embedded at build time.

## Docker

    just run-docker      # http://127.0.0.1:8080
    just invite-docker   # the code of the first admin, who connects Claude in the tour

The `/data` volume keeps the accounts, the courses, the Claude logins and the sessions. The sandbox
of the students needs unprivileged user namespaces: if `bwrap` fails in the container, run it with
`--security-opt seccomp=unconfined` (and `apparmor=unconfined` where it applies). A volume
made before the accounts keeps its course in `/data/course`: move it to `/data/courses/latin`.

## Running the instance

The manual, `man/digital-aristotle.1.scd`, says it all: `just man` (needs `scdoc`, in the dev shell).

Put the site behind a proxy that does the HTTPS (Caddy, nginx, a certificate of your own) and
passes `X-Forwarded-Proto`; the proxy must be on the same machine or on a private address, as
`X-Forwarded-*` is believed from there only. Give the names of the site to `-hosts`
(`-hosts localhost,127.0.0.1,example.org`), the others get a refusal. In HTTPS the session cookie is
`Secure` and the browser is told, with `Strict-Transport-Security`, to come back in HTTPS only.

- **Health.** `GET /health` answers `ok` when the accounts can be read and `data/` written, `503`
  otherwise, whatever the `Host`. `/admin/status` tells an administrator more: Claude, the card
  grader, the voice, bubblewrap, free disk space and the last backup.
- **Logs.** One line per page on stderr; `LOG_LEVEL` is `debug`, `info` (default), `warn` or
  `error`. The rotation belongs to whatever starts the site (Docker `--log-opt max-size=10m`,
  journald).
- **Passwords.** Five wrong passwords block a name for a minute, twenty wrong attempts of any kind
  (sign in, invitation, reset) block an address for a quarter of an hour. The count survives a restart.
- **Backup.** `digital-aristotle backup -data data` writes `data/backups/<date>.tar.gz`, while the
  site runs (the databases are copied by SQLite, not as files). The Claude logins of the students
  are left out: they connect again in the tour. Copy the archives away from the machine.
- **Restore.** `digital-aristotle restore -data data archive.tar.gz`, into an empty or missing
  directory, with the site stopped.
- **Update.** Stop the site with SIGTERM (what `docker stop` and systemd send), start the new
  version. `data/VERSION` is the format of the data: if it is older, the program saves
  `data/backups/avant-vN.tar.gz` then migrates; if it is newer, the program refuses to start.
  Exams in progress go on, the clocks run again at start; a sheet being written is lost and asked again.
- **Privacy.** `/vie-privee` says what is kept, and that the talks with the tutor go through the
  Claude account of each student.

## Development

The dev shell uses the `claude` installed on your machine, already logged in.

Go, templ, htmx, Tailwind CSS and shadcn-templ components.

    nix develop        # or direnv allow
    just dev           # hot reload on http://127.0.0.1:7331
    just test

Generated files (`*_templ.go`, `web/assets/app.css`) are not committed.

## License

GPL-3.0. Components in `web/components` are MIT, see their LICENSE.

## Gate and home page

The home page says what to do now. The gate is closed while a card already seen is due
(rare words aside) or the current vocabulary pack has words never seen. While closed, no
new node deck can be started; the tutor stays open on studied nodes and is told the
gate state with every message. A started deck can always be reviewed. A vocabulary pack opens
once the previous one is validated both ways, its `-fr` sense once it is validated latin to
french. `digital-aristotle study gate` and `study vocab` print the gate and the known words.

## Sheets

Each node page links to its sheet, `<course>/cours/<node>.typ`, or while there is none to
its passage of the book, both compiled by `typst` (`-typst`) to HTML and PDF. A missing sheet
can be drafted by Claude (`agents/admin/SHEET.md`) and counts only once approved. In HTML,
typst drops what is inside `align`, `pad`, `rect` and `grid`: the template keeps their content
when compiled with `--input html=1`, and the tests fail if anything else is dropped.

## Exams

`/exams` proposes the next one: 10 to 15 minutes every few nodes, 30 to 45 about every 15,
and 45 minute final sittings once everything is mastered. Claude writes the subject and its
correction (`agents/admin/EXAM.md`), Go checks points and nodes, and the correction is not
served before grading. Nobody proofreads it first: report what looks wrong.

Print the PDF on A4 when you like; the clock starts on « Commencer » (`-notify <command>`
warns at 5 minutes and at the end). The copy comes in one page at a time, from a network
scanner (`-scanimage`, not in Docker) or as JPEG/PNG photos with the four targets visible; the
first page stops the clock. Claude grades the answer boxes only (`agents/admin/GRADE.md`).
A node scored under 60 % is reopened. The graph is complete when every node is mastered and
covered by a final sitting at `exam_threshold` percent. Files are in `<data>/exams`.

## Follow-up

`/map` draws the graph as a skill tree, from the centre or in columns, each node with its
status and level. A node page shows its curve and one per subskill. `/profile` gathers the
tutor's summary, the nodes to review and the written work: scores, time, weakest nodes.

## Account settings and customizing a course

The account page holds the settings of each student (look, cards, tutor, dictation, exams), stored by user in `accounts.db` as short lists of choices, and the connection of the server to Claude Code (administrators).

A student allowed by an administrator can ask Claude to change **their own copy** of a course (`data/users/<user>/<course>/course/`): the interface texts (`ui.json`, replaced in the pages by `web.Interface` from the list in `web/ui-catalog.json`, written with `just strings`), the tutor's personal notes (`tuteur.md`), sheets, cards. Claude runs confined to a working copy (file tools only, nothing outside the folder), the result is checked (`builder.Check`, no lesson removed from the graph), and only then replaces the copy. The last three modifications can be undone, and a reset gives the course of everybody back; progress is never touched.

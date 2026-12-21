digital-aristotle(1) "" "Digital Aristotle"

# NAME

digital-aristotle - private tutor served as a web site, one Claude account per student

# SYNOPSIS

*digital-aristotle* [_options_]++
*digital-aristotle* *invite* [-admin] [-courses _list_] [-url _address_] [-data _dir_]++
*digital-aristotle* *reset* -user _name_ [-url _address_] [-data _dir_]++
*digital-aristotle* *backup* [-data _dir_] [-to _file_]++
*digital-aristotle* *restore* [-data _dir_] _archive_++
*digital-aristotle* *course check* [-typst _exe_] [-python _exe_] _dir_++
*digital-aristotle* *lean install* [-data _dir_]++
*digital-aristotle* *lean check* [-dir _project_] _file.lean_++
*digital-aristotle* *strings*++
*digital-aristotle* *study* [-data _dir_] [-course _dir_] _command_

# DESCRIPTION

Digital Aristotle teaches a course (Latin, Italian, anything the builder can write) to students
who each sign in with an invitation. Reading, cards, a tutor, and exams make up the method.

Without a command, the program serves the web site. It keeps everything it learns in one data
directory and reads the courses from another.

Every student uses their own Claude subscription, connected in a welcome tour the first time
they come in. Nobody pays for another's use. Claude Code runs once per request, with the login
and the sessions of that student only. For a student it runs inside bubblewrap, seeing its own
folder, read-only copies of the courses and nothing else: the other students and the accounts
database are out of reach. Administrators are not confined.

The cards are graded by an Ollama endpoint, with no Claude involved. They keep working when a
student's Claude is not connected.

The mathematics are checked by computation, never by Claude: a Python program with sympy finds
again the solution of every exercise the tutor asks, from its statement alone, and judges the
answers of the student (right, wrong, or undetermined when it cannot conclude). It also checks
the banks of exercises of a course and the corrections of the exams. Without Python the tutor
judges the calculations itself and says so.

# THE SITE

The default address is _127.0.0.1:8080_. Put a proxy that does the HTTPS in front of it, on the
same machine or on a private address, passing *X-Forwarded-Proto* and *X-Forwarded-For*. These
headers are believed only from a loopback or private address, so that a visitor cannot forge them.

The session cookie is *HttpOnly*, *SameSite=Lax*, and *Secure* in HTTPS. In HTTPS the site also
sends *Strict-Transport-Security*. Every page carries a *Content-Security-Policy* that allows
scripts from the site only, and *X-Frame-Options: DENY*.

The names the site answers to are given with *-hosts*. Any other *Host* gets a refusal, which
stops a web page from reaching the site through its own domain. Put the domain of the site in the
list. */health* is the one address answered whatever the *Host*.

# OPTIONS

*-addr* _address_
	Listen address. Default _127.0.0.1:8080_.

*-data* _dir_
	Directory of the accounts and of what they did. Default _data_.

*-courses* _dir_
	Directory of the courses. Default _courses_. The builder writes into it: what Claude changes there is what the students see. The conversation of the builder shows every step of Claude, its sub-agents included, and has a Stop button.

*-hosts* _names_
	Accepted *Host* names, comma separated. Default _localhost,127.0.0.1,::1_.

*-claude* _exe_
	Claude Code executable. Default _claude_.

*-model* _id_
	Claude model of the students who chose none. Empty uses the default of Claude Code. Each
	student can choose their own in their account page.

*-sandbox*=_bool_
	Run the Claude of the students in bubblewrap. On by default. Without bubblewrap the Claude
	of a student refuses to run, rather than run unconfined. Never turn it off on a server.

*-ollama-url* _url_
	Ollama endpoint grading the cards. Default _$OLLAMA_URL_.

*-ollama-model* _name_
	Model grading the cards. Default _d3:4b_.

*-whisper-url* _url_
	Address of whisper-server, which writes down what the student says. Default _$WHISPER_URL_.
	Empty turns the voice off.

*-typst* _exe_
	typst executable, compiling the sheets. Default _typst_.

*-scanimage* _exe_
	scanimage executable, scanning exam copies. Default _scanimage_.

*-notify* _command_
	Command run with the warnings of the exam clock as argument.

*-python* _exe_
	Python with sympy and mpmath, checking the mathematics. Default _$MATH_PYTHON_, else
	_python3_. It is looked up at start, outside the sandbox: inside, the Claude of a student
	sees _/nix_ but not the profiles, so give a path in the Nix store on NixOS.

# COMMANDS

*invite* [-admin] [-courses _a,b_] [-url _address_]
	Print an invitation code, good for 14 days and one account. With *-url*, print the link to
	send instead (_address_/signup?code=...). *-admin* makes an administrator. The first
	administrator is made this way. Administrators make the other codes on the page _/admin_.

*reset* -user _name_ [-url _address_]
	Print a code, or a link with *-url*, to choose a new password. It is good for 24 hours and
	one use, and ends the sessions of the account. There is no mail: give it to the person.
	It can be cancelled on _/admin_.

*backup* [-to _file_]
	Write an archive (_.tar.gz_) of the data, while the site runs. The databases are copied by
	SQLite, not as files, so the archive is whole. The default file is _backups/DATE.tar.gz_ in
	the data directory. The Claude logins of the students are left out: they connect again in the
	tour. An administrator can also download an archive from _/admin/status_.

*restore* _archive_
	Put an archive back into the data directory, which must be empty or missing. Stop the site
	first. Nothing is left half written if the archive is bad.

*course check* [-python _exe_] _dir_
	Check a course as the builder page does: the graph, the sources, the cards,
	that every sheet compiles, and the banks of exercises: each one is drawn with several sets of
	parameters and every draw verified. What passed is kept in _exercices/.verifie_ and not
	verified again. Exit status 1 lists the problems.

*lean install*
	Fetch Lean and Mathlib into _lean/_ of the data directory, at the version the program knows:
	the toolchain by elan (which must be on the *PATH*), a project depending on Mathlib, and its
	compiled files, several gigabytes. The builder may then prove what a course states. Optional.

*lean check* [-dir _project_] _file.lean_
	Compile a file against Mathlib. Exit status 1 when Lean reports an error or a *sorry*.

*strings*
	Write _web/ui-catalog.json_, the list of the texts of the interface, from the current
	directory. For development: a student can have the texts replaced for their own copy of a
	course, and the list tells Claude which exist.

*study*
	What the tutor runs to read and write the progress of a student, and to ask verified
	exercises (*study exercice*). Not for people.

# ENVIRONMENT

*LOG_LEVEL*
	_debug_, _info_ (default), _warn_ or _error_.

*OLLAMA_URL*
	Default of *-ollama-url*.

*OLLAMA_USER*, *OLLAMA_PASSWORD*
	Credentials of the Ollama endpoint, kept out of the command line. They are not passed to Claude.

*WHISPER_URL*
	Default of *-whisper-url*.

*MATH_PYTHON*
	Default of *-python*. The dev shell and the Docker image set it.

# FILES

The data directory holds:

_accounts.db_
	Accounts, sessions, invitations, reset codes, settings, and the count of wrong passwords.

_users/NAME/COURSE/_
	What a student did in a course: progress, cards, chats, exams, and their own copy of the
	course if they customized it.

_users/NAME/.account/_
	The Claude login and sessions of the student. Anyone who reads it can use their
	subscription: keep it out of the reach of others, and encrypt your backups.

_building/_, _building-chats/_
	The to-do lists and sources of the courses built on the site, and the talks with Claude that wrote them.

_verify/_
	The program checking the mathematics, written at each start.

_lean/_
	Lean and Mathlib, after *lean install*.

_VERSION_
	Number of the format of the data.

_backups/_
	Archives of *backup*, and _avant-vN.tar.gz_, made before a migration.

# OPERATION

## Health

*GET /health* answers _ok_ when the accounts can be read and the data directory written, and
_503_ otherwise. No sign in is needed. The page _/admin/status_ tells an administrator more: the
Claude of the administrator and how many accounts are connected, the card grader, the voice,
bubblewrap, free disk space, the last backup and the contact address.

## Logs

One line per page, with method, path, status and duration, on standard error. Failures are at
level _error_ or _warn_. The program writes no log file and rotates nothing: leave that to the
one that starts it (_docker run --log-opt max-size=10m_, journald).

## Wrong passwords

Five wrong passwords block a name for one minute, even for the right password. Twenty wrong
attempts of any kind (sign in, invitation, reset) block an address for fifteen minutes. The
count is in the database and survives a restart.

## Backups

If a tool such as borg already copies the data volume, run *backup* just before it. A database
copied as a plain file while the site writes can be inconsistent; the archive never is. The
archives hold everything but the Claude logins.

## Updates

Stop the site with *SIGTERM*, which is what _docker stop_ and systemd send: the pages being
answered are finished (10 seconds at most) and the databases are closed. Start the new version.

If _VERSION_ is older than the format the program reads, it saves _backups/avant-vN.tar.gz_
(only the last is kept), migrates step by step, and writes the new number after each step. If a
step fails the site does not start. If _VERSION_ is newer than the program, the site refuses to
start: use the newer program or restore an archive.

Exams in progress go on: their clocks run again at start. A sheet or a customization being
written by Claude at that moment is lost, and the student asks again.

## Docker

The image runs as an unprivileged user. Bubblewrap needs user namespaces: if it fails, start the
container with *--security-opt seccomp=unconfined* (and *apparmor=unconfined* where it applies).
Keep _/data_ in a volume. The courses are in _/data/courses_.

## When Claude fails

Errors of Claude are told to the student in one sentence, without the detail, which goes to the
log. They are: not connected, connection expired, limit of the subscription reached, service
unreachable, and too slow. A student whose Claude is not connected sees a banner and keeps their
cards. Nothing falls back to the Claude of the administrator.

## Privacy

_/vie-privee_ says what is kept and that the talks with the tutor go through the Claude account
of each student, so through Anthropic. Administrators give a contact address on their account
page. It is written in pieces on that page, to keep it from being harvested, and a student who
wants their data deleted writes to it. An administrator deletes an account on _/admin_, with
everything it holds. The last administrator cannot be deleted.

# EXIT STATUS

0 on success, 1 on any error, written to standard error.

# SEE ALSO

*claude*(1), *bwrap*(1), *typst*(1), *sqlite3*(1)

README.md in the source tree describes the method and the building of courses.

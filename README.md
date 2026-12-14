# Digital Aristotle

A private tutor that knows what you have mastered and what you have not. A graph of
prerequisites, short readings, Socratic testing with Claude, spaced repetition, and timed
paper exams. Several accounts, several courses. The interface is in French.

**Every student uses their own Claude subscription.** The server pays for nobody, and each
student's Claude runs in a sandbox that sees only their own folder.

## Run it

With Docker (the image is built by the Nix flake):

    just run-docker       # http://127.0.0.1:8080
    just invite-docker    # code of the first admin

Or from source, in the dev shell (`nix develop`):

    just build
    ./target/digital-aristotle invite -admin
    ./target/digital-aristotle

Open the site, sign up with the code, and follow the tour: it ends with connecting your Claude
account. An admin then makes the other invitation codes on `/admin`.

## Courses

A course is a folder in `courses/`. `/admin/courses` builds a new one with Claude, from
your sources. A Latin course comes with the repository.

## Needs

`claude` (Claude Code), `bwrap`, `typst`. Optional: Ollama for grading the cards, and
whisper.cpp for dictation.

## More

Putting it on a server (HTTPS, backup, update): `just man`, or [docs/details.md](docs/details.md).

## License

GPL-3.0. Components in `web/components` are MIT.

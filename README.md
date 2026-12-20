# Digital Aristotle

A tutor for self-study, built on Claude Code. It keeps a graph of what you have to learn, tests
you in conversation, schedules flashcards, and sets timed paper exams. The interface is in
French. Courses are data and are not in this repository: build one on `/admin/courses`, or drop a folder in `courses/`.

Each student uses their own Claude subscription, and their Claude runs in bubblewrap, seeing
only their own folder.

## Running it

    just run-docker       # http://127.0.0.1:8080
    just invite-docker    # code for the first admin

Without Docker, in `nix develop`:

    just build
    ./target/digital-aristotle invite -admin
    ./target/digital-aristotle

Sign up with the code. The tour at the end connects your Claude account. More invitation codes
are made on `/admin`.

New courses are built on `/admin/courses`, in conversation with Claude. They live in `courses/`.

It needs `claude`, `bwrap` and `typst`. Ollama (card grading), whisper.cpp (dictation), Python
with sympy (checking the mathematics of the tutor) and Lean with Mathlib (proofs for the builder,
`digital-aristotle lean install`) are optional; the flake gives Python and elan.

For a server, see `just man` and [docs/details.md](docs/details.md).

GPL-3.0. The components in `web/components` are MIT.

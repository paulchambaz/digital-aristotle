# Digital Aristotle

A private tutor that knows what you have mastered and what you have not.

The method: a graph of prerequisites, short readings, Socratic testing, spaced
repetition, a gate that blocks new material while reviews are due, and timed
paper exams.

Status: skeleton only, nothing of the method is implemented yet.

## Development

Go, templ, htmx, Tailwind CSS and shadcn-templ components.

    nix develop        # or direnv allow
    just run           # http://127.0.0.1:8080
    just test

Generated files (`*_templ.go`, `web/assets/app.css`) are committed.

## License

GPL-3.0. Components in `web/components` are MIT, see their LICENSE.

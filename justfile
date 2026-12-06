# Run the server
run *ARGS: web
  go run . {{ ARGS }}

# Regenerate templates and stylesheet (commit the result)
web:
  templ generate
  cd web && tailwindcss -i input.css -o assets/app.css --minify

test:
  go test ./...

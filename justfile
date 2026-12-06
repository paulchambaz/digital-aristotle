# Dev server with hot reload: open http://127.0.0.1:7331
dev:
  hivemind

# Generate templates and stylesheet, then build the binary
build: generate
  go build -o target/digital-aristotle .

generate:
  templ generate
  tailwindcss -i web/input.css -o web/assets/app.css --minify

test: generate
  go test ./...

build-docker:
  nix build .#docker
  docker load < result

# Run the image, only reachable from this machine
run-docker: build-docker
  docker run --rm --name digital-aristotle -p 127.0.0.1:8080:8080 -v digital-aristotle:/data digital-aristotle:latest

# Print an invitation for an administrator, for the running container
invite-docker:
  docker exec digital-aristotle digital-aristotle invite -data /data -admin

# Print an invitation for an administrator, locally
invite: build
  target/digital-aristotle invite -admin

# Sign the running container in with a Claude subscription (once per volume)
login-docker:
  docker exec -it digital-aristotle claude auth login --claudeai

clean:
  rm -rf target

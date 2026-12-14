# Dev server with hot reload: open http://127.0.0.1:7331
dev:
  hivemind

# Where the Whisper models are kept, and the one in use (small, medium, large-v3-turbo…)
whisper_dir := env("WHISPER_DIR", env("HOME") + "/.local/share/whisper")
whisper_model := env("WHISPER_MODEL", "small")

# Download the model that writes down the voice (once, 466 MB for small)
whisper-model size=whisper_model:
  mkdir -p {{whisper_dir}}
  whisper-cpp-download-ggml-model {{size}} {{whisper_dir}}

# Run the server that writes down the voice, on this machine only
whisper:
  #!/usr/bin/env sh
  file="{{whisper_dir}}/ggml-{{whisper_model}}.bin"
  if [ ! -f "$file" ]; then
    echo "whisper: no model, the voice is off. Run: just whisper-model" >&2
    exec sleep infinity
  fi
  exec whisper-server -m "$file" --host 127.0.0.1 --port 8178 -l fr -t 8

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

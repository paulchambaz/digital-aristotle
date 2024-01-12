default:
  @just --list

fmt:
 treefmt 

watch:
  cargo leptos watch --hot-reload -vvv

build:
  cargo leptos build --release -vvv

build-docs:
  nix build .#leptos-fullstack-docs

test:
  cargo leptos test --release

watch-test:
  cargo watch -- cargo leptos test

docker-build:
  docker build -t paulchambaz/digital-aristotle:latest .

docker-publish:
  docker push paulchambaz/digital-aristotle:latest

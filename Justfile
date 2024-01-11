default:
  @just --list

fmt:
 treefmt 

watch:
  cargo leptos watch

build:
  nix build

build-docs:
  nix build .#leptos-fullstack-docs

test:
  cargo leptos test

watch-test:
  cargo watch -- cargo leptos test

docker-build:
  docker build -t paulchambaz/digital-aristotle:latest .

docker-publish:
  docker push paulchambaz/digital-aristotle:latest

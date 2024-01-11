default:
  @just --list

fmt:
 treefmt 

watch:
  cargo leptos watch

watch-release:
  cargo letpos watch --release

build:
  nix build

build-docker:
  docker build -t digital-aristotle:latest .

build-docs:
  nix build .#leptos-fullstack-docs

test:
  cargo leptos test

watch-test:
  cargo watch -- cargo leptos test



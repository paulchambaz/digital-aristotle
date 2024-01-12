default:
  @just --list

# format the project
fmt:
 cargo fmt

# watch the project
watch:
  cargo leptos watch --hot-reload -vvv

# build the project
build:
  cargo leptos build --release -vvv

# build the docs of the project
build-docs:
  # cargo leptos

# run the test for the project
test:
  cargo leptos test --release

# watch the test for the project
watch-test:
  cargo watch -- cargo leptos test

# build the docker for the project
build-docker:
  docker build --no-cache -t paulchambaz/digital-aristotle:latest .

# publish the docker for the project
publish-docker:
  docker push paulchambaz/digital-aristotle:latest

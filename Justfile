default:
  @just --list

# format the project
fmt:
 leptosfmt .

# watch server side rendering (production)
ssr:
  cargo leptos watch --hot-reload -vvv

# watch client side rendering (prototyping)
csr:
  trunk serve --open --features csr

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

# update the yml for new keys in en.yml
update-locale:
  for file in locales/*.yml; do cat "$file" | yq > "${file%%.*}.json" | yq; done 
  for file in locales/*.json; do cat locales/en.json "$file" | jq -s add | yq -y | sed 's/\([^"]\)$/\1"/' | sed 's/\(^[^ ]\+: \)\([^"]\)/\1"\2/' > "${file%%.*}.yml"; done
  for file in locales/*.json; do rm "$file"; done

# Local equivalents of the CI jobs. Requires Go, uv and (for docs) zensical.
.PHONY: check go python vectors docs build stack

check: go python vectors docs

go:
	@for m in . simulator telegraf; do \
	  echo "== go $$m"; \
	  (cd $$m && test -z "$$(gofmt -l .)" && go vet ./... && go test -race ./...) || exit 1; \
	done

python:
	uv run --directory python pytest -q
	uv run --directory python sop-fiber-sensing verify ../datasets/synthetic-example

vectors:
	uv run --no-project --with numpy python testvectors/generate.py
	git diff --exit-code testvectors/

docs:
	zensical build --clean --strict

build:
	mkdir -p bin
	cd simulator && go build -o ../bin/sfs-simulator ./cmd/sfs-simulator
	cd telegraf && go build -o ../bin/sfs-telegraf-tracker ./cmd/sfs-telegraf-tracker

stack:
	cd deploy && test -f .env || cp .env.example .env
	cd deploy && HOST_UID=$$(id -u) HOST_GID=$$(id -g) docker compose up -d --build

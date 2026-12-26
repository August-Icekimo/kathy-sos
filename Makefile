.PHONY: bootstrap build dev lint test test-audio test-e2e check

bootstrap:
	go mod download
	cd web && npm ci
	python3 -m venv .venv
	.venv/bin/python -m pip install -r tests/acoustic/requirements.txt
	cd web && npx playwright install chromium

build:
	cd web && npm run build
	go build -o bin/render ./cmd/render
	bash tests/acoustic/generate.sh web/dist
	go build -o bin/kathy ./cmd/kathy

dev: build
	./bin/kathy

lint: build
	test -z "$$(gofmt -l cmd internal web/assets.go)"
	go vet ./...
	cd web && npm run check

test: build
	go test ./...
	cd web && npm test

test-audio: build
	.venv/bin/python tests/acoustic/test_audio.py

test-e2e: build
	cd web && npm run e2e

check: lint test test-audio test-e2e

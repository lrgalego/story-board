.PHONY: vendor generate build run dev clean test install-e2e test-e2e

HTMX_VERSION = 2.0.4

vendor:
	curl -sL https://unpkg.com/htmx.org@$(HTMX_VERSION)/dist/htmx.min.js -o static/htmx.min.js

generate:
	templ generate

build: generate
	go build -o bin/story-board .

# Fast suite: unit + golden + prop-matrix. Never touches a browser.
test: generate
	go test ./...

# One-time (and CI) browser+driver download for the e2e tier.
install-e2e:
	PLAYWRIGHT_DOWNLOAD_HOST=https://cdn.playwright.dev/dbazure/download/playwright \
		go run github.com/playwright-community/playwright-go/cmd/playwright install --with-deps chromium

# Browser tier (playwright-go, e2e build tag). Self-bootstraps the driver
# on first run; -count=1 disables caching for real browser assertions.
test-e2e: generate
	go test -tags e2e -count=1 -timeout 12m ./e2e

run: build
	./bin/story-board

# templ regenerates on .templ changes, restarts the server, and serves a
# live-reload proxy on http://localhost:7331. CSS has no build step - just
# edit static/css/* and reload.
dev:
	templ generate --watch --proxy="http://localhost:8080" --open-browser=false --cmd="go run ."

clean:
	rm -rf bin
	find . -name '*_templ.go' -delete
	find . -name '*_templ.txt' -delete

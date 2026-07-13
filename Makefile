.PHONY: vendor generate build run dev clean

HTMX_VERSION = 2.0.4

vendor:
	curl -sL https://unpkg.com/htmx.org@$(HTMX_VERSION)/dist/htmx.min.js -o static/htmx.min.js

generate:
	templ generate

build: generate
	go build -o bin/story-board .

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

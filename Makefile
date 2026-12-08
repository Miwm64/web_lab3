.PHONY: all generate css build test lint fmt tidy clean docker up down

all: build

generate:
	@go generate ./web/views/...

css:
	@npm ci
	@npm run css:build

build: generate css
	@go build -o build/web_lab3 ./cmd
	@echo "Built web_lab3 successfully"

test: generate
	@go test -count=1 -race ./...

lint: generate
	@golangci-lint run

fmt:
	@unformatted="$$(gofmt -l .)" && test -z "$$unformatted"

tidy: generate
	@go mod tidy
	@changes="$$(git status --porcelain --untracked-files=all -- go.mod go.sum)" && test -z "$$changes"

clean:
	@rm -rf build/
	@rm -rf node_modules/
	@rm -f web/static/css/main.css
	@find web/views -name '*_templ.go' -type f -delete

docker:
	@docker compose build

up:
	@docker compose up --build

down:
	@docker compose down

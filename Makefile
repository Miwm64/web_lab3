.PHONY: all build test lint fmt tidy clean

all: build

build:
	@go build -o build/web_lab3 ./cmd
	@echo "Built web_lab3 successfully"

test:
	@go test -count=1 ./...

lint:
	@golangci-lint run

fmt:
	@unformatted="$$(gofmt -l .)" && test -z "$$unformatted"

tidy:
	@go mod tidy
	@changes="$$(git status --porcelain --untracked-files=all -- go.mod go.sum)" && test -z "$$changes"

clean:
	@rm -rf build/

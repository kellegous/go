SHA = $(shell git rev-parse HEAD)
GO_MOD = $(shell go list -m)

ASSETS := \
	internal/ui/assets/edit/index.html \
	internal/ui/assets/index.html

.PHONY: all clean develop nuke publish test lint fmt validate

all: bin/go

bin/go: cmd/go/main.go $(ASSETS) $(shell find internal -name '*.go')
	go build -o $@ ./cmd/go

node_modules/.build: package.json
	npm install
	touch $@

internal/ui/assets/edit/index.html: node_modules/.build $(shell find ui -type f)
	npm run build

internal/ui/assets/index.html: node_modules/.build $(shell find ui -type f)
	npm run build

develop: bin/go
	bin/go --addr=:4025 --metrics=true --dev-mode=.:4026

clean:
	rm -rf bin internal/ui/assets

nuke: clean
	rm -rf node_modules

test: $(ASSETS)
	go test ./...

fmt:
	find cmd internal -type f -name '*.go' -exec go tool goimports -local $(GO_MOD) -w {} +

validate: test lint fmt

lint: $(ASSETS)
	go tool golangci-lint run ./cmd/... ./internal/...

bin/publish: cmd/publish/main.go
	go build -o $@ ./cmd/publish

publish: bin/publish
	bin/publish \
		--tag=latest \
		--tag=$(shell git rev-parse --short $(SHA)) \
		--platform=linux/arm64 \
		--platform=linux/amd64 \
		--image=kellegous/go

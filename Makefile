.PHONY: dev build run lint test verify

dev:
	cd web && npm run dev

build:
	./.agents/scripts/build_binary.sh

run: build
	./bin/kancil

lint:
	cd web && npm run lint
	@if command -v golangci-lint >/dev/null 2>&1; then golangci-lint run; fi

test:
	CGO_ENABLED=1 go test -tags ORT ./...

verify:
	./.agents/scripts/verify.sh

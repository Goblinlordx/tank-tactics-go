SRC = $(shell find . -name '*.go')

.PHONY: test run

generate-proto:
	$(shell which protoc) --go_out=. --go_opt=paths=source_relative proto/game.proto

test:
	./scripts/test.sh

build-wasm: generate-proto $(wildcard **/*.go)
	(cd cmd/game && GOOS=wasip1 GOARCH=wasm tinygo build -no-debug -o ../../.build/module/wasm/core.wasm .)

build: generate-proto $(wildcard **/*.go)
	(cd cmd/game && go build -o ../../.build/bin/game .)

run: .build/bin/game
	@./.build/bin/game
test:
	./scripts/test.sh

build-wasm:
	(cd cmd/game && GOOS=wasip1 GOARCH=wasm tinygo build -no-debug -o ../../.build/module/wasm/core.wasm .)
# 	GOOS=js GOARCH=wasm go build -o .build/wasm/main.wasm pkg/adapters/inbound/wasm/main.go
build:
	(cd cmd/game && go build -o ../../.build/bin/game .)

run: .build/bin/game
	@./.build/bin/game

.PHONY: test run
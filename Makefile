test:
	./scripts/test.sh

build-wasm:
	GOOS=js GOARCH=wasm go build -o .build/wasm/main.wasm pkg/adapters/inbound/wasm/main.go
build:
	(cd cmd/game && go build -o ../../.build/bin/game .)

run: .build/bin/game
	@./.build/bin/game

.PHONY: test run
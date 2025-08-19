#!/bin/bash

go list ./... | grep -v /adapters/inbound/wasm | xargs go test

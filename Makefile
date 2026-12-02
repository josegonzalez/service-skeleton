.PHONY: build
build:
	cd examples/hello-world && go mod tidy && go build

.PHONY: test
test:
	cd examples/hello-world && go test ./...

.PHONY: build
build:
	go build -o transpiler ./cmd/transpiler/

.PHONY: test
test:
	go test ./...

.PHONY: vet
vet:
	go vet ./...
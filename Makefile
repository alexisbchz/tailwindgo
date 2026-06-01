.PHONY: build test race fuzz vet fmt lint clean

build:
	go build -o bin/tailwind ./cmd/tailwind

test:
	go test ./...

race:
	go test -race ./...

fuzz:
	go test ./css      -run=xxx -fuzz=FuzzParse   -fuzztime=10s
	go test ./candidate -run=xxx -fuzz=FuzzParse   -fuzztime=10s
	go test ./scanner   -run=xxx -fuzz=FuzzExtract -fuzztime=10s

vet:
	go vet ./...

fmt:
	gofmt -w .

lint: vet
	gofmt -l .

clean:
	rm -rf bin

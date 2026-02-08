BINARY_NAME=newsboy
MODULE=$(shell go list -m)
MAIN_PATH=./cmd/newsboy

.PHONY: build run test clean fmt vet lint install

build: 
	go build -o $(BINARY_NAME) $(MAIN_PATH)

run:
	go run $(MAIN_PATH)

test:
	go test -v ./...

clean:
	rm -f $(BINARY_NAME)

fmt:
	go fmt ./...

vet:
	go vet ./...

lint: fmt vet

install:
	go install $(MAIN_PATh)
BINARY_NAME=go-file-organizer

build:
	go build -o bin/$(BINARY_NAME) main.go

run:
	go run main.go

test:
	go test ./...

clean:
	go clean
	rm -rf bin/

deps:
	go mod tidy

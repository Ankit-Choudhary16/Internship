
.PHONY: build run test clean

build:

	@mkdir -p bin

	go build -o bin/my_proj ./cmd/my_proj

run:

	go run ./cmd/my_proj

test:

	go test -v ./...

clean:

	rm -rf bin/


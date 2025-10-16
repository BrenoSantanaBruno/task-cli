APP := task-cli
BIN := bin/$(APP)

.PHONY: all build run fmt clean test

all: build

build:
	go build -o $(BIN) ./

run: build
	./$(BIN) $(ARGS)

fmt:
	go fmt ./...

clean:
	rm -rf bin build
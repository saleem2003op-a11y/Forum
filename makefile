run:
	@go run ./cmd/forum/main.go

build:
	@go build -o ./bin/forum ./cmd/forum/main.go

clean:
	@rm ./bin/forum && rm -d ./bin/
build:
  go build -o bin/app cmd/main.go

run:
  go run ./cmd 

test:
  go test ./...

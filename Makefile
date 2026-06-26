.PHONY: server test vet

server:
	go run main.go

test:
	go test -race -count=1 ./...

vet:
	go vet ./...
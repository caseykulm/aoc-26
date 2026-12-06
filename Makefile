.PHONY: build fmt vet run clean

build: fmt vet
	go build -o bin/ ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

run: build
	./bin/$(DAY)

clean:
	rm -rf bin/
.PHONY: build test clean snapshot release

build:
	go build -o jct jct.go

test:
	go test ./canvas -v
	cd test && ./integration_test.sh

lint:
	golangci-lint run ./...

clean:
	rm -rf dist/
	rm -f jct
	rm -f canvas-to-list
	rm -f list-to-nodes

snapshot:
	goreleaser build --snapshot --clean

release:
	goreleaser release --snapshot --clean

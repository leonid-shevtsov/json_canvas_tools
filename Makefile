.PHONY: build test clean snapshot release

build:
	GOEXPERIMENT=jsonv2 go build -o jct jct.go

test: lint
	GOEXPERIMENT=jsonv2 go test ./... -v
	cd test && ./integration_test.sh

lint:
	GOEXPERIMENT=jsonv2 golangci-lint run ./...

clean:
	rm -rf dist/
	rm -f jct
	rm -f canvas-to-list
	rm -f list-to-nodes

snapshot:
	goreleaser build --snapshot --clean

release:
	goreleaser release --snapshot --clean

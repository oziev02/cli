.PHONY: build test run-server run-client clean examples

build:
	go build -o bin/mygrep-server ./cmd/server
	go build -o bin/mygrep ./cmd/client

test:
	go test -v ./...

run-server:
	./bin/mygrep-server -address :8080

run-client:
	./bin/mygrep -pattern "test" -servers "localhost:8080,localhost:8081"

clean:
	rm -rf bin/

examples: build
	@echo "Creating example files..."
	@echo "line1\ntest line\nline3\ntest again\nfinal line" > example.txt
	@echo "Running examples..."
	@echo "=== Example 1: Local grep (no servers) ==="
	./bin/mygrep -pattern "test" example.txt
	@echo ""
	@echo "=== Example 2: Case insensitive ==="
	./bin/mygrep -pattern "TEST" -i example.txt
	@echo ""
	@echo "=== Example 3: Count only ==="
	./bin/mygrep -pattern "test" -c example.txt
	@echo ""
	@echo "=== Example 4: Line numbers ==="
	./bin/mygrep -pattern "test" -n example.txt


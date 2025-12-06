
# Pattern: day01, day02, ...
DAY ?= day01

# Go build output dir
BIN_DIR := bin

# Build all binaries
build:
	for d in cmd/*; do \
		name=$${d##*/}; \
		go build -o $(BIN_DIR)/$$name $$d; \
	done

# Run example input: input/dayXX_example.txt
example-%:
	@echo ">>> Running example input for $*"
	go run ./cmd/$*/main.go input/$*_example.txt

# Run real input: input/dayXX.txt
run-%:
	@echo ">>> Running real input for $*"
	go run ./cmd/$*/main.go input/$*.txt

# Run tests: internal/dayXX/
test-%:
	@echo ">>> Running tests for $*"
	@go test ./internal/$* 

# Run test first, then full input only if tests pass
solve-%: test-% 
	@echo ">>> Tests passed. Running solution for $*"
	@go run ./cmd/$*/main.go input/$*.txt

# Default: solve configured DAY
solve:
	make solve-$(DAY)

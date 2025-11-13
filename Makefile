.PHONY: build test lint clean docker-build docker-test

build:
	@echo "Building eol-checker..."
	go build -o bin/eol-checker main.go

test:
	@echo "Running tests..."
	go test -v ./...

lint:
	@echo "Running linter..."
	golangci-lint run

clean:
	@echo "Cleaning..."
	rm -rf bin/
	rm -f eol-report.md output.tmp

docker-build:
	@echo "Building Docker image..."
	docker build -t endoflife-github-action:latest .

docker-test:
	@echo "Testing Docker image..."
	docker run --rm -v $(PWD)/examples:/workspace \
		endoflife-github-action:latest \
		--config /workspace/eol-config.yaml \
		--output /workspace/report.md


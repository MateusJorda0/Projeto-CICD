.PHONY: lint test ci

lint:
	docker run --rm -v "$(CURDIR):/app" -w /app golangci/golangci-lint golangci-lint run controllers/ database/ models/ routes/

test:
	docker compose exec app go test main_test.go

start:
	docker compose up -d
	
ci: start lint test
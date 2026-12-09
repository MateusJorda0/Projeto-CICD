.PHONY: lint test ci

lint:
	docker run --rm -v "$(CURDIR):/app" -w /app golangci/golangci-lint golangci-lint run controllers/ database/ models/ routes/

test:
	docker compose exec app go test main_test.go

ci: lint test
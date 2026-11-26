.PHONY: build lint vet vulncheck format format-check test coverage

build:
	go build ./...

lint: vet

vet:
	go vet ./...

vulncheck:
	go run golang.org/x/vuln/cmd/govulncheck@latest -show verbose ./...

format:
	find . -name '*.go' -not -path './.git/*' -exec gofmt -w {} +

format-check:
	@set -eu; files=$$(find . -name '*.go' -not -path './.git/*' -exec gofmt -l {} +); \
	if [ -n "$$files" ]; then printf '%s\n' "$$files"; exit 1; fi

test:
	go test ./...

coverage:
	@set -eu; profile=$$(mktemp); trap 'rm -f "$$profile"' EXIT; \
	go test -coverprofile="$$profile" ./...; \
	awk 'NR > 1 { total += $$2; if ($$3 > 0) covered += $$2 } \
		END { if (total == 0) exit 1; \
		      printf "Statement coverage %.2f%% (minimum 99%%)\n", 100 * covered / total; \
		      exit (100 * covered < 99 * total) }' "$$profile"

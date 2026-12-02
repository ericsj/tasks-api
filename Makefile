.PHONY: test

test:
	@set -a; \
	. ./.env.test; \
	set +a; \
	go test -v ./...

teste2e:
	@set -a; \
	. ./.env.test; \
	set +a; \
	go test -v ./cmd/api
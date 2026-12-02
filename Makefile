.PHONY: test

test:
	@set -a; \
	. ./.env.test; \
	set +a; \
	go test ./...
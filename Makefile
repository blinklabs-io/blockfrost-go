ifeq ($(OS), Windows_NT)
	DEL := del
else
	DEL := rm -f
endif

.PHONY: all test coverage coverage-html vet fmt-check clean

all: test

test:
	go test -race -count=1 ./...

coverage:
	go test -race -count=1 -coverprofile=coverage.out ./...

coverage-html: coverage
	go tool cover -html=coverage.out

vet:
	go vet ./...

fmt-check:
	@files="$$(gofmt -l $$(git ls-files '*.go'))" && \
		{ test -z "$$files" || { printf '%s\n' "$$files"; exit 1; }; }

clean:
	$(DEL) coverage.out
	go clean

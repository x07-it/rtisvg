.PHONY: fmt test test-core vet

fmt:
	gofmt -w .

test:
	go test -race ./...

test-core:
	go test -race -tags rtisvg_noraster ./...

vet:
	go vet ./...

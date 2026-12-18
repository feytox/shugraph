.PHONY: gen openapi test integration-test lint

gen:
	go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.8.0 -config oapi-codegen.yaml ../graph-api/openapi.yaml
	$(MAKE) openapi

openapi:
	go run ./cmd openapi > openapi.yaml

test:
	go vet ./... && go test -race ./...

integration-test:
	go test -race -count=1 -tags=integration ./...

lint:
	golangci-lint run ./...

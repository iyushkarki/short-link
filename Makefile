API_DIR = apps/api
BINARY_NAME = api-server

swagger:
	cd apps/api && $(shell go env GOPATH)/bin/swag init -g cmd/server/main.go

.PHONY: dev-api
dev-api:
	cd $(API_DIR) && $(HOME)/go/bin/air

.PHONY: build-api
build-api:
	cd $(API_DIR) && go build -o ../../bin/$(BINARY_NAME) cmd/server/main.go

.PHONY: clean
clean:
	rm -rf bin/

.PHONY: docker-build-api
docker-build-api:
	docker build -t short-link-api -f $(API_DIR)/Dockerfile .

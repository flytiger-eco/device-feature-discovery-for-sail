BINARY ?= device-feature-discovery-for-sail
DOCKERFILE ?= deployments/docker/Dockerfile.v1
BIN_DIR ?= .tmp/bin
CTR_ROOT ?= .tmp/ctr-root
VERSION ?= v0.1.0
GIT_COMMIT_ID ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)

.PHONY: test
test:
	go test ./...

.PHONY: build
build:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=1 go build -ldflags="-s -w -X main.version=$(VERSION)" -o $(BIN_DIR)/$(BINARY) ./cmd/device-feature-discovery-for-sail

.PHONY: docker-build-linux-amd64
docker-build-linux-amd64:
	@mkdir -p $(BIN_DIR) $(CTR_ROOT)/amd64
	docker buildx build --build-arg VERSION=$(VERSION)-$(GIT_COMMIT_ID) \
		--target=builder --platform linux/amd64 \
		--output type=local,dest=$(CTR_ROOT)/amd64 -f $(DOCKERFILE) .
	cp $(CTR_ROOT)/amd64/usr/bin/$(BINARY) $(BIN_DIR)/$(BINARY)-linux-amd64
	rm -rf $(CTR_ROOT)/amd64

.PHONY: helm-test
helm-test:
	helm lint deployments/helm/device-feature-discovery-for-sail
	helm template device-feature-discovery-for-sail deployments/helm/device-feature-discovery-for-sail >/dev/null

.PHONY: clean
clean:
	rm -rf $(BIN_DIR) $(CTR_ROOT)

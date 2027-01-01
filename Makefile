.PHONY: build test check-core install uninstall start stop restart status logs logs-err \
       build-docker start-docker stop-docker restart-docker logs-docker \
       docker-push lint strict-lint swagger

APP_NAME := email
PORT ?= 9208
BASE_PATH ?= /apps/ext/email/
PLIST_NAME := com.localitas.app.email
PLIST_FILE := $(HOME)/Library/LaunchAgents/$(PLIST_NAME).plist
LOG_DIR := $(HOME)/.localitas/logs/email
BIN_PATH := $(shell pwd)/bin/email-server
WORK_DIR := $(shell pwd)
# The localitas CLI (go install github.com/localitas/localitas-go/cmd/localitas@latest)
# and the config of the node this app reaches (another node: CORE_CONFIG=<its
# config file>). The launchd service and start-docker's container run through
# localitas run, which gives them CORE_URL and LOCALITAS_API_TOKEN from the
# node's config, as core gives the apps it starts.
LOCALITAS ?= localitas
LOCALITAS_BIN = $(shell command -v $(LOCALITAS))
CORE_CONFIG ?= $(HOME)/.localitas/config.yaml
WITH_CORE = $(LOCALITAS) run --config $(CORE_CONFIG) --
# The image start-docker builds and runs, the container's name, and extra
# docker run flags (a test labels its container for no cluster).
IMAGE ?= $(APP_NAME):latest
CONTAINER ?= $(APP_NAME)
DOCKER_RUN_ARGS ?=
# The Docker daemon's architecture: the image's base is pulled for it, so the
# Linux binary is built for it too and runs natively, not under emulation.
LINUX_ARCH ?= $(strip $(shell docker version --format '{{.Server.Arch}}' 2>/dev/null || go env GOARCH))

# ── Build & Test ──────────────────────────────────────────────

build: lint
	@mkdir -p bin
	go build -o bin/email-server ./cmd/email-server

build-linux: lint
	GOOS=linux GOARCH=$(LINUX_ARCH) CGO_ENABLED=0 go build -ldflags "-s -w" -trimpath \
		-o email-server-linux-$(LINUX_ARCH) ./cmd/email-server

test: lint
	CGO_ENABLED=1 go test -tags fts5 -v ./...

lint:
	@echo "Running gofmt..."
	@gofmt -w .
	@echo "Running go vet..."
	@go vet ./...

strict-lint: lint
	@echo "Running staticcheck..."
	@go tool staticcheck ./...
	@echo "staticcheck passed"

swagger:
	@curl -s http://localhost:$(PORT)/swagger.json | python3 -m json.tool

# ── Native (launchd) ─────────────────────────────────────────

check-core:
	@$(WITH_CORE) true

install: build check-core
	@mkdir -p $(LOG_DIR)
	@sed 's|$${BIN_PATH}|$(BIN_PATH)|g; s|$${PORT}|$(PORT)|g; s|$${BASE_PATH}|$(BASE_PATH)|g; s|$${LOG_DIR}|$(LOG_DIR)|g; s|$${LOCALITAS_BIN}|$(LOCALITAS_BIN)|g; s|$${CORE_CONFIG}|$(CORE_CONFIG)|g; s|$${WORK_DIR}|$(WORK_DIR)|g' \
		plist.template > $(PLIST_FILE)
	@echo "Installed launchd service: $(PLIST_NAME)"

uninstall: stop
	@rm -f $(PLIST_FILE)
	@echo "Uninstalled launchd service: $(PLIST_NAME)"

start: install
	@launchctl load $(PLIST_FILE) 2>/dev/null || true
	@echo "Started $(PLIST_NAME) on port $(PORT)"

stop:
	@launchctl unload $(PLIST_FILE) 2>/dev/null || true
	@echo "Stopped $(PLIST_NAME)"

restart: stop start

status:
	@launchctl list | grep $(PLIST_NAME) || echo "$(PLIST_NAME) is not running"

logs:
	@tail -f $(LOG_DIR)/stdout.log

logs-err:
	@tail -f $(LOG_DIR)/stderr.log

# ── Docker ────────────────────────────────────────────────────

build-docker: build-linux
	docker build --platform linux/$(LINUX_ARCH) -t $(IMAGE) .

start-docker: build-docker stop-docker
	@$(LOCALITAS) run --for container --config $(CORE_CONFIG) -- \
		docker run -d -p 127.0.0.1:$(PORT):8000 --name $(CONTAINER) \
		--log-opt max-size=10m --log-opt max-file=7 \
		--label localitas.app=true \
		-e CORE_URL -e LOCALITAS_API_TOKEN $(DOCKER_RUN_ARGS) \
		--add-host host.docker.internal:host-gateway \
		$(IMAGE) serve --listen :8000 --base-path $(BASE_PATH)
	@echo "Waiting for email to be ready..."
	@for i in 1 2 3 4 5 6 7 8 9 10; do \
		curl -sf http://localhost:$(PORT)/health.json > /dev/null 2>&1 && break; \
		sleep 1; \
	done
	@echo "email running in Docker on port $(PORT)"

stop-docker:
	@docker rm -f $(CONTAINER) 2>/dev/null || true

restart-docker: stop-docker start-docker

logs-docker:
	@docker logs -f $(CONTAINER)


# ── Release ───────────────────────────────────────────────────

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
GHCR_IMAGE := ghcr.io/localitas/localitas-app-$(APP_NAME)

docker-push: test build-docker
	docker tag $(APP_NAME):latest $(GHCR_IMAGE):latest
	docker tag $(APP_NAME):latest $(GHCR_IMAGE):$(VERSION)
	docker push $(GHCR_IMAGE):latest
	docker push $(GHCR_IMAGE):$(VERSION)
	@echo "✅ Pushed $(GHCR_IMAGE):latest and $(GHCR_IMAGE):$(VERSION)"


build-release: lint
	@mkdir -p dist
	@echo "Building $(APP_NAME) $(VERSION) ($(COMMIT))..."
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -ldflags "-s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT)" -trimpath \
		-o dist/email-server-darwin-arm64 ./cmd/email-server
	GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT)" -trimpath \
		-o dist/email-server-darwin-amd64 ./cmd/email-server
	@echo "Built: dist/email-server-darwin-arm64, dist/email-server-darwin-amd64"

release: build-release
	@if [ -z "$(VERSION)" ] || [ "$(VERSION)" = "dev" ]; then echo "Set VERSION=vX.Y.Z"; exit 1; fi
	@echo "Creating release $(VERSION) on GitHub..."
	gh release create $(VERSION) \
		dist/email-server-darwin-arm64 \
		dist/email-server-darwin-amd64 \
		--title "$(VERSION)" --generate-notes
	@echo "✅ Released $(VERSION)"

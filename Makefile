.PHONY: all build-sshd build-tailcat build-cast bootstrap-ssh bootstrap-tailcat wireless-bootstrap install-tailscale install-flclash gaming-check probe openxr-probe root-check serve-webxr test audit clean

BIN_DIR := bin

all: build-sshd

build-sshd:
	@mkdir -p $(BIN_DIR)
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BIN_DIR)/spacepro-sshd-arm64 ./cmd/spacepro-sshd
	@file $(BIN_DIR)/spacepro-sshd-arm64

build-tailcat:
	@mkdir -p $(BIN_DIR)
	@tmp=$$(mktemp -d); trap 'rm -rf "$$tmp"' EXIT; \
		git clone --depth 1 https://github.com/tailscale/tailcat.git "$$tmp/tailcat" && \
		cd "$$tmp/tailcat" && \
		GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$(CURDIR)/$(BIN_DIR)/tailcat-linux-arm64" ./cmd/tailcat
	@file $(BIN_DIR)/tailcat-linux-arm64

build-cast:
	@mkdir -p $(BIN_DIR)
	swiftc -O tools/spatial-cast/spatial_cast.swift -o $(BIN_DIR)/spatial-cast

bootstrap-ssh:
	./scripts/bootstrap-ssh.sh

bootstrap-tailcat:
	./scripts/bootstrap-tailcat.sh

wireless-bootstrap:
	./scripts/bootstrap-wireless-kit.sh

install-tailscale:
	./scripts/install-tailscale-apk.sh

install-flclash:
	./scripts/install-flclash-apk.sh

gaming-check:
	./scripts/install-gaming-apks.sh --list

probe:
	./scripts/spacepro-probe.sh

openxr-probe:
	./scripts/spacepro-openxr-probe.sh

root-check:
	./scripts/spacepro-root-helper.sh check

serve-webxr:
	./scripts/serve-webxr-demo.sh --launch

test:
	go vet ./...
	@for s in scripts/*.sh; do bash -n "$$s"; done
	swiftc -typecheck tools/spatial-cast/spatial_cast.swift
	python3 -B -m py_compile examples/spatialml-litert/inspect_litert_pipeline.py

audit:
	@./scripts/zero-leak-audit.sh

clean:
	rm -rf $(BIN_DIR) dist

.PHONY: all build build-spacepro build-sshd build-all build-windows dist-windows build-tailcat build-cast bootstrap-ssh bootstrap-tailcat wireless-bootstrap install-tailscale install-flclash gaming-check probe openxr-probe root-check serve-webxr lint-spatial test audit git-hygiene clean mcp-counts mcp-counts-json mcp-counts-check mcp-counts-update install install-dry-run release-checksums release-counts examples-snapshot

BIN_DIR := bin
VERSION ?= 0.3.0
LDFLAGS := -s -w -X main.version=$(VERSION)

all: build

build: build-spacepro build-sshd

build-spacepro:
	@mkdir -p $(BIN_DIR)
	go build -trimpath -ldflags="$(LDFLAGS)" -o $(BIN_DIR)/spacepro ./cmd/spacepro
	@file $(BIN_DIR)/spacepro

build-sshd:
	@mkdir -p $(BIN_DIR)
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BIN_DIR)/spacepro-sshd-arm64 ./cmd/spacepro-sshd
	@file $(BIN_DIR)/spacepro-sshd-arm64

build-all: build-sshd
	@mkdir -p $(BIN_DIR)
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o $(BIN_DIR)/spacepro-darwin-arm64 ./cmd/spacepro
	GOOS=linux  GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o $(BIN_DIR)/spacepro-linux-arm64 ./cmd/spacepro
	GOOS=linux  GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o $(BIN_DIR)/spacepro-linux-amd64 ./cmd/spacepro
	@file $(BIN_DIR)/spacepro-darwin-arm64 $(BIN_DIR)/spacepro-linux-arm64 $(BIN_DIR)/spacepro-linux-amd64 $(BIN_DIR)/spacepro-sshd-arm64

# T17: Windows x64 cross-build. The whole module (including the platform-split
# build lock in internal/build and the macOS-only mac group guard) compiles for
# windows/amd64; mac leaf commands fail at runtime with MACOS_ONLY on Windows.
build-windows:
	@mkdir -p $(BIN_DIR)
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o $(BIN_DIR)/spacepro-windows-amd64.exe ./cmd/spacepro
	@file $(BIN_DIR)/spacepro-windows-amd64.exe

# T17: release asset for Windows: a zip containing the exe at archive root and
# a SHA-256 sidecar in the same `<hash>  <filename>` format as SHA256SUMS.
# Uploading the asset to a GitHub Release is a user-authorized action (U2);
# T62 folds this target into the four-platform SHA256SUMS release matrix.
dist-windows: build-windows
	@mkdir -p dist
	@rm -f dist/spacepro-windows-amd64.zip dist/spacepro-windows-amd64.zip.sha256
	zip -j -q dist/spacepro-windows-amd64.zip $(BIN_DIR)/spacepro-windows-amd64.exe
	@cd dist && (shasum -a 256 spacepro-windows-amd64.zip 2>/dev/null || sha256sum spacepro-windows-amd64.zip) > spacepro-windows-amd64.zip.sha256
	@cat dist/spacepro-windows-amd64.zip.sha256
	@unzip -l dist/spacepro-windows-amd64.zip

# T62: rebuild the full release matrix and write the unified SHA256SUMS manifest
# in bin/ (the local release staging directory; bin/ is gitignored). The five
# assets use exactly the names install.sh resolves: spacepro-<os>-<arch> for
# darwin-arm64/linux-amd64/linux-arm64, the static spacepro-sshd-arm64 daemon,
# and the T17 spacepro-windows-amd64.zip. The manifest line format is
# "<sha256>  <filename>" (two spaces), identical to the Release SHA256SUMS that
# install.sh downloads and verifies with `shasum -c`/`sha256sum -c`. This target
# only builds and checksums; creating/uploading a GitHub Release is U2.
RELEASE_ASSETS := spacepro-darwin-arm64 spacepro-linux-amd64 spacepro-linux-arm64 spacepro-sshd-arm64 spacepro-windows-amd64.zip

release-checksums: build-all build-windows dist-windows
	@mkdir -p $(BIN_DIR)
	@cp -f dist/spacepro-windows-amd64.zip $(BIN_DIR)/spacepro-windows-amd64.zip
	@rm -f $(BIN_DIR)/SHA256SUMS.txt
	@for f in $(RELEASE_ASSETS); do \
		test -s "$(BIN_DIR)/$$f" || { echo "release-checksums FAIL: missing or empty $(BIN_DIR)/$$f" >&2; exit 1; }; \
	done
	@for f in $(RELEASE_ASSETS); do \
		(cd $(BIN_DIR) && (shasum -a 256 "$$f" 2>/dev/null || sha256sum "$$f")); \
	done > $(BIN_DIR)/SHA256SUMS.txt
	@echo "--- $(BIN_DIR)/SHA256SUMS.txt ---"
	@cat $(BIN_DIR)/SHA256SUMS.txt
	@echo "--- verify manifest ---"
	@(cd $(BIN_DIR) && (shasum -a 256 -c SHA256SUMS.txt 2>/dev/null || sha256sum -c SHA256SUMS.txt))
	@echo "release-checksums OK: $(words $(RELEASE_ASSETS)) assets verified against $(BIN_DIR)/SHA256SUMS.txt"

# T62: same-source MCP count truth for release notes. The release workflow runs
# this (or `spacepro mcp counts --json`) and embeds the table so release-note
# numbers never drift from the T05 registry ledger.
release-counts: build-spacepro
	@$(BIN_DIR)/spacepro mcp counts

# T64: build a clean, reproducible snapshot of examples/ as the seed for the
# future standalone examples repository. `git archive` exports only tracked
# files, so Gradle/Node/Python build outputs, caches and packaged APKs are
# excluded by construction; the target then asserts all 14 example roots are
# present and no build-output path/extension slipped in, and writes a SHA-256
# sidecar. The artifact lands in dist/ (gitignored). Creating the new remote
# repo and pushing a split history is a user-authorized external action (U2);
# the split/CI handoff is documented in
# docs/iterate/contracts/A-T64-examples-repo-split.md.
EXAMPLES_SNAPSHOT := dist/spacepro-examples-snapshot-$(VERSION).tar.gz
EXAMPLE_ROOTS := controller-tracker-harness display-cadence echo-garden openxr-native orbit-courier perspective-postcards spatial-compose-kotlin spatial-measure spatialml-litert stereo-viewer tracing-table unity-spatial webspatial-react webxr-webspatial

examples-snapshot:
	@mkdir -p dist
	@git archive --format=tar.gz --prefix=spacepro-examples/ -o $(EXAMPLES_SNAPSHOT) HEAD examples
	@set -euo pipefail; \
	list=$$(tar tzf $(EXAMPLES_SNAPSHOT)); \
	for ex in $(EXAMPLE_ROOTS); do \
		printf '%s\n' "$$list" | grep -q "spacepro-examples/examples/$$ex/" || { echo "examples-snapshot FAIL: missing example root $$ex" >&2; exit 1; }; \
	done; \
	if printf '%s\n' "$$list" | grep -E '(^|/)(build|node_modules|__pycache__)/|\.(apk|aab|class|pyc)$$'; then \
		echo "examples-snapshot FAIL: snapshot contains build outputs" >&2; exit 1; \
	fi; \
	files=$$(printf '%s\n' "$$list" | grep -c 'spacepro-examples/examples/'); \
	(cd dist && (shasum -a 256 "spacepro-examples-snapshot-$(VERSION).tar.gz" 2>/dev/null || sha256sum "spacepro-examples-snapshot-$(VERSION).tar.gz") > "spacepro-examples-snapshot-$(VERSION).tar.gz.sha256"); \
	hash=$$(awk '{print $$1}' "dist/spacepro-examples-snapshot-$(VERSION).tar.gz.sha256"); \
	echo "examples-snapshot OK: $(EXAMPLES_SNAPSHOT) entries=$$files sha256=$$hash"

build-tailcat:
	@mkdir -p $(BIN_DIR)
	@tmp=$$(mktemp -d); trap 'rm -r "$$tmp" 2>/dev/null || true' EXIT; \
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

lint-spatial:
	node tools/spatial-lint/cli.mjs --strict examples/

# T05: single-source MCP tool count truth table. The counts are derived from
# the Cobra/schema registry by `spacepro mcp counts`; the golden ledger
# cmd/spacepro/testdata/mcp_counts.json is enforced by the cmd/spacepro tests.
mcp-counts: build-spacepro
	@$(BIN_DIR)/spacepro mcp counts

mcp-counts-json: build-spacepro
	@$(BIN_DIR)/spacepro mcp counts --json

mcp-counts-check:
	go test -count=1 ./cmd/spacepro/ -run 'TestFullSpaceproCommandTreeWiring|TestMCPCountGoldenGate|TestMCPCountCLIMatchesRegistry|TestMCPCountsCommandPrintsTruthTable'

mcp-counts-update:
	go test -count=1 ./cmd/spacepro/ -run TestFullSpaceproCommandTreeWiring -args -update-mcp-counts

test:
	go vet ./...
	go test -v -race ./...
	npm --prefix tools/spatial-lint test
	$(MAKE) lint-spatial
	@set -e; for s in scripts/*.sh; do bash -n "$$s"; done; bash -n install.sh
	@if [ "$$(uname -s)" = "Darwin" ] && command -v swiftc >/dev/null 2>&1; then swiftc -typecheck tools/spatial-cast/spatial_cast.swift; fi
	python3 -B -m py_compile examples/spatialml-litert/inspect_litert_pipeline.py

audit:
	@./scripts/zero-leak-audit.sh

# T61: gitignore hygiene gate. Checks that canonical build-artifact pathnames
# are ignored (paths need not exist; git check-ignore matches rules), that
# tracked source files are never ignored, and that `git add -A --dry-run` would
# not stage root binaries/archives. Wired into CI after the cross-build steps so
# the real bin/ and dist/ artifacts produced earlier in the job are covered.
git-hygiene:
	@set -euo pipefail; \
	for p in spacepro spacepro-sshd spacepro-sshd-arm64 spacepro-darwin-arm64 spacepro-linux-amd64 spacepro-linux-arm64 spacepro-windows-amd64.exe spacepro.test bin/spacepro bin/spacepro-sshd-arm64 dist/spacepro-windows-amd64.zip dist/SHA256SUMS.txt coverage.out; do \
		if ! git check-ignore -q "$$p"; then \
			echo "git-hygiene FAIL: artifact path is not ignored: $$p" >&2; exit 1; \
		fi; \
	done; \
	for p in Makefile README.md install.sh go.mod go.sum .gitignore assets.go internal/cli/runner.go internal/mcp/server.go cmd/spacepro/main.go .github/workflows/ci.yml; do \
		if git check-ignore -q "$$p"; then \
			echo "git-hygiene FAIL: tracked/source path must not be ignored: $$p" >&2; exit 1; \
		fi; \
	done; \
	if git add -A --dry-run 2>/dev/null | grep -E '\.(exe|zip|test)['"'"'"]?$$'; then \
		echo "git-hygiene FAIL: git add -A would stage a binary/archive artifact" >&2; exit 1; \
	fi; \
	echo "git-hygiene OK: artifact rules cover root and bin/dist outputs; no binary staged by git add -A"

# T16: non-technical one-click installer (downloads a Release, verifies
# SHA256SUMS, installs to ~/.local/bin and prints PATH guidance).
install:
	@./install.sh

install-dry-run:
	@./install.sh --dry-run

clean:
	rm -f $(BIN_DIR)/spacepro $(BIN_DIR)/spacepro-* $(BIN_DIR)/tailcat-linux-arm64 $(BIN_DIR)/spatial-cast
	rm -f dist/spacepro-windows-amd64.zip dist/spacepro-windows-amd64.zip.sha256
	@rmdir $(BIN_DIR) 2>/dev/null || true
	@rmdir dist 2>/dev/null || true

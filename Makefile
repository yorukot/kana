# Kana: one binary with everything inside.
#
#   make          build ./kana
#   make test     Go, type and frontend tests
#   make e2e      browser tests against the real binary
#   make dev      live-reloading frontend on :5173, API on :8080

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
export CGO_ENABLED = 0

.PHONY: build web test e2e dev clean

build: web
	go build -trimpath -ldflags "-s -w -X main.version=$(VERSION)" -o kana ./cmd/kana

web: web/node_modules
	cd web && npm run build

web/node_modules: web/package-lock.json
	cd web && npm ci
	@touch web/node_modules

test: web
	go vet ./...
	go test ./...
	cd web && npm run check && npm test

# Uses the installed Google Chrome. To use Playwright's own browser instead:
#   cd web && npx playwright install chromium && PLAYWRIGHT_CHANNEL= make -C .. e2e
e2e: build
	cd web && npm run e2e

dev: web/node_modules
	@mkdir -p data
	@trap 'kill 0' EXIT; \
	KANA_PASSWORD=$${KANA_PASSWORD:-dev} go run ./cmd/kana --data-dir ./data & \
	cd web && npm run dev

clean:
	rm -rf kana web/node_modules web/test-results web/playwright-report
	find web/dist -mindepth 1 ! -name .gitkeep -delete

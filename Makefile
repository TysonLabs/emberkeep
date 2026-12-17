.PHONY: run build test vet fmt-check gate mac-min ci-mac

run:
	go run ./cmd/emberkeep

build:
	go build -o bin/emberkeep ./cmd/emberkeep
	go build -o bin/playground ./cmd/playground
	go build -o bin/emberkeep-server ./cmd/emberkeep-server
	go build -o bin/launcher ./cmd/launcher
	go build -o bin/mkrelease ./cmd/mkrelease
	go build -o bin/uisheet ./cmd/uisheet

test:
	go test ./...

vet:
	go vet ./...

fmt-check:
	@test -z "$$(gofmt -l .)" || (echo "gofmt needed:"; gofmt -l .; exit 1)

# The full check to run before a pull request.
gate: fmt-check vet test build

# The Mac build a release makes: the programs must run on macOS 12, not only
# on this Mac's macOS. The same check as the release and the GitHub Mac job.
mac-min:
	@mkdir -p bin/min
	@for p in emberkeep launcher emberkeep-server; do \
		MACOSX_DEPLOYMENT_TARGET=12.0 CGO_CFLAGS=-mmacosx-version-min=12.0 \
		CGO_LDFLAGS=-mmacosx-version-min=12.0 go build -o bin/min/$$p ./cmd/$$p || exit 1; \
		otool -l bin/min/$$p | grep -A4 LC_BUILD_VERSION | grep -q "minos 12.0" || \
			{ echo "$$p does not run on macOS 12"; exit 1; }; \
	done

# A pull request's Mac check: runs the gate and mac-min on the pushed HEAD in
# a clean checkout, and posts "game (Mac, local)" on the commit.
ci-mac:
	bash scripts/ci-mac.sh

.PHONY: run build test vet fmt-check gate ci-mac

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

# The Mac check before a release, on main: runs the gate and the macOS 12 build on the
# pushed HEAD in a clean checkout, and posts "game (Mac, local)" on the commit.
ci-mac:
	bash scripts/ci-mac.sh

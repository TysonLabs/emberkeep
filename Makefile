.PHONY: run playtest build test vet fmt-check speech-check gate release-check

run:
	go run ./cmd/emberkeep

# Start in a playtest scene: make playtest SCENE="troll level=4 weapon=bow". With no SCENE,
# or SCENE="list bog", it lists them. See docs/playtesting.md.
playtest:
	@go run ./cmd/playtest "$(SCENE)"

build:
	go build -o bin/emberkeep ./cmd/emberkeep
	go build -o bin/playground ./cmd/playground
	go build -o bin/emberkeep-server ./cmd/emberkeep-server
	go build -o bin/launcher ./cmd/launcher
	go build -o bin/mkrelease ./cmd/mkrelease
	go build -o bin/uisheet ./cmd/uisheet

test:
	go test -timeout 40m ./...

vet:
	go vet ./...

fmt-check:
	@test -z "$$(gofmt -l .)" || (echo "gofmt needed:"; gofmt -l .; exit 1)

# Every spoken line has its recording, and its text is as it was read out.
speech-check:
	python3 tools/speech/speech.py check
	python3 tools/speech/test_speech.py

# The full check to run before a pull request: GitHub runs no checks.
gate: fmt-check speech-check vet test build

# The check before a release, on main: every program of a release builds, for the Mac,
# Windows and Linux, from a clean checkout of HEAD. It runs no tests.
release-check:
	bash scripts/release-check.sh

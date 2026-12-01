VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ" || echo "unknown")
GIT_COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

GIT_COMMIT_MESSAGE ?= $(shell git log -n 1 --format=%B 2>/dev/null | tr '"' "'" | head -n 1 || echo "unknown")

build-install:
	@echo "> Building...";
	@$(MAKE) build --no-print-directory;
	@echo "> Installing(symlink)...";
	@$(MAKE) install --no-print-directory;
	@echo "> Complete! Symlink created to ${HOME}/.local/bin/konawalls";
	@echo "> Try: konawalls version";


build:
	@MSG="$(GIT_COMMIT_MESSAGE)"; \
	CGO_ENABLED=0 go build -ldflags "\
		-X 'okiscape/konawalls/utils.Version=$(VERSION)' \
		-X 'okiscape/konawalls/utils.BuildTime=$(BUILD_TIME)' \
		-X 'okiscape/konawalls/utils.GitCommit=$(GIT_COMMIT)' \
		-X \"okiscape/konawalls/utils.GitCommitMessage=$$MSG\"" -o konawalls
	@echo "Build succesful"

install:
	@ln -sf $(PWD)/konawalls ${HOME}/.local/bin/konawalls
	@echo "Symlink created $(PWD)/konawalls -> ${HOME}/.local/bin/konawalls"

version:
	@echo "Version:    $(VERSION)"
	@echo "Build time: $(BUILD_TIME)"
	@echo "Commit:     $(GIT_COMMIT)"

test:
	@go test ./...

check: test
	@go vet ./...

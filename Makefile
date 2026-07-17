VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ" || echo "unknown")
GIT_COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

GIT_COMMIT_MESSAGE ?= $(shell git log -n 1 --format=%B 2>/dev/null | tr '"' "'" | head -n 1 || echo "unknown")

build:
	@MSG="$(GIT_COMMIT_MESSAGE)"; \
	go build -ldflags "\
		-X 'okiscape/konawalls/utils.Version=$(VERSION)' \
		-X 'okiscape/konawalls/utils.BuildTime=$(BUILD_TIME)' \
		-X 'okiscape/konawalls/utils.GitCommit=$(GIT_COMMIT)' \
		-X \"okiscape/konawalls/utils.GitCommitMessage=$$MSG\"" \
		-o konawalls

install:

version:
	@echo "Version:    $(VERSION)"
	@echo "Build time: $(BUILD_TIME)"
	@echo "Commit:     $(GIT_COMMIT)"

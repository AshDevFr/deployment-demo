GOCMD=go

GOBUILD=$(GOCMD) build
GORUN=$(GOCMD) run

ifndef VERSION
override VERSION=`git describe --tags --abbrev=0 2>/dev/null || echo "0.0.0"`
endif
ifndef COMMIT_SHA
override COMMIT_SHA = `git rev-parse --short HEAD 2>/dev/null || echo "0000000"`
endif
ifndef BUILD_ENV
override BUILD_ENV = "development"
endif
BUILDTIME=`date +%FT%T%z`

GOOPTS=-ldflags "-X git.4sh.io/ash/deployment-demo/internal/version.Version=${VERSION} -X git.4sh.io/ash/deployment-demo/internal/version.Build=${COMMIT_SHA} -X git.4sh.io/ash/deployment-demo/internal/version.BuildTime=${BUILDTIME} -X git.4sh.io/ash/deployment-demo/internal/version.BuildEnv=${BUILD_ENV}"

BINARY_NAME=deployment-demo
BINARY_DIR=releases
BINARY_DARWIN=$(BINARY_NAME)_darwin
BINARY_UNIX=$(BINARY_NAME)_unix

.PHONY: all clean build-darwin build-linux

all: clean build-darwin build-linux

build: clean
	$(GOBUILD) -o $(BINARY_NAME) -v $(GOOPTS)

run:
	$(GORUN) $(GOOPTS) .  $(RUN_ARGS)

clean:
	rm -r $(BINARY_NAME) || true
	rm -rf $(BINARY_DIR) || true

# Cross compilation
build-darwin:
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 $(GOBUILD) -o $(BINARY_DIR)/$(BINARY_DARWIN) -v $(GOOPTS)

build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BINARY_DIR)/$(BINARY_UNIX) -v $(GOOPTS)

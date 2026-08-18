# Root Makefile — orchestration entry point
# Usage:
#   make build COMPONENT=server
#   make test                    # test all components
#   make test COMPONENT=cli      # test specific component
#   make lint                    # lint all components
#   make image COMPONENT=server  # build docker image

COMPONENT ?=
IMAGE_TAG ?= latest

.PHONY: build build-all test test-all lint lint-all image push clean help

help:
	@echo "Usage:"
	@echo "  make build COMPONENT=<name>   Build a specific component"
	@echo "  make build-all                Build all components"
	@echo "  make test [COMPONENT=<name>]  Test all or specific component"
	@echo "  make lint [COMPONENT=<name>]  Lint all or specific component"
	@echo "  make image COMPONENT=<name>   Build Docker image for component"

build:
	@if [ -z "$(COMPONENT)" ]; then echo "Usage: make build COMPONENT=<name>"; exit 1; fi
	$(MAKE) -C components/$(COMPONENT) build

build-all:
	@for d in components/*/; do \
		if [ -f "$$d/Makefile" ]; then \
			echo "==> Building $$d"; \
			$(MAKE) -C $$d build || exit 1; \
		fi; \
	done

test:
	@if [ -z "$(COMPONENT)" ]; then \
		for d in components/*/; do \
			if [ -f "$$d/Makefile" ]; then \
				echo "==> Testing $$d"; \
				$(MAKE) -C $$d test || exit 1; \
			fi; \
		done; \
	else \
		$(MAKE) -C components/$(COMPONENT) test; \
	fi

lint:
	@if [ -z "$(COMPONENT)" ]; then \
		for d in components/*/; do \
			if [ -f "$$d/Makefile" ]; then \
				echo "==> Linting $$d"; \
				$(MAKE) -C $$d lint || exit 1; \
			fi; \
		done; \
	else \
		$(MAKE) -C components/$(COMPONENT) lint; \
	fi

image:
	@if [ -z "$(COMPONENT)" ]; then echo "Usage: make image COMPONENT=<name>"; exit 1; fi
	$(MAKE) -C components/$(COMPONENT) image IMAGE_TAG=$(IMAGE_TAG)

push:
	@if [ -z "$(COMPONENT)" ]; then echo "Usage: make push COMPONENT=<name>"; exit 1; fi
	$(MAKE) -C components/$(COMPONENT) push IMAGE_TAG=$(IMAGE_TAG)

clean:
	@for d in components/*/; do \
		if [ -f "$$d/Makefile" ]; then \
			$(MAKE) -C $$d clean; \
		fi; \
	done

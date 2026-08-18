# Component Makefile — dashboard (TypeScript)
# Build the web console using pnpm + vite

IMAGE_NAME := swr.cn-south-1.myhuaweicloud.com/hdspace-devenv/devbridge-dashboard
IMAGE_TAG ?= latest
BUILD_DIR := dist

.PHONY: build test lint image push clean

build:
	pnpm install --frozen-lockfile
	pnpm build

test:
	pnpm test

lint:
	pnpm lint

image:
	docker build -t $(IMAGE_NAME):$(IMAGE_TAG) -f Dockerfile ../..

push:
	docker push $(IMAGE_NAME):$(IMAGE_TAG)

clean:
	rm -rf $(BUILD_DIR)/ node_modules/

# Component Makefile — cli (devbridge)
# Binary name follows the "四名合一" principle:
#   directory=cli, service=cli, binary=devbridge-cli, image=devbridge-cli

BINARY_NAME := devbridge-cli
IMAGE_NAME := swr.cn-south-1.myhuaweicloud.com/hdspace-devenv/devbridge-cli
IMAGE_TAG ?= latest
BUILD_DIR := bin

.PHONY: build test lint image push clean

build:
	go build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/...

test:
	go test -race -cover ./...

lint:
	golangci-lint run ./...

image:
	docker build -t $(IMAGE_NAME):$(IMAGE_TAG) -f Dockerfile ../..

push:
	docker push $(IMAGE_NAME):$(IMAGE_TAG)

clean:
	rm -rf $(BUILD_DIR)/

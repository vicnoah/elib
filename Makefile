APPNAME := hello
PROJECT := vectorapp
BUILD_TAG := 0.0.1
BUILD_VERSION := 0.0.1
# 使用semver自动生成版本号
BUILD_USER := $(shell git config user.name)
BUILD_HOST := $(shell hostname)
# 编译时间
BUILD_TIME := $(shell date +%Y-%m-%d_%H:%M:%S)

# MYSQL配置
MYSQL_HOST := 127.0.0.1
MYSQL_PORT := 3306
MYSQL_USER := root
MYSQL_PASSWORD := root

# 工具配置
BUF_VERSION := v1.10.0
EGO_VERSION := v1.1.5
WIRE_VERSION := v0.5.0
GSEMVER_VERSION := v0.7.1
LINT_VERSION := v1.50.1

# Build all by default, even if it's not first
.DEFAULT_GOAL := all

.PHONY: all
all: gen lint cover docker.build

# Includes
include $(BUILD_DIR)scripts/make/common.mk
include $(BUILD_DIR)scripts/make/git.mk
include $(BUILD_DIR)scripts/make/buf.mk
include $(BUILD_DIR)scripts/make/db.mk
include $(BUILD_DIR)scripts/make/go.mk
include $(BUILD_DIR)scripts/make/fmt.mk
include $(BUILD_DIR)scripts/make/gen.mk
include $(BUILD_DIR)scripts/make/tools.mk
include $(BUILD_DIR)scripts/make/openapi.mk
include $(BUILD_DIR)scripts/make/release.mk
include $(BUILD_DIR)scripts/make/docker.mk
include $(BUILD_DIR)scripts/make/deploy.mk

# ==============================================================================
# Usage

define USAGE_OPTIONS

Options:
  DEBUG            Whether to generate debug symbols. Default is 0.
  BINS             The binaries to build. Default is all of cmd.
                   This option is available when using: make build/build.multiarch
                   Example: make build BINS="vectorapp"
  IMAGES           Backend images to make. Default is all of cmd starting with.
                   This option is available when using: make docker.build
                   Example: make image.multiarch IMAGES=""
  REGISTRY_PREFIX  Docker registry prefix. Default is . 
                   Example: make push REGISTRY_PREFIX= VERSION=v1.6.2
  PLATFORMS        The multiple platforms to build. Default is linux_amd64 and linux_arm64.
                   This option is available when using: make build.multiarch/image.multiarch/push.multiarch
                   Example: make image.multiarch IMAGES="" PLATFORMS="linux_amd64 linux_arm64"
  VERSION          The version information compiled into binaries.
                   The default is obtained from gsemver or git.
  V                Set to 1 enable verbose build. Default is 0.
endef
export USAGE_OPTIONS

# 相关工具安装
.PHONY: install
install:
	@$(MAKE) git.hooks
	@$(MAKE) tools.install

# 代码格式化
.PHONY: lint
lint:
	@go mod tidy
	@$(MAKE) git.keep
	@$(MAKE) fmt.main
	@$(MAKE) buf.lint
	@$(MAKE) go.lint

# 代码生成
.PHONY: gen
gen:
	@$(MAKE) buf.gen
	@$(MAKE) GOFLAGS=-mod=mod go.gen

# 运行
.PHONY: run
run:
	@$(MAKE) EGO_DEBUG=true EGO_NAME=hello go.run

# 编译
.PHONY: build
build:
	@$(MAKE) go.build

# 编译alpine
.PHONY: build.alpine
build.alpine:
	@$(MAKE) go.build.alpine

.PHONY: docker.build
docker.build:
	@$(MAKE) go.build.alpine
	@mv vectorapp cmd/main && cd cmd/main && docker build -t harbor.vectec.io/egolayout/app:latest . && rm -f vectorapp

# 测试

.PHONY: dev-up
dev-up:
	@cd test && docker-compose up -d

.PHONY: dev-down
dev-down:
	@cd test && docker-compose down

# 准备测试所需数据
.PHONY: test-init
test-init:
	@mysql -h127.0.0.1 -uroot -proot < test/data/db.sql

.PHONY: test
test:
	@$(MAKE) go.test

.PHONY: e2e
e2e:
	@go test -race ./test/e2e/*

# cover 代码覆盖率
.PHONY: cover
cover:

# git相关操作
.PHONY: commit
commit:
	@$(MAKE) lint git.commit

# 生成tag
.PHONY: tag
tag:
	@$(MAKE) git.tag
	@$(MAKE) git.changelog
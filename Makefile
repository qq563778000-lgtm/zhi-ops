GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOARCH=$(shell go env GOARCH)
GOOS=$(shell go env GOOS)
VERSION ?= $(shell grep -E '^\s*version:' core/cmd/server/conf/app.yaml | awk '{print $$2}' | head -n 1)
ifeq ($(VERSION),)
VERSION=v2.0.0
endif

BASE_PATH := $(shell pwd)
BUILD_PATH = $(BASE_PATH)/build
WEB_PATH=$(BASE_PATH)/frontend
ASSERT_PATH=$(BASE_PATH)/core/cmd/server/web/assets
DEPLOY_PATH=$(BASE_PATH)/scripts/deploy
RESOURCE_URL ?= https://raw.githubusercontent.com/qq563778000-lgtm/zhi-ops-resources/main

CORE_PATH=$(BASE_PATH)/core
CORE_MAIN=$(CORE_PATH)/cmd/server/main.go
CORE_NAME=zhiops-core

AGENT_PATH=$(BASE_PATH)/agent
AGENT_MAIN=$(AGENT_PATH)/cmd/server/main.go
AGENT_NAME=zhiops-agent

PKG_DIR=$(BUILD_PATH)/zhiops-$(VERSION)-linux-$(GOARCH)


clean_assets:
	rm -rf $(ASSERT_PATH)

upx_bin:
	upx $(BUILD_PATH)/$(CORE_NAME)
	upx $(BUILD_PATH)/$(AGENT_NAME)

build_frontend:
	cd $(WEB_PATH) && npm ci && npm run build:pro

build_core_on_linux:
	cd $(CORE_PATH) \
	&& CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) $(GOBUILD) -trimpath -ldflags '-s -w' -o $(BUILD_PATH)/$(CORE_NAME) $(CORE_MAIN)

prepare_vm_helper:
	@if [ ! -f "$(AGENT_PATH)/utils/vm/helper/bin/zhiops-kvm-amd64" ] || [ ! -f "$(AGENT_PATH)/utils/vm/helper/bin/zhiops-kvm-arm64" ]; then \
		bash $(AGENT_PATH)/utils/vm/helper/prepare.sh; \
	fi

build_agent_on_linux: prepare_vm_helper
	cd $(AGENT_PATH) \
	&& CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) $(GOBUILD) -trimpath -ldflags '-s -w' -o $(BUILD_PATH)/$(AGENT_NAME) $(AGENT_MAIN)

build_core_on_darwin:
	cd $(CORE_PATH) \
	&& CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -trimpath -ldflags '-s -w' -o $(BUILD_PATH)/$(CORE_NAME) $(CORE_MAIN)

build_agent_on_darwin: prepare_vm_helper
	cd $(AGENT_PATH) \
	&& CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -trimpath -ldflags '-s -w' -o $(BUILD_PATH)/$(AGENT_NAME) $(AGENT_MAIN)

package_on_linux: build_all
	rm -rf $(PKG_DIR)
	mkdir -p $(PKG_DIR)
	cp $(BUILD_PATH)/$(CORE_NAME) $(PKG_DIR)/
	cp $(BUILD_PATH)/$(AGENT_NAME) $(PKG_DIR)/
	cp $(DEPLOY_PATH)/zhictl $(PKG_DIR)/
	cp $(DEPLOY_PATH)/install.sh $(PKG_DIR)/
	cp -r $(DEPLOY_PATH)/initscript $(PKG_DIR)/
	cp -r $(DEPLOY_PATH)/lang $(PKG_DIR)/
	printf '%s\n' "$(VERSION)" > $(PKG_DIR)/version.txt
	chmod +x $(PKG_DIR)/$(CORE_NAME) $(PKG_DIR)/$(AGENT_NAME) $(PKG_DIR)/zhictl $(PKG_DIR)/install.sh
	@if [ ! -f "$(PKG_DIR)/GeoIP.mmdb" ]; then \
		curl -fsSL "$(RESOURCE_URL)/geo/GeoIP.mmdb" -o $(PKG_DIR)/GeoIP.mmdb || true; \
	fi
	tar -C $(BUILD_PATH) -czf $(BUILD_PATH)/zhiops-$(VERSION)-linux-$(GOARCH).tar.gz zhiops-$(VERSION)-linux-$(GOARCH)

build_all: build_frontend build_core_on_linux build_agent_on_linux

build_on_local: clean_assets build_frontend build_core_on_darwin build_agent_on_darwin

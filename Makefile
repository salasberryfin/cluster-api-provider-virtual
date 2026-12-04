# Image URLs for each provider. This project ships two providers, each with
# its own controller and image (like kubeadm bootstrap/control-plane):
#   - controlplane    -> VirtualControlPlane controller
#   - infrastructure  -> VirtualCluster controller
REGISTRY ?= ghcr.io/salasberryfin
CONTROLPLANE_IMG ?= $(REGISTRY)/cluster-api-virtual-control-plane:dev
INFRASTRUCTURE_IMG ?= $(REGISTRY)/cluster-api-virtual-infrastructure:dev
# YEAR defines the year value used for substituting the YEAR placeholder in the boilerplate header.
YEAR ?= $(shell date +%Y)

# List of provider modules
ALL_GENERATE_MODULES = virtual-infrastructure virtual-control-plane

# Directories
ROOT_DIR:=$(shell dirname $(realpath $(firstword $(MAKEFILE_LIST))))
# Folders where generated code is placed
CAPVIRT_DIR := controlplane
CAPVIRTINFRA_DIR := infrastructure
# Project tools dir
BIN_DIR := bin
TOOLS_DIR := hack/tools
TOOLS_BIN_DIR := $(abspath $(TOOLS_DIR)/$(BIN_DIR))

# controller-gen
CONTROLLER_GEN_VER := v0.17.3
CONTROLLER_GEN_BIN := controller-gen
CONTROLLER_GEN := $(abspath $(TOOLS_BIN_DIR)/$(CONTROLLER_GEN_BIN)-$(CONTROLLER_GEN_VER))
CONTROLLER_GEN_PKG := sigs.k8s.io/controller-tools/cmd/controller-gen

# conversion-gen
CONVERSION_GEN_VER := v0.37.1
CONVERSION_GEN_BIN := conversion-gen
# We are intentionally using the binary without version suffix, to avoid the version
# in generated files.
CONVERSION_GEN := $(abspath $(TOOLS_BIN_DIR)/$(CONVERSION_GEN_BIN))
CONVERSION_GEN_PKG := k8s.io/code-generator/cmd/conversion-gen

GO_INSTALL := ./scripts/go-install.sh

# Get the currently used golang install path (in GOPATH/bin, unless GOBIN is set)
ifeq (,$(shell go env GOBIN))
GOBIN=$(shell go env GOPATH)/bin
else
GOBIN=$(shell go env GOBIN)
endif

# CONTAINER_TOOL defines the container tool to be used for building images.
# Be aware that the target commands are only tested with Docker which is
# scaffolded by default. However, you might want to replace it to use other
# tools. (i.e. podman)
CONTAINER_TOOL ?= docker

# Setting SHELL to bash allows bash commands to be executed by recipes.
# Options are set to exit when a recipe line exits non-zero or a piped command fails.
SHELL = /usr/bin/env bash -o pipefail
.SHELLFLAGS = -ec

.PHONY: all
all: build

##@ General

# The help target prints out all targets with their descriptions organized
# beneath their categories. The categories are represented by '##@' and the
# target descriptions by '##'. The awk command is responsible for reading the
# entire set of makefiles included in this invocation, looking for lines of the
# file as xyz: ## something, and then pretty-format the target and help. Then,
# if there's a line with ##@ something, that gets pretty-printed as a category.
# More info on the usage of ANSI control characters for terminal formatting:
# https://en.wikipedia.org/wiki/ANSI_escape_code#SGR_parameters
# More info on the awk command:
# http://linuxcommand.org/lc3_adv_awk.php

.PHONY: help
help: ## Display this help.
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Development

.PHONY: generate
generate: $(CONTROLLER_GEN) ## Run all generate-manifests-*, generate-go-deepcopy-* targets
	$(MAKE) generate-modules generate-manifests generate-go-deepcopy generate-go-conversions

.PHONY: generate-manifests
generate-manifests:
	$(MAKE) $(addprefix generate-manifests-,$(ALL_GENERATE_MODULES))

.PHONY: generate-manifests-virtual-control-plane
generate-manifests-virtual-control-plane: $(CONTROLLER_GEN)
	$(MAKE) clean-generated-yaml SRC_DIRS="./controlplane/config/crd/bases"
	$(CONTROLLER_GEN) \
		object:headerFile="./hack/boilerplate.go.txt",year=$(YEAR) \
		paths=./api/controlplane/... \
		paths=./internal/controller/controlplane/... \
		crd:crdVersions=v1 \
		rbac:roleName=manager-role \
		output:crd:dir=./controlplane/config/crd/bases \
		output:rbac:dir=./controlplane/config/rbac \
		output:webhook:dir=./controlplane/config/webhook \
		webhook

.PHONY: generate-manifests-virtual-infrastructure
generate-manifests-virtual-infrastructure: $(CONTROLLER_GEN)
	$(MAKE) clean-generated-yaml SRC_DIRS="./infrastructure/config/crd/bases"
	$(CONTROLLER_GEN) \
		object:headerFile="./hack/boilerplate.go.txt",year=$(YEAR) \
		paths=./api/infrastructure/... \
		paths=./internal/controller/infrastructure/... \
		crd:crdVersions=v1 \
		rbac:roleName=manager-role \
		output:crd:dir=./infrastructure/config/crd/bases \
		output:rbac:dir=./infrastructure/config/rbac \
		output:webhook:dir=./infrastructure/config/webhook \
		webhook

.PHONY: generate-modules
generate-modules: ## Run go mod tidy to ensure modules are up to date
	go mod tidy

.PHONY: generate-go-deepcopy
generate-go-deepcopy:  ## Run all generate-go-deepcopy-* targets
	$(MAKE) $(addprefix generate-go-deepcopy-,$(ALL_GENERATE_MODULES))

.PHONY: generate-go-deepcopy-virtual-infrastructure
generate-go-deepcopy-virtual-infrastructure: $(CONTROLLER_GEN) ## Generate deepcopy go code for infrastructure provider
	$(MAKE) clean-generated-deepcopy SRC_DIRS="./api/infrastructure"
	$(CONTROLLER_GEN) \
		object:headerFile="./hack/boilerplate.go.txt",year=$(YEAR) \
		paths=./api/infrastructure/...

.PHONY: generate-go-deepcopy-virtual-control-plane
generate-go-deepcopy-virtual-control-plane: $(CONTROLLER_GEN) ## Generate deepcopy go code for control plane provider
	$(MAKE) clean-generated-deepcopy SRC_DIRS="./api/controlplane"
	$(CONTROLLER_GEN) \
		object:headerFile="./hack/boilerplate.go.txt",year=$(YEAR) \
		paths=./api/controlplane/...


.PHONY: generate-go-conversions
generate-go-conversions: ## Run all generate-go-conversions-* targets
	$(MAKE) $(addprefix generate-go-conversions-,$(ALL_GENERATE_MODULES))

.PHONY: generate-go-conversions-virtual-infrastructure
generate-go-conversions-virtual-infrastructure: $(CONVERSION_GEN) ## Generate conversions go code for the infrastructure provider
	$(MAKE) clean-generated-conversions SRC_DIRS="./api/infrastructure/v1alpha1"
	$(CONVERSION_GEN) \
		--output-file=zz_generated.conversion.go $(ROOT_DIR)/$(CAPVIRTINFRA_DIR) \
		--go-header-file=./hack/boilerplate.go.txt \
		./api/infrastructure/v1alpha1

.PHONY: generate-go-conversions-virtual-control-plane
generate-go-conversions-virtual-control-plane: $(CONVERSION_GEN) ## Generate conversions go code for the control plane provider
	$(MAKE) clean-generated-conversions SRC_DIRS="./api/controlplane/v1alpha1"
	$(CONVERSION_GEN) \
		--output-file=zz_generated.conversion.go $(ROOT_DIR)/$(CAPVIRT_DIR) \
		--go-header-file=./hack/boilerplate.go.txt \
		./api/controlplane/v1alpha1

.PHONY: clean-generated-yaml
clean-generated-yaml: ## Remove files generated by conversion-gen from the mentioned dirs. Example SRC_DIRS="./api/v1alpha4"
	(IFS=','; for i in $(SRC_DIRS); do find $$i -type f -name '*.yaml' -exec rm -f {} \;; done)

.PHONY: clean-generated-deepcopy
clean-generated-deepcopy: ## Remove files generated by conversion-gen from the mentioned dirs. Example SRC_DIRS="./api/v1alpha4"
	(IFS=','; for i in $(SRC_DIRS); do find $$i -type f -name 'zz_generated.deepcopy*' -exec rm -f {} \;; done)

.PHONY: clean-generated-conversions
clean-generated-conversions: ## Remove files generated by conversion-gen from the mentioned dirs. Example SRC_DIRS="./api/v1alpha4"
	(IFS=','; for i in $(SRC_DIRS); do find $$i -type f -name 'zz_generated.conversion*' -exec rm -f {} \;; done)

.PHONY: fmt
fmt: ## Run go fmt against code.
	go fmt ./...

.PHONY: vet
vet: ## Run go vet against code.
	go vet ./...

# GINKGO_FOCUS optionally narrows the test run to matching Ginkgo specs,
# e.g. make test GINKGO_FOCUS="VirtualCluster Controller"
GINKGO_FOCUS ?=
GINKGO_ARGS := $(if $(GINKGO_FOCUS),-args -ginkgo.focus="$(GINKGO_FOCUS)",)

.PHONY: test
test: generate fmt vet setup-envtest ## Run tests. Optional: GINKGO_FOCUS="..." to run matching specs only.
	KUBEBUILDER_ASSETS="$(shell "$(ENVTEST)" use $(ENVTEST_K8S_VERSION) --bin-dir "$(LOCALBIN)" -p path)" go test $$(go list ./... | grep -v /e2e) -coverprofile cover.out $(GINKGO_ARGS)

# TODO(user): To use a different vendor for e2e tests, modify the setup under 'tests/e2e'.
# The default setup assumes Kind is pre-installed and builds/loads the Manager Docker image locally.
# kubectl kuberc is disabled by default for test isolation; enable with:
# - KUBECTL_KUBERC=true
# CertManager is installed by default; skip with:
# - CERT_MANAGER_INSTALL_SKIP=true
KIND_CLUSTER ?= capvirt-test-e2e

.PHONY: setup-test-e2e
setup-test-e2e: ## Set up a Kind cluster for e2e tests if it does not exist
	@command -v $(KIND) >/dev/null 2>&1 || { \
		echo "Kind is not installed. Please install Kind manually."; \
		exit 1; \
	}
	@case "$$($(KIND) get clusters)" in \
		*"$(KIND_CLUSTER)"*) \
			echo "Kind cluster '$(KIND_CLUSTER)' already exists. Skipping creation." ;; \
		*) \
			echo "Creating Kind cluster '$(KIND_CLUSTER)'..."; \
			$(KIND) create cluster --name $(KIND_CLUSTER) ;; \
	esac

.PHONY: test-e2e
test-e2e: setup-test-e2e generate-manifests generate fmt vet clusterctl ## Run the e2e tests. Expected an isolated environment using Kind.
	KIND=$(KIND) KIND_CLUSTER=$(KIND_CLUSTER) CLUSTERCTL=$(CLUSTERCTL) go test -tags=e2e ./test/e2e/ -v -ginkgo.v
	$(MAKE) cleanup-test-e2e

.PHONY: cleanup-test-e2e
cleanup-test-e2e: ## Tear down the Kind cluster used for e2e tests
	@$(KIND) delete cluster --name $(KIND_CLUSTER)

.PHONY: lint
lint: golangci-lint ## Run golangci-lint linter
	"$(GOLANGCI_LINT)" run

.PHONY: lint-fix
lint-fix: golangci-lint ## Run golangci-lint linter and perform fixes
	"$(GOLANGCI_LINT)" run --fix

.PHONY: lint-config
lint-config: golangci-lint ## Verify golangci-lint linter configuration
	"$(GOLANGCI_LINT)" config verify

##@ Build

ALL_MANAGERS = virtual-control-plane virtual-infrastructure

.PHONY: build
build: generate-manifests generate fmt vet ## Build both provider manager binaries.
	$(MAKE) $(addprefix build-,$(ALL_MANAGERS))

.PHONY: build-virtual-control-plane
build-virtual-control-plane: ## Build the control plane provider manager binary.
	go build -o bin/controlplane-manager ./controlplane

.PHONY: build-virtual-infrastructure
build-virtual-infrastructure: ## Build the infrastructure provider manager binary.
	go build -o bin/infrastructure-manager ./infrastructure

.PHONY: run-virtual-control-plane
run-virtual-control-plane: generate-manifests generate fmt vet ## Run the control plane provider from your host.
	go run ./controlplane

.PHONY: run-virtual-infrastructure
run-virtual-infrastructure: generate-manifests generate fmt vet ## Run the infrastructure provider from your host.
	go run ./infrastructure

# If you wish to build the manager image targeting other platforms you can use the --platform flag.
# (i.e. docker build --platform linux/arm64). However, you must enable docker buildKit for it.
# More info: https://docs.docker.com/develop/develop-images/build_enhancements/
# Override BASE_IMAGE to build from another registry, e.g.
# make docker-build-controlplane BASE_IMAGE=docker.io/library/golang:1.26
.PHONY: docker-build
docker-build: ## Build docker images for both providers.
	$(MAKE) docker-build-virtual-control-plane docker-build-virtual-infrastructure

.PHONY: docker-build-virtual-control-plane
docker-build-virtual-control-plane: ## Build the control plane provider image.
	$(CONTAINER_TOOL) build $(if $(BASE_IMAGE),--build-arg BASE_IMAGE=$(BASE_IMAGE)) --build-arg package=./controlplane -t ${CONTROLPLANE_IMG} .

.PHONY: docker-build-virtual-infrastructure
docker-build-virtual-infrastructure: ## Build the infrastructure provider image.
	$(CONTAINER_TOOL) build $(if $(BASE_IMAGE),--build-arg BASE_IMAGE=$(BASE_IMAGE)) --build-arg package=./infrastructure -t ${INFRASTRUCTURE_IMG} .

.PHONY: docker-push
docker-push: ## Push both provider images.
	$(CONTAINER_TOOL) push ${CONTROLPLANE_IMG}
	$(CONTAINER_TOOL) push ${INFRASTRUCTURE_IMG}

# PLATFORMS defines the target platforms for the manager image be built to provide support to multiple
# architectures. (i.e. make docker-buildx IMG=myregistry/mypoperator:0.0.1). To use this option you need to:
# - be able to use docker buildx. More info: https://docs.docker.com/build/buildx/
# - have enabled BuildKit. More info: https://docs.docker.com/develop/develop-images/build_enhancements/
# - be able to push the image to your registry (i.e. if you do not set a valid value via IMG=<myregistry/image:<tag>> then the export will fail)
# To adequately provide solutions that are compatible with multiple platforms, you should consider using this option.
PLATFORMS ?= linux/arm64,linux/amd64,linux/s390x,linux/ppc64le
.PHONY: docker-buildx
docker-buildx: ## Build and push docker images for both providers for cross-platform support
	$(MAKE) docker-buildx-image IMG=${CONTROLPLANE_IMG} PACKAGE=./controlplane
	$(MAKE) docker-buildx-image IMG=${INFRASTRUCTURE_IMG} PACKAGE=./infrastructure

.PHONY: docker-buildx-image
docker-buildx-image: ## Build and push a single image: make docker-buildx-image IMG=<image:tag> PACKAGE=./controlplane
	sed -e '1 s/\(^FROM\)/FROM --platform=\$$\{BUILDPLATFORM\}/; t' -e ' 1,// s//FROM --platform=\$$\{BUILDPLATFORM\}/' Dockerfile > Dockerfile.cross
	- $(CONTAINER_TOOL) buildx create --name cluster-api-provider-virtual-builder
	$(CONTAINER_TOOL) buildx use cluster-api-provider-virtual-builder
	$(CONTAINER_TOOL) buildx build --push --platform=$(PLATFORMS) $(if $(BASE_IMAGE),--build-arg BASE_IMAGE=$(BASE_IMAGE)) --build-arg package=$(PACKAGE) --tag $(IMG) -f Dockerfile.cross .
	- $(CONTAINER_TOOL) buildx rm cluster-api-provider-virtual-builder
	rm Dockerfile.cross

.PHONY: build-installer
build-installer: generate-manifests generate kustomize ## Generate a consolidated YAML with CRDs and deployments for both providers.
	mkdir -p $(RELEASE_DIR)
	"$(KUSTOMIZE)" build controlplane/config/default > $(RELEASE_DIR)/install.yaml
	"$(KUSTOMIZE)" build infrastructure/config/default >> $(RELEASE_DIR)/install.yaml

# VERSION is the release being cut, normally the git tag (v0.0.1).
VERSION ?= $(shell git describe --tags --always)
# RELEASE_DIR is where all build and release output is written.
RELEASE_DIR ?= out

.PHONY: release
release: generate-manifests generate kustomize ## Assemble the release assets into $(RELEASE_DIR) (VERSION = tag, e.g. v0.0.1).
	mkdir -p $(RELEASE_DIR)
	"$(KUSTOMIZE)" build controlplane/config/default | sed -e "s|$(CONTROLPLANE_IMG)|$(REGISTRY)/cluster-api-virtual-control-plane:$(VERSION)|" > $(RELEASE_DIR)/control-plane-components.yaml
	"$(KUSTOMIZE)" build infrastructure/config/default | sed -e "s|$(INFRASTRUCTURE_IMG)|$(REGISTRY)/cluster-api-virtual-infrastructure:$(VERSION)|" > $(RELEASE_DIR)/infrastructure-components.yaml
	cp metadata.yaml $(RELEASE_DIR)/metadata.yaml
	cp templates/cluster-template-*.yaml $(RELEASE_DIR)/
	@echo "Release assets for $(VERSION) in $(RELEASE_DIR)/"

.PHONY: clean-release
clean-release: ## Remove the release output directory.
	rm -rf $(RELEASE_DIR)

##@ Deployment

ifndef ignore-not-found
  ignore-not-found = false
endif

.PHONY: install
install: generate-manifests kustomize ## Install CRDs for both providers into the K8s cluster specified in ~/.kube/config.
	@out="$$( "$(KUSTOMIZE)" build controlplane/config/crd infrastructure/config/crd 2>/dev/null || true )"; \
	if [ -n "$$out" ]; then echo "$$out" | "$(KUBECTL)" apply -f -; else echo "No CRDs to install; skipping."; fi

.PHONY: uninstall
uninstall: generate-manifests kustomize ## Uninstall CRDs for both providers. Call with ignore-not-found=true to ignore resource not found errors during deletion.
	@out="$$( "$(KUSTOMIZE)" build controlplane/config/crd infrastructure/config/crd 2>/dev/null || true )"; \
	if [ -n "$$out" ]; then echo "$$out" | "$(KUBECTL)" delete --ignore-not-found=$(ignore-not-found) -f -; else echo "No CRDs to delete; skipping."; fi

.PHONY: deploy
deploy: generate-manifests kustomize ## Deploy both providers to the K8s cluster specified in ~/.kube/config.
	"$(KUSTOMIZE)" build controlplane/config/default | "$(KUBECTL)" apply -f -
	"$(KUSTOMIZE)" build infrastructure/config/default | "$(KUBECTL)" apply -f -

.PHONY: undeploy
undeploy: kustomize ## Undeploy both providers. Call with ignore-not-found=true to ignore resource not found errors during deletion.
	"$(KUSTOMIZE)" build controlplane/config/default | "$(KUBECTL)" delete --ignore-not-found=$(ignore-not-found) -f -
	"$(KUSTOMIZE)" build infrastructure/config/default | "$(KUBECTL)" delete --ignore-not-found=$(ignore-not-found) -f -

##@ Dependencies

## Location to install dependencies to
LOCALBIN ?= $(shell pwd)/bin
$(LOCALBIN):
	mkdir -p "$(LOCALBIN)"

## Tool Binaries
KUBECTL ?= kubectl
KIND ?= kind
KUSTOMIZE ?= $(LOCALBIN)/kustomize
CONTROLLER_GEN ?= $(LOCALBIN)/controller-gen
ENVTEST ?= $(LOCALBIN)/setup-envtest
GOLANGCI_LINT = $(LOCALBIN)/golangci-lint

## Tool Versions
KUSTOMIZE_VERSION ?= v5.8.1
CONTROLLER_TOOLS_VERSION ?= v0.22.0

#ENVTEST_VERSION is the controller-runtime version to use for setup-envtest, derived from go.mod
ENVTEST_VERSION ?= $(shell v='$(call gomodver,sigs.k8s.io/controller-runtime)'; \
  [ -n "$$v" ] || { echo "Set ENVTEST_VERSION manually (controller-runtime replace has no tag)" >&2; exit 1; }; \
  printf '%s\n' "$$v")

#ENVTEST_K8S_VERSION is the version of Kubernetes to use for setting up ENVTEST binaries (i.e. 1.31)
ENVTEST_K8S_VERSION ?= $(shell v='$(call gomodver,k8s.io/api)'; \
  [ -n "$$v" ] || { echo "Set ENVTEST_K8S_VERSION manually (k8s.io/api replace has no tag)" >&2; exit 1; }; \
  printf '%s\n' "$$v" | sed -E 's/^v?[0-9]+\.([0-9]+).*/1.\1/')

GOLANGCI_LINT_VERSION ?= v2.15.0
.PHONY: kustomize
kustomize: $(KUSTOMIZE) ## Download kustomize locally if necessary.
$(KUSTOMIZE): $(LOCALBIN)
	$(call go-install-tool,$(KUSTOMIZE),sigs.k8s.io/kustomize/kustomize/v5,$(KUSTOMIZE_VERSION))

.PHONY: $(CONTROLLER_GEN_BIN)
$(CONTROLLER_GEN_BIN): $(CONTROLLER_GEN) ## Build a local copy of controller-gen.

.PHONY: $(CONVERSION_GEN_BIN)
$(CONVERSION_GEN_BIN): $(CONVERSION_GEN) ## Build a local copy of conversion-gen.

.PHONY: $(KUSTOMIZE_BIN)
$(KUSTOMIZE_BIN): $(KUSTOMIZE) ## Build a local copy of kustomize.

.PHONY: $(CONVERSION_GEN)
$(CONVERSION_GEN): # Build conversion-gen from tools folder.
	GOBIN=$(TOOLS_BIN_DIR) $(GO_INSTALL) $(CONVERSION_GEN_PKG) $(CONVERSION_GEN_BIN) $(CONVERSION_GEN_VER)

$(CONTROLLER_GEN): # Build controller-gen from tools folder.
	GOBIN=$(TOOLS_BIN_DIR) $(GO_INSTALL) $(CONTROLLER_GEN_PKG) $(CONTROLLER_GEN_BIN) $(CONTROLLER_GEN_VER)

# clusterctl binary used by the e2e suite to initialize the management cluster.
CLUSTERCTL_VERSION ?= v1.14.4
CLUSTERCTL ?= $(LOCALBIN)/clusterctl-$(CLUSTERCTL_VERSION)

# E2E_VERSION is a prerelease marker reserved for e2e tests; it will never be a real release.
E2E_VERSION := v0.0.0-e2e

.PHONY: generate-e2e-data
generate-e2e-data: kustomize ## Regenerate the clusterctl local repository used by the e2e tests (from the current repo state).
	mkdir -p test/e2e/data/repository/control-plane-virtual/$(E2E_VERSION) test/e2e/data/repository/infrastructure-virtual/$(E2E_VERSION)
	cp test/e2e/data/metadata.yaml test/e2e/data/repository/control-plane-virtual/$(E2E_VERSION)/metadata.yaml
	cp test/e2e/data/metadata.yaml test/e2e/data/repository/infrastructure-virtual/$(E2E_VERSION)/metadata.yaml
	"$(KUSTOMIZE)" build controlplane/config/default > test/e2e/data/repository/control-plane-virtual/$(E2E_VERSION)/components.yaml
	"$(KUSTOMIZE)" build infrastructure/config/default > test/e2e/data/repository/infrastructure-virtual/$(E2E_VERSION)/components.yaml

.PHONY: clusterctl
clusterctl: $(CLUSTERCTL) ## Download clusterctl locally if necessary.
$(CLUSTERCTL): $(LOCALBIN)
	curl -sSL -o $(CLUSTERCTL) https://github.com/kubernetes-sigs/cluster-api/releases/download/$(CLUSTERCTL_VERSION)/clusterctl-linux-amd64
	chmod +x $(CLUSTERCTL)

.PHONY: setup-envtest
setup-envtest: envtest ## Download the binaries required for ENVTEST in the local bin directory.
	@echo "Setting up envtest binaries for Kubernetes version $(ENVTEST_K8S_VERSION)..."
	@"$(ENVTEST)" use $(ENVTEST_K8S_VERSION) --bin-dir "$(LOCALBIN)" -p path || { \
		echo "Error: Failed to set up envtest binaries for version $(ENVTEST_K8S_VERSION)."; \
		exit 1; \
	}

.PHONY: envtest
envtest: $(ENVTEST) ## Download setup-envtest locally if necessary.
$(ENVTEST): $(LOCALBIN)
	$(call go-install-tool,$(ENVTEST),sigs.k8s.io/controller-runtime/tools/setup-envtest,$(ENVTEST_VERSION))

.PHONY: golangci-lint
golangci-lint: $(GOLANGCI_LINT) ## Download golangci-lint locally if necessary.
$(GOLANGCI_LINT): $(LOCALBIN)
	$(call go-install-tool,$(GOLANGCI_LINT),github.com/golangci/golangci-lint/v2/cmd/golangci-lint,$(GOLANGCI_LINT_VERSION))
	@test -f .custom-gcl.yml && { \
		echo "Building custom golangci-lint with plugins..." && \
		$(GOLANGCI_LINT) custom --destination $(LOCALBIN) --name golangci-lint-custom && \
		mv -f $(LOCALBIN)/golangci-lint-custom $(GOLANGCI_LINT); \
	} || true

# go-install-tool will 'go install' any package with custom target and name of binary, if it doesn't exist
# $1 - target path with name of binary
# $2 - package url which can be installed
# $3 - specific version of package
define go-install-tool
@[ -f "$(1)-$(3)" ] && [ "$$(readlink -- "$(1)" 2>/dev/null)" = "$(1)-$(3)" ] || { \
set -e; \
package=$(2)@$(3) ;\
echo "Downloading $${package}" ;\
rm -f "$(1)" ;\
GOBIN="$(LOCALBIN)" go install $${package} ;\
mv "$(LOCALBIN)/$$(basename "$(1)")" "$(1)-$(3)" ;\
} ;\
ln -sf "$$(realpath "$(1)-$(3)")" "$(1)"
endef

define gomodver
$(shell go list -m -f '{{if .Replace}}{{.Replace.Version}}{{else}}{{.Version}}{{end}}' $(1) 2>/dev/null)
endef

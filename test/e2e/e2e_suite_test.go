//go:build e2e
// +build e2e

/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package e2e

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/salasberryfin/cluster-api-provider-virtual/test/utils"
)

var (
	// provider images to be built and loaded for testing; they match the
	// images referenced by each provider's config/default/manager_image_patch.yaml.
	controlPlaneImage   = "ghcr.io/salasberryfin/cluster-api-virtual-control-plane:dev"
	infrastructureImage = "ghcr.io/salasberryfin/cluster-api-virtual-infrastructure:dev"
	// shouldCleanupCertManager tracks whether CertManager was installed by this suite.
	shouldCleanupCertManager = false
)

// TestE2E runs the e2e test suite to validate the solution in an isolated environment.
// The default setup requires Kind and CertManager.
//
// To enable kubectl kuberc (use custom kubectl configurations), set: KUBECTL_KUBERC=true
// By default, kuberc is disabled to ensure consistent test behavior across different environments.
// To skip CertManager installation, set: CERT_MANAGER_INSTALL_SKIP=true
func TestE2E(t *testing.T) {
	RegisterFailHandler(Fail)
	_, _ = fmt.Fprintf(GinkgoWriter, "Starting cluster-api-provider-virtual e2e test suite\n")
	RunSpecs(t, "e2e suite")
}

var _ = BeforeSuite(func() {
	By("building the provider images")
	cmd := exec.Command("make", "docker-build")
	_, err := utils.Run(cmd)
	ExpectWithOffset(1, err).NotTo(HaveOccurred(), "Failed to build the provider images")

	By("loading the provider images on Kind")
	ExpectWithOffset(1, utils.LoadImageToKindClusterWithName(controlPlaneImage)).NotTo(HaveOccurred(), "Failed to load the control plane image into Kind")
	ExpectWithOffset(1, utils.LoadImageToKindClusterWithName(infrastructureImage)).NotTo(HaveOccurred(), "Failed to load the infrastructure image into Kind")

	configureKubectlKubeRC()
	initManagementCluster()
})

// initManagementCluster installs CAPI and the virtual providers into the
// management cluster with clusterctl, using the static clusterctl config in
// test/e2e/data/clusterctl.yaml (CAPV_REPO is set to this repository's path).
// The provider components are regenerated from the current repository state
// first, so the e2e always tests what is actually in the repo.
func initManagementCluster() {
	By("initializing the management cluster with clusterctl")

	_, thisFile, _, _ := runtime.Caller(0)
	repoRoot, err := filepath.Abs(filepath.Join(filepath.Dir(thisFile), "..", ".."))
	ExpectWithOffset(1, err).NotTo(HaveOccurred())
	ExpectWithOffset(1, os.Setenv("CAPV_REPO", repoRoot)).To(Succeed())

	By("regenerating provider components from the current repository state")
	_, err = utils.Run(exec.Command("make", "generate-e2e-data"))
	ExpectWithOffset(1, err).NotTo(HaveOccurred(), "Failed to generate e2e provider components")

	clusterctlBin := os.Getenv("CLUSTERCTL")
	ExpectWithOffset(1, clusterctlBin).NotTo(BeEmpty(), "CLUSTERCTL env var must point to the clusterctl binary (run via `make test-e2e`)")

	cmd := exec.Command(clusterctlBin, "init",
		"--config", filepath.Join(repoRoot, "test", "e2e", "data", "clusterctl.yaml"),
		"--infrastructure", "virtual",
		"--control-plane", "virtual",
	)
	_, err = utils.Run(cmd)
	ExpectWithOffset(1, err).NotTo(HaveOccurred(), "Failed to initialize the management cluster with clusterctl")
}

// Disable kubectl kuberc by default for test isolation.
// This prevents local kubectl configurations from affecting test behavior.
// To enable kuberc, set: KUBECTL_KUBERC=true
func configureKubectlKubeRC() {
	if os.Getenv("KUBECTL_KUBERC") != "true" {
		By("disabling kubectl kuberc for test isolation")
		err := os.Setenv("KUBECTL_KUBERC", "false")
		ExpectWithOffset(1, err).NotTo(HaveOccurred(), "Failed to disable kubectl kuberc")
		_, _ = fmt.Fprintf(GinkgoWriter,
			"kubectl kuberc disabled for consistent test behavior (override with KUBECTL_KUBERC=true)\n")
	} else {
		_, _ = fmt.Fprintf(GinkgoWriter, "kubectl kuberc enabled (KUBECTL_KUBERC=true)\n")
	}
}

// setupCertManager installs CertManager if needed for webhook tests.
// Skips installation if CERT_MANAGER_INSTALL_SKIP=true or if already present.
func setupCertManager() {
	if os.Getenv("CERT_MANAGER_INSTALL_SKIP") == "true" {
		_, _ = fmt.Fprintf(GinkgoWriter, "Skipping CertManager installation (CERT_MANAGER_INSTALL_SKIP=true)\n")
		return
	}

	By("checking if CertManager is already installed")
	if utils.IsCertManagerCRDsInstalled() {
		_, _ = fmt.Fprintf(GinkgoWriter, "CertManager is already installed. Skipping installation.\n")
		return
	}

	// Mark for cleanup before installation to handle interruptions and partial installs.
	shouldCleanupCertManager = true

	By("installing CertManager")
	Expect(utils.InstallCertManager()).To(Succeed(), "Failed to install CertManager")
}

// teardownCertManager uninstalls CertManager if it was installed by setupCertManager.
// This ensures we only remove what we installed.
func teardownCertManager() {
	if !shouldCleanupCertManager {
		_, _ = fmt.Fprintf(GinkgoWriter, "Skipping CertManager cleanup (not installed by this suite)\n")
		return
	}

	By("uninstalling CertManager")
	utils.UninstallCertManager()
}

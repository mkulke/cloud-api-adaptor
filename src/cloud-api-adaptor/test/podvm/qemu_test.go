// (C) Copyright Confidential Containers Contributors
// SPDX-License-Identifier: Apache-2.0

//go:build linux && amd64

package podvm

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/confidential-containers/cloud-api-adaptor/src/cloud-providers/util/cloudinit"
	"github.com/stretchr/testify/require"
)

func TestDebugPodVM(t *testing.T) {
	t.Run("QEMU", func(t *testing.T) {
		testDebugPodVM(t, qemuBackend{})
	})
}

type qemuBackend struct{}

func (qemuBackend) startGuest(t *testing.T, userData cloudinit.CloudConfigGenerator, transport *sshTransport) guest {
	t.Helper()

	image := os.Getenv("TEST_PODVM_IMAGE")
	if image == "" {
		t.Skip("TEST_PODVM_IMAGE is not set")
	}
	image, err := filepath.Abs(image)
	require.NoError(t, err)
	require.FileExists(t, image)
	requireDevice(t, "/dev/kvm")
	requireDevice(t, "/dev/vhost-vsock")

	qemuBinary := os.Getenv("TEST_PODVM_QEMU_BINARY")
	if qemuBinary == "" {
		qemuBinary = "qemu-system-x86_64"
	}
	qemuBinary, err = exec.LookPath(qemuBinary)
	require.NoError(t, err, "find QEMU")
	_, err = exec.LookPath("qemu-img")
	require.NoError(t, err, "find qemu-img")

	ovmfCode, ovmfVars, err := findOVMF()
	require.NoError(t, err)
	cid, err := guestCID()
	require.NoError(t, err)

	vm, err := startQEMU(qemuConfig{
		image:        image,
		qemuBinary:   qemuBinary,
		ovmfCode:     ovmfCode,
		ovmfVars:     ovmfVars,
		guestCID:     cid,
		sshTransport: transport,
		userData:     userData,
	})
	require.NoError(t, err)
	return vm
}

func (qemuBackend) testSpecifics(t *testing.T, vm guest) {
	t.Helper()

	t.Run("ConfigDriveMounted", func(t *testing.T) {
		var output []byte
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		err := retryUntil(ctx, "mounted config drive", func(ctx context.Context) error {
			var err error
			output, err = vm.runCommand(ctx,
				"findmnt --evaluate --mountpoint /media/cidata --source LABEL=cidata --types iso9660 --noheadings --output TARGET")
			return err
		})
		require.NoError(t, err, "findmnt output: %s", output)
		require.Equal(t, "/media/cidata\n", string(output))
	})

	t.Run("ConfigDriveService", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		require.NoError(t, waitForSystemdService(ctx, vm, "config-drive.service"))
	})
}

func (qemuBackend) checkEvidence(t *testing.T, evidence []byte) {
	t.Helper()
	require.JSONEq(t, `{"svn":"1","report_data":"cG9kdm0tdGVzdA=="}`, string(evidence))
}

func requireDevice(t *testing.T, path string) {
	t.Helper()

	info, err := os.Stat(path)
	require.NoError(t, err)
	require.NotZero(t, info.Mode()&os.ModeDevice, "%s is not a device", path)

	file, err := os.OpenFile(path, os.O_RDWR, 0)
	require.NoError(t, err, "%s is not accessible", path)
	require.NoError(t, file.Close())
}

// (C) Copyright Confidential Containers Contributors
// SPDX-License-Identifier: Apache-2.0

//go:build linux && amd64

package podvm

import "context"

// guest owns the command transport and lifecycle of a test PodVM.
type guest interface {
	waitReady(context.Context) error
	runCommand(context.Context, string) ([]byte, error)
	forwarderAddress() string
	close() error
}

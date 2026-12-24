// (C) Copyright Confidential Containers Contributors
// SPDX-License-Identifier: Apache-2.0

//go:build linux && amd64

package podvm

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
)

const sshPort = 22

type sshTransport struct {
	dial              func() (net.Conn, error)
	address           string
	signer            ssh.Signer
	trustFirstHostKey bool

	hostKeyMu sync.Mutex
	hostKey   ssh.PublicKey
}

type sshCommandResult struct {
	output []byte
	err    error
}

func (transport *sshTransport) sshClient() (*ssh.Client, error) {
	conn, err := transport.dial()
	if err != nil {
		return nil, err
	}

	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		conn.Close()
		return nil, fmt.Errorf("set SSH deadline: %w", err)
	}

	config := &ssh.ClientConfig{
		User:            "root",
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(transport.signer)},
		HostKeyCallback: transport.verifyHostKey,
	}
	clientConn, channels, requests, err := ssh.NewClientConn(conn, transport.address, config)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("SSH handshake: %w", err)
	}
	if err := conn.SetDeadline(time.Time{}); err != nil {
		clientConn.Close()
		return nil, fmt.Errorf("clear SSH deadline: %w", err)
	}

	return ssh.NewClient(clientConn, channels, requests), nil
}

func (transport *sshTransport) verifyHostKey(_ string, _ net.Addr, key ssh.PublicKey) error {
	transport.hostKeyMu.Lock()
	defer transport.hostKeyMu.Unlock()

	if transport.hostKey == nil {
		if !transport.trustFirstHostKey {
			return fmt.Errorf("SSH host key is not configured for %s", transport.address)
		}
		transport.hostKey = key
		return nil
	}
	if !bytes.Equal(transport.hostKey.Marshal(), key.Marshal()) {
		return fmt.Errorf(
			"SSH host key changed: expected %s, got %s",
			ssh.FingerprintSHA256(transport.hostKey),
			ssh.FingerprintSHA256(key),
		)
	}
	return nil
}

func (transport *sshTransport) runCommand(ctx context.Context, command string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("run SSH command: %w", err)
	}

	client, err := transport.sshClient()
	if err != nil {
		return nil, err
	}
	defer client.Close()

	result := make(chan sshCommandResult, 1)
	go func() {
		session, err := client.NewSession()
		if err != nil {
			result <- sshCommandResult{err: err}
			return
		}
		defer session.Close()

		output, err := session.CombinedOutput(command)
		result <- sshCommandResult{output: output, err: err}
	}()

	select {
	case result := <-result:
		return result.output, result.err
	case <-ctx.Done():
		_ = client.Close()
		return nil, fmt.Errorf("run SSH command: %w", ctx.Err())
	}
}

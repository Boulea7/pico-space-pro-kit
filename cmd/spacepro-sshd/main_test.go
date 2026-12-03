package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"io"
	"net"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

func startTestSSHD(t *testing.T) (addr string, clientCfg *ssh.ClientConfig, closeServer func()) {
	t.Helper()

	_, hostPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	hostSigner, err := ssh.NewSignerFromKey(hostPriv)
	if err != nil {
		t.Fatal(err)
	}

	_, clientPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	clientSigner, err := ssh.NewSignerFromKey(clientPriv)
	if err != nil {
		t.Fatal(err)
	}
	allowedPub := clientSigner.PublicKey().Marshal()

	srvCfg := &ssh.ServerConfig{
		PublicKeyCallback: func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if bytes.Equal(key.Marshal(), allowedPub) {
				return &ssh.Permissions{}, nil
			}
			return nil, fmt.Errorf("unauthorized key")
		},
	}
	srvCfg.AddHostKey(hostSigner)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go handleConn(c, srvCfg, "/bin/sh", false)
		}
	}()

	cliCfg := &ssh.ClientConfig{
		User:            "shell",
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(clientSigner)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         5 * time.Second,
	}
	return ln.Addr().String(), cliCfg, func() { _ = ln.Close() }
}

func TestReverseTunnelTCPIPForwardAndCancel(t *testing.T) {
	addr, cliCfg, closeServer := startTestSSHD(t)
	defer closeServer()

	client, err := ssh.Dial("tcp", addr, cliCfg)
	if err != nil {
		t.Fatalf("ssh dial failed: %v", err)
	}
	defer client.Close()

	// 1. Keepalive global request returns ok=true.
	ok, _, err := client.SendRequest("keepalive@openssh.com", true, nil)
	if err != nil || !ok {
		t.Fatalf("expected keepalive ok=true, got ok=%v err=%v", ok, err)
	}

	// 2. Ephemeral port reverse tunnel (BindPort == 0) via ssh.Client.Listen -> tcpip-forward + forwarded-tcpip.
	remoteLn, err := client.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("remote listen (127.0.0.1:0) failed: %v", err)
	}

	echoDone := make(chan error, 1)
	go func() {
		conn, aerr := remoteLn.Accept()
		if aerr != nil {
			echoDone <- aerr
			return
		}
		defer conn.Close()
		buf := make([]byte, 64)
		n, rerr := conn.Read(buf)
		if rerr != nil {
			echoDone <- rerr
			return
		}
		_, werr := conn.Write(append([]byte("echo:"), buf[:n]...))
		echoDone <- werr
	}()

	dialed, err := net.DialTimeout("tcp", remoteLn.Addr().String(), 3*time.Second)
	if err != nil {
		t.Fatalf("dial reversed loopback listener %s failed: %v", remoteLn.Addr(), err)
	}
	if _, err := dialed.Write([]byte("hello-spacepro")); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	resp, err := io.ReadAll(dialed)
	_ = dialed.Close()
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if string(resp) != "echo:hello-spacepro" {
		t.Fatalf("expected 'echo:hello-spacepro', got %q", string(resp))
	}
	if err := <-echoDone; err != nil {
		t.Fatalf("reverse tunnel handler error: %v", err)
	}

	// 3. Cancel reverse tunnel via remoteLn.Close() -> cancel-tcpip-forward closes listener.
	listenAddr := remoteLn.Addr().String()
	if err := remoteLn.Close(); err != nil {
		t.Fatalf("cancel-tcpip-forward failed: %v", err)
	}
	time.Sleep(40 * time.Millisecond)
	if c, derr := net.DialTimeout("tcp", listenAddr, 200*time.Millisecond); derr == nil {
		_ = c.Close()
		t.Fatalf("expected listener %s closed after cancel-tcpip-forward", listenAddr)
	}
}

func TestReverseTunnelLocalhostAndDisconnectCleanup(t *testing.T) {
	addr, cliCfg, closeServer := startTestSSHD(t)
	defer closeServer()

	// Find a free ephemeral port, release it, then bind it explicitly via ssh -R localhost:<port>.
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	fixedPort := probe.Addr().(*net.TCPAddr).Port
	_ = probe.Close()

	client, err := ssh.Dial("tcp", addr, cliCfg)
	if err != nil {
		t.Fatalf("ssh dial failed: %v", err)
	}

	// OpenSSH sends "localhost" or "" when -R <port>:127.0.0.1:<local> is used.
	remoteLn, err := client.Listen("tcp", fmt.Sprintf("localhost:%d", fixedPort))
	if err != nil {
		t.Fatalf("remote listen localhost:%d failed: %v", fixedPort, err)
	}

	go func() {
		conn, aerr := remoteLn.Accept()
		if aerr != nil {
			return
		}
		defer conn.Close()
		_, _ = conn.Write([]byte("pong"))
	}()

	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", fixedPort), 3*time.Second)
	if err != nil {
		t.Fatalf("dial fixed reverse port %d failed: %v", fixedPort, err)
	}
	got, _ := io.ReadAll(conn)
	_ = conn.Close()
	if string(got) != "pong" {
		t.Fatalf("expected 'pong', got %q", string(got))
	}

	// Disconnecting the SSH client MUST close all active reverse listeners cleanly.
	_ = client.Close()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		c, derr := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", fixedPort), 100*time.Millisecond)
		if derr != nil {
			return
		}
		_ = c.Close()
		time.Sleep(30 * time.Millisecond)
	}
	t.Fatalf("listener on 127.0.0.1:%d remained open after SSH client disconnected", fixedPort)
}

func TestResolveForwardBindHostLoopbackGuard(t *testing.T) {
	if got := resolveForwardBindHost("", false); got != "127.0.0.1" {
		t.Fatalf("empty addr: got %q", got)
	}
	if got := resolveForwardBindHost("localhost", false); got != "127.0.0.1" {
		t.Fatalf("localhost: got %q", got)
	}
	if got := resolveForwardBindHost("0.0.0.0", false); got != "127.0.0.1" {
		t.Fatalf("0.0.0.0 without gateway-ports must clamp to 127.0.0.1, got %q", got)
	}
	if got := resolveForwardBindHost("::1", false); got != "::1" {
		t.Fatalf("::1: got %q", got)
	}
	if got := resolveForwardBindHost("0.0.0.0", true); got != "0.0.0.0" {
		t.Fatalf("0.0.0.0 with gateway-ports=true: got %q", got)
	}
}

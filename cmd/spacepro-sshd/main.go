// Command spacepro-sshd runs a rootless Ed25519 SSH server on Android 16 (PICO OS 6).
// It binds an unprivileged TCP port as the ADB shell user and provides PTY shells,
// remote command execution, local TCP forwarding (direct-tcpip), and wireless reverse
// TCP forwarding (tcpip-forward / forwarded-tcpip) without device root.
package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"encoding/pem"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/creack/pty"
	"golang.org/x/crypto/ssh"
)

const defaultPath = "/system/bin:/system_ext/bin:/vendor/bin:/product/bin:/data/local/tmp"

type ptyConfig struct {
	term string
	cols uint32
	rows uint32
	set  bool
}

func main() {
	listenAddr := flag.String("listen", "0.0.0.0:2222", "TCP address to listen on")
	hostKeyPath := flag.String("host-key", "/data/local/tmp/.spacepro-ssh/ssh_host_ed25519_key", "Path to persistent Ed25519 host key")
	authKeysPath := flag.String("authorized-keys", "/data/local/tmp/.spacepro-ssh/authorized_keys", "Path to OpenSSH authorized_keys")
	shellPath := flag.String("shell", "/system/bin/sh", "Default shell executable")
	allowGateway := flag.Bool("gateway-ports", false, "Allow tcpip-forward reverse tunnels to bind non-loopback interfaces")
	flag.Parse()

	signer, err := loadOrCreateHostKey(*hostKeyPath)
	if err != nil {
		log.Fatalf("host key error: %v", err)
	}

	authorized, err := loadAuthorizedKeys(*authKeysPath)
	if err != nil {
		log.Fatalf("authorized_keys error: %v", err)
	}
	if len(authorized) == 0 {
		log.Fatalf("no public keys loaded from %s", *authKeysPath)
	}

	cfg := &ssh.ServerConfig{
		PublicKeyCallback: func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			raw := key.Marshal()
			for _, allowed := range authorized {
				if bytes.Equal(raw, allowed.Marshal()) {
					return &ssh.Permissions{
						Extensions: map[string]string{
							"pubkey-fp": ssh.FingerprintSHA256(key),
						},
					}, nil
				}
			}
			return nil, fmt.Errorf("unknown public key")
		},
	}
	cfg.AddHostKey(signer)

	ln, err := net.Listen("tcp", *listenAddr)
	if err != nil {
		log.Fatalf("listen %s: %v", *listenAddr, err)
	}
	log.Printf("spacepro-sshd listening on %s (%d authorized keys)", *listenAddr, len(authorized))

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("accept error: %v", err)
			continue
		}
		go handleConn(conn, cfg, *shellPath, *allowGateway)
	}
}

func loadOrCreateHostKey(path string) (ssh.Signer, error) {
	if data, err := os.ReadFile(path); err == nil {
		return ssh.ParsePrivateKey(data)
	} else if !os.IsNotExist(err) {
		return nil, err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	block, err := ssh.MarshalPrivateKey(priv, "spacepro-sshd")
	if err != nil {
		return nil, err
	}
	pemBytes := pem.EncodeToMemory(block)
	// Persist the host key so clients do not hit host-key mismatch warnings after restarts.
	if err := os.WriteFile(path, pemBytes, 0o600); err != nil {
		return nil, err
	}
	return ssh.ParsePrivateKey(pemBytes)
}

func loadAuthorizedKeys(path string) ([]ssh.PublicKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var keys []ssh.PublicKey
	rest := data
	for len(rest) > 0 {
		trimmed := bytes.TrimSpace(rest)
		if len(trimmed) == 0 {
			break
		}
		key, _, _, next, parseErr := ssh.ParseAuthorizedKey(rest)
		if parseErr != nil {
			// Skip malformed lines without failing on comments or trailing whitespace.
			if idx := bytes.IndexByte(rest, '\n'); idx >= 0 {
				rest = rest[idx+1:]
				continue
			}
			break
		}
		keys = append(keys, key)
		rest = next
	}
	return keys, nil
}

func handleConn(raw net.Conn, cfg *ssh.ServerConfig, shellPath string, allowGateway bool) {
	defer raw.Close()
	sconn, chans, reqs, err := ssh.NewServerConn(raw, cfg)
	if err != nil {
		log.Printf("handshake failed from %s: %v", raw.RemoteAddr(), err)
		return
	}
	forwards := newForwardRegistry()
	defer forwards.CloseAll()
	defer sconn.Close()

	go handleGlobalRequests(sconn, reqs, forwards, allowGateway)

	for newCh := range chans {
		switch newCh.ChannelType() {
		case "session":
			ch, requests, acceptErr := newCh.Accept()
			if acceptErr != nil {
				continue
			}
			go handleSession(ch, requests, shellPath)
		case "direct-tcpip":
			go handleDirectTCPIP(newCh)
		default:
			_ = newCh.Reject(ssh.UnknownChannelType, "unsupported channel type")
		}
	}
}

type tcpipForwardMsg struct {
	BindAddr string
	BindPort uint32
}

type forwardedTCPIPMsg struct {
	ConnectedAddr string
	ConnectedPort uint32
	OriginAddr    string
	OriginPort    uint32
}

type forwardKey struct {
	bindAddr string
	port     uint32
}

type forwardRegistry struct {
	mu        sync.Mutex
	closed    bool
	listeners map[forwardKey]net.Listener
}

func newForwardRegistry() *forwardRegistry {
	return &forwardRegistry{
		listeners: make(map[forwardKey]net.Listener),
	}
}

func (r *forwardRegistry) Add(key forwardKey, ln net.Listener) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return false
	}
	if _, exists := r.listeners[key]; exists {
		return false
	}
	r.listeners[key] = ln
	return true
}

func (r *forwardRegistry) Remove(bindAddr string, port uint32) (net.Listener, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := forwardKey{bindAddr: bindAddr, port: port}
	if ln, ok := r.listeners[key]; ok {
		delete(r.listeners, key)
		return ln, true
	}
	// Fallback match when client cancels with normalized loopback alias.
	norm := normalizeLoopbackAlias(bindAddr)
	for k, ln := range r.listeners {
		if k.port == port && normalizeLoopbackAlias(k.bindAddr) == norm {
			delete(r.listeners, k)
			return ln, true
		}
	}
	return nil, false
}

func (r *forwardRegistry) DeleteIfMatch(key forwardKey, ln net.Listener) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if cur, ok := r.listeners[key]; ok && cur == ln {
		delete(r.listeners, key)
	}
}

func (r *forwardRegistry) CloseAll() {
	r.mu.Lock()
	r.closed = true
	toClose := make([]net.Listener, 0, len(r.listeners))
	for k, ln := range r.listeners {
		toClose = append(toClose, ln)
		delete(r.listeners, k)
	}
	r.mu.Unlock()

	for _, ln := range toClose {
		_ = ln.Close()
	}
}

func normalizeLoopbackAlias(addr string) string {
	switch strings.TrimSpace(strings.ToLower(addr)) {
	case "", "localhost", "127.0.0.1", "0.0.0.0":
		return "127.0.0.1"
	case "::1", "::":
		return "::1"
	default:
		return strings.TrimSpace(addr)
	}
}

func resolveForwardBindHost(requested string, allowGateway bool) string {
	trimmed := strings.TrimSpace(requested)
	if allowGateway {
		if trimmed == "" {
			return "0.0.0.0"
		}
		return trimmed
	}
	switch strings.ToLower(trimmed) {
	case "", "localhost", "127.0.0.1", "0.0.0.0":
		return "127.0.0.1"
	case "::1", "::":
		return "::1"
	default:
		if ip := net.ParseIP(trimmed); ip != nil && ip.IsLoopback() {
			return trimmed
		}
		return "127.0.0.1"
	}
}

func handleGlobalRequests(sconn *ssh.ServerConn, reqs <-chan *ssh.Request, forwards *forwardRegistry, allowGateway bool) {
	for req := range reqs {
		switch req.Type {
		case "tcpip-forward":
			var msg tcpipForwardMsg
			if err := ssh.Unmarshal(req.Payload, &msg); err != nil {
				replyIfNeeded(req, false)
				continue
			}
			if msg.BindPort > 65535 {
				replyIfNeeded(req, false)
				continue
			}
			listenHost := resolveForwardBindHost(msg.BindAddr, allowGateway)
			ln, err := net.Listen("tcp", net.JoinHostPort(listenHost, strconv.FormatUint(uint64(msg.BindPort), 10)))
			if err != nil {
				log.Printf("tcpip-forward listen %s:%d failed: %v", listenHost, msg.BindPort, err)
				replyIfNeeded(req, false)
				continue
			}
			tcpAddr, ok := ln.Addr().(*net.TCPAddr)
			if !ok {
				_ = ln.Close()
				replyIfNeeded(req, false)
				continue
			}
			actualPort := uint32(tcpAddr.Port)
			key := forwardKey{bindAddr: msg.BindAddr, port: actualPort}
			if !forwards.Add(key, ln) {
				_ = ln.Close()
				replyIfNeeded(req, false)
				continue
			}
			if req.WantReply {
				if msg.BindPort == 0 {
					replyPayload := ssh.Marshal(struct{ Port uint32 }{Port: actualPort})
					_ = req.Reply(true, replyPayload)
				} else {
					_ = req.Reply(true, nil)
				}
			}
			log.Printf("tcpip-forward active: %s -> %s (requested=%q:%d)", sconn.RemoteAddr(), ln.Addr(), msg.BindAddr, msg.BindPort)
			go acceptForwardedLoop(sconn, ln, key, forwards)

		case "cancel-tcpip-forward":
			var msg tcpipForwardMsg
			if err := ssh.Unmarshal(req.Payload, &msg); err != nil {
				replyIfNeeded(req, false)
				continue
			}
			ln, ok := forwards.Remove(msg.BindAddr, msg.BindPort)
			if !ok {
				replyIfNeeded(req, false)
				continue
			}
			_ = ln.Close()
			log.Printf("cancel-tcpip-forward closed %q:%d for %s", msg.BindAddr, msg.BindPort, sconn.RemoteAddr())
			replyIfNeeded(req, true)

		case "keepalive@openssh.com":
			replyIfNeeded(req, true)

		default:
			replyIfNeeded(req, false)
		}
	}
}

func acceptForwardedLoop(sconn *ssh.ServerConn, ln net.Listener, key forwardKey, forwards *forwardRegistry) {
	defer forwards.DeleteIfMatch(key, ln)
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go handleForwardedTCPIP(sconn, conn, key.bindAddr, key.port)
	}
}

func handleForwardedTCPIP(sconn *ssh.ServerConn, localConn net.Conn, connectedAddr string, connectedPort uint32) {
	defer localConn.Close()

	originAddr := "127.0.0.1"
	var originPort uint32
	if host, portStr, err := net.SplitHostPort(localConn.RemoteAddr().String()); err == nil {
		originAddr = host
		if p, perr := strconv.ParseUint(portStr, 10, 32); perr == nil {
			originPort = uint32(p)
		}
	}

	payload := ssh.Marshal(&forwardedTCPIPMsg{
		ConnectedAddr: connectedAddr,
		ConnectedPort: connectedPort,
		OriginAddr:    originAddr,
		OriginPort:    originPort,
	})
	ch, chReqs, err := sconn.OpenChannel("forwarded-tcpip", payload)
	if err != nil {
		log.Printf("forwarded-tcpip open failed for %q:%d: %v", connectedAddr, connectedPort, err)
		return
	}
	go ssh.DiscardRequests(chReqs)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = io.Copy(ch, localConn)
		_ = ch.CloseWrite()
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(localConn, ch)
		if tc, ok := localConn.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
	}()
	wg.Wait()
	_ = ch.Close()
}

func handleSession(ch ssh.Channel, reqs <-chan *ssh.Request, shellPath string) {
	defer ch.Close()

	env := baseEnv()
	termCfg := ptyConfig{term: "xterm-256color", cols: 120, rows: 36}
	var cmd *exec.Cmd
	var ptmx *os.File
	var started bool

	for req := range reqs {
		switch req.Type {
		case "env":
			if k, v, ok := parseEnvPayload(req.Payload); ok && k != "" {
				env = setEnvVar(env, k, v)
			}
			replyIfNeeded(req, true)

		case "pty-req":
			if term, cols, rows, ok := parsePTYPayload(req.Payload); ok {
				if term != "" {
					termCfg.term = term
				}
				if cols > 0 && rows > 0 {
					termCfg.cols = cols
					termCfg.rows = rows
				}
				termCfg.set = true
				env = setEnvVar(env, "TERM", termCfg.term)
				replyIfNeeded(req, true)
			} else {
				replyIfNeeded(req, false)
			}

		case "window-change":
			if cols, rows, ok := parseWindowChangePayload(req.Payload); ok && ptmx != nil {
				_ = pty.Setsize(ptmx, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
			}
			replyIfNeeded(req, true)

		case "shell":
			if started {
				replyIfNeeded(req, false)
				continue
			}
			started = true
			cmd = exec.Command(shellPath, "-i")
			cmd.Env = env
			cmd.Dir = "/data/local/tmp"
			replyIfNeeded(req, true)
			if termCfg.set {
				ptmx = runWithPTY(ch, cmd, termCfg)
			} else {
				runWithPipes(ch, cmd)
			}
			return

		case "exec":
			if started {
				replyIfNeeded(req, false)
				continue
			}
			cmdline, ok := parseStringPayload(req.Payload)
			if !ok {
				replyIfNeeded(req, false)
				return
			}
			started = true
			cmd = exec.Command(shellPath, "-c", cmdline)
			cmd.Env = env
			cmd.Dir = "/data/local/tmp"
			replyIfNeeded(req, true)
			if termCfg.set {
				ptmx = runWithPTY(ch, cmd, termCfg)
			} else {
				runWithPipes(ch, cmd)
			}
			return

		default:
			replyIfNeeded(req, false)
		}
	}
}

func runWithPTY(ch ssh.Channel, cmd *exec.Cmd, termCfg ptyConfig) *os.File {
	ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{
		Cols: uint16(termCfg.cols),
		Rows: uint16(termCfg.rows),
	})
	if err != nil {
		// Fall back to pipes when SELinux or devpts restricts PTY allocation for a shell client.
		runWithPipes(ch, cmd)
		return nil
	}

	var once sync.Once
	closePTY := func() {
		once.Do(func() {
			_ = ptmx.Close()
		})
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, _ = io.Copy(ch, ptmx)
		_ = ch.CloseWrite()
	}()
	go func() {
		_, _ = io.Copy(ptmx, ch)
		closePTY()
	}()

	err = cmd.Wait()
	closePTY()
	wg.Wait()
	sendExitStatus(ch, exitCode(err))
	return ptmx
}

func runWithPipes(ch ssh.Channel, cmd *exec.Cmd) {
	stdin, err := cmd.StdinPipe()
	if err != nil {
		sendExitStatus(ch, 1)
		return
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		sendExitStatus(ch, 1)
		return
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		sendExitStatus(ch, 1)
		return
	}

	if err := cmd.Start(); err != nil {
		_, _ = fmt.Fprintf(ch.Stderr(), "start failed: %v\n", err)
		sendExitStatus(ch, 127)
		return
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = io.Copy(ch, stdout)
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(ch.Stderr(), stderr)
	}()
	go func() {
		_, _ = io.Copy(stdin, ch)
		_ = stdin.Close()
	}()

	wg.Wait()
	waitErr := cmd.Wait()
	_ = ch.CloseWrite()
	sendExitStatus(ch, exitCode(waitErr))
}

func handleDirectTCPIP(newCh ssh.NewChannel) {
	var msg struct {
		DestAddr   string
		DestPort   uint32
		OriginAddr string
		OriginPort uint32
	}
	if err := ssh.Unmarshal(newCh.ExtraData(), &msg); err != nil {
		_ = newCh.Reject(ssh.Prohibited, "invalid forward payload")
		return
	}
	target := net.JoinHostPort(msg.DestAddr, fmt.Sprintf("%d", msg.DestPort))
	remote, err := net.Dial("tcp", target)
	if err != nil {
		_ = newCh.Reject(ssh.ConnectionFailed, err.Error())
		return
	}
	ch, reqs, err := newCh.Accept()
	if err != nil {
		_ = remote.Close()
		return
	}
	go ssh.DiscardRequests(reqs)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = io.Copy(remote, ch)
		if tc, ok := remote.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(ch, remote)
		_ = ch.CloseWrite()
	}()
	wg.Wait()
	_ = ch.Close()
	_ = remote.Close()
}

func baseEnv() []string {
	return []string{
		"PATH=" + defaultPath,
		"HOME=/data/local/tmp",
		"TMPDIR=/data/local/tmp",
		"TERM=xterm-256color",
		"USER=shell",
	}
}

func setEnvVar(env []string, key, value string) []string {
	prefix := key + "="
	for i, kv := range env {
		if strings.HasPrefix(kv, prefix) {
			env[i] = prefix + value
			return env
		}
	}
	return append(env, prefix+value)
}

func replyIfNeeded(req *ssh.Request, ok bool) {
	if req.WantReply {
		_ = req.Reply(ok, nil)
	}
}

func sendExitStatus(ch ssh.Channel, code uint32) {
	var buf [4]byte
	binary.BigEndian.PutUint32(buf[:], code)
	_, _ = ch.SendRequest("exit-status", false, buf[:])
}

func exitCode(err error) uint32 {
	if err == nil {
		return 0
	}
	if ee, ok := err.(*exec.ExitError); ok {
		if ws, ok := ee.Sys().(syscall.WaitStatus); ok {
			return uint32(ws.ExitStatus())
		}
		return 1
	}
	return 1
}

func parseStringPayload(b []byte) (string, bool) {
	if len(b) < 4 {
		return "", false
	}
	n := int(binary.BigEndian.Uint32(b[:4]))
	if n < 0 || 4+n > len(b) {
		return "", false
	}
	return string(b[4 : 4+n]), true
}

func parseEnvPayload(b []byte) (string, string, bool) {
	k, ok := parseStringPayload(b)
	if !ok {
		return "", "", false
	}
	off := 4 + len(k)
	if off+4 > len(b) {
		return "", "", false
	}
	v, ok := parseStringPayload(b[off:])
	return k, v, ok
}

func parsePTYPayload(b []byte) (string, uint32, uint32, bool) {
	term, ok := parseStringPayload(b)
	if !ok {
		return "", 0, 0, false
	}
	off := 4 + len(term)
	if off+8 > len(b) {
		return "", 0, 0, false
	}
	cols := binary.BigEndian.Uint32(b[off : off+4])
	rows := binary.BigEndian.Uint32(b[off+4 : off+8])
	return term, cols, rows, true
}

func parseWindowChangePayload(b []byte) (uint32, uint32, bool) {
	if len(b) < 8 {
		return 0, 0, false
	}
	return binary.BigEndian.Uint32(b[:4]), binary.BigEndian.Uint32(b[4:8]), true
}

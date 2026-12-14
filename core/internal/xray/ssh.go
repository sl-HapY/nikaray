package xray

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/armanlife/arman-vpn-client/core/internal/egress"
)

type sshTunnel struct {
	profile Profile
	mu      sync.Mutex
	client  *ssh.Client
	closed  bool
}

func startSSHEngine(profile Profile) (*sshTunnel, error) {
	if strings.TrimSpace(profile.Address) == "" || profile.Port <= 0 || profile.Port > 65535 {
		return nil, fmt.Errorf("ssh profile %q missing valid address/port", profile.Name)
	}
	if strings.TrimSpace(profile.Username) == "" {
		return nil, fmt.Errorf("ssh profile %q missing username", profile.Name)
	}
	t := &sshTunnel{profile: profile}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if _, err := t.ensureClient(ctx); err != nil {
		return nil, err
	}
	return t, nil
}

func (t *sshTunnel) authMethods() ([]ssh.AuthMethod, error) {
	var auth []ssh.AuthMethod
	secret := t.profile.Password
	if strings.Contains(secret, "-----BEGIN ") {
		signer, err := ssh.ParsePrivateKey([]byte(secret))
		if err != nil {
			return nil, fmt.Errorf("invalid ssh private key: %w", err)
		}
		auth = append(auth, ssh.PublicKeys(signer))
	} else if secret != "" {
		auth = append(auth, ssh.Password(secret))
		auth = append(auth, ssh.KeyboardInteractive(func(_, _ string, questions []string, _ []bool) ([]string, error) {
			answers := make([]string, len(questions))
			for i := range answers {
				answers[i] = secret
			}
			return answers, nil
		}))
	}
	if len(auth) == 0 {
		return nil, errors.New("ssh profile missing password or private key")
	}
	return auth, nil
}

func (t *sshTunnel) connect(ctx context.Context) (*ssh.Client, error) {
	auth, err := t.authMethods()
	if err != nil {
		return nil, err
	}
	addr := net.JoinHostPort(t.profile.Address, strconv.Itoa(t.profile.Port))
	dialer := &net.Dialer{
		Timeout: 12 * time.Second,
		Control: egress.Control,
	}
	rawConn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("dialing ssh %s: %w", addr, err)
	}
	cfg := &ssh.ClientConfig{
		User:            t.profile.Username,
		Auth:            auth,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         12 * time.Second,
	}
	c, chans, reqs, err := ssh.NewClientConn(rawConn, addr, cfg)
	if err != nil {
		_ = rawConn.Close()
		return nil, fmt.Errorf("ssh handshake %s: %w", addr, err)
	}
	return ssh.NewClient(c, chans, reqs), nil
}

func (t *sshTunnel) ensureClient(ctx context.Context) (*ssh.Client, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return nil, errors.New("ssh tunnel closed")
	}
	if t.client != nil {
		return t.client, nil
	}
	c, err := t.connect(ctx)
	if err != nil {
		return nil, err
	}
	t.client = c
	return c, nil
}

func (t *sshTunnel) dialContext(ctx context.Context, network, authority string) (net.Conn, error) {
	if strings.HasPrefix(strings.ToLower(network), "udp") {
		return nil, errors.New("ssh does not support udp")
	}
	c, err := t.ensureClient(ctx)
	if err != nil {
		return nil, err
	}
	conn, err := c.DialContext(ctx, "tcp", authority)
	if err == nil {
		return conn, nil
	}
	// Reconnect once if the SSH session dropped.
	t.mu.Lock()
	if t.client == c {
		_ = c.Close()
		t.client = nil
	}
	t.mu.Unlock()

	c2, err2 := t.ensureClient(ctx)
	if err2 != nil {
		return nil, err
	}
	return c2.DialContext(ctx, "tcp", authority)
}

func (t *sshTunnel) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.closed = true
	if t.client != nil {
		err := t.client.Close()
		t.client = nil
		return err
	}
	return nil
}

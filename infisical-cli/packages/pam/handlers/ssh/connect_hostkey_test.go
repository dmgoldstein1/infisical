package ssh

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net"
	"testing"

	"golang.org/x/crypto/ssh"
)

// Pins the CodeQL go/insecure-hostkeycallback disposition for
// connectToTargetServer: the PAM SSH proxy dials operator-configured targets
// for which no known_hosts registry exists (see the TODO at the callback),
// so an ephemeral test-server key must connect. A strict callback breaks
// every proxied SSH login. This test FAILS under that change, documenting the
// keep.
func startEphemeralSSHServer(t *testing.T) string {
	t.Helper()

	_, hostKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(hostKey)
	if err != nil {
		t.Fatal(err)
	}
	config := &ssh.ServerConfig{
		PasswordCallback: func(ssh.ConnMetadata, []byte) (*ssh.Permissions, error) { return nil, nil },
	}
	config.AddHostKey(signer)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			_, chans, reqs, err := ssh.NewServerConn(conn, config)
			if err != nil {
				_ = conn.Close()
				continue
			}
			go ssh.DiscardRequests(reqs)
			go func() {
				for ch := range chans {
					_ = ch.Reject(ssh.UnknownChannelType, "no channels in this test")
				}
			}()
		}
	}()

	return listener.Addr().String()
}

func TestConnectToTargetServerAcceptsOperatorConfiguredHost(t *testing.T) {
	target := startEphemeralSSHServer(t)

	p := &SSHProxy{config: SSHProxyConfig{
		SessionID:      "test-session",
		TargetAddr:     target,
		AuthMethod:     "password",
		InjectUsername: "operator",
		InjectPassword: "operator-password",
	}}

	client, err := p.connectToTargetServer()
	if err != nil {
		t.Fatalf("connectToTargetServer with ephemeral host key: %v", err)
	}
	_ = client.Close()
}

func TestResolveHostKeyCallbackPinsWhenConfigured(t *testing.T) {
	_, hostKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(hostKey)
	if err != nil {
		t.Fatal(err)
	}
	pub := signer.PublicKey()

	_, otherKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	otherSigner, err := ssh.NewSignerFromKey(otherKey)
	if err != nil {
		t.Fatal(err)
	}

	p := &SSHProxy{config: SSHProxyConfig{SessionID: "s", TargetAddr: "h:22"}}
	cb, err := p.resolveHostKeyCallback()
	if err != nil {
		t.Fatal(err)
	}
	if err := cb("h:22", nil, otherSigner.PublicKey()); err != nil {
		t.Fatalf("default callback must accept operator-configured host: %v", err)
	}

	p.config.ExpectedHostKey = string(bytes.TrimSpace(ssh.MarshalAuthorizedKey(pub)))
	cb, err = p.resolveHostKeyCallback()
	if err != nil {
		t.Fatal(err)
	}
	if err := cb("h:22", nil, pub); err != nil {
		t.Fatalf("pinned callback must accept the pinned key: %v", err)
	}
	if err := cb("h:22", nil, otherSigner.PublicKey()); err == nil {
		t.Fatal("pinned callback must reject a different key")
	}

	sum := sha256.Sum256(pub.Marshal())
	p.config.ExpectedHostKey = base64.StdEncoding.EncodeToString(sum[:])
	cb, err = p.resolveHostKeyCallback()
	if err != nil {
		t.Fatal(err)
	}
	if err := cb("h:22", nil, pub); err != nil {
		t.Fatalf("fingerprint callback must accept the pinned key: %v", err)
	}
	if err := cb("h:22", nil, otherSigner.PublicKey()); err == nil {
		t.Fatal("fingerprint callback must reject a different key")
	}

	p.config.ExpectedHostKey = "not-a-key"
	if _, err := p.resolveHostKeyCallback(); err == nil {
		t.Fatal("garbage ExpectedHostKey must be reported")
	}
}

package api

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/url"
	"syscall"
	"testing"

	"github.com/blackdark/spesen/internal/app"
)

func TestA38ConnectionTest(t *testing.T) {
	s := newServer(t)
	admin, bob := s.client(t), s.client(t)
	admin.do("POST", "/api/setup", map[string]any{"token": "setup-token", "username": "admin", "name": "Admin", "password": "correct horse battery"}, nil)
	admin.do("POST", "/api/admin/users", map[string]any{"username": "bob", "name": "Bob", "password": "bobs secret pw"}, nil)
	bob.do("POST", "/api/login", map[string]any{"username": "bob", "password": "bobs secret pw"}, nil)

	const test = "/api/admin/connections/reader/test"
	if st := admin.do("POST", test, nil, nil); st != 422 {
		t.Errorf("service that is not configured: %d", st)
	}
	var answer error
	s.app.ConnectionTests[app.ServiceReader] = func(ctx context.Context) error {
		if _, ok := ctx.Deadline(); !ok {
			t.Error("the test has no time limit")
		}
		return answer
	}
	for path, method := range map[string]string{"/api/admin/connections": "GET", test: "POST"} {
		if st := bob.do(method, path, nil, nil); st != 403 {
			t.Errorf("%s %s without admin role: %d", method, path, st)
		}
		if st := s.client(t).do(method, path, nil, nil); st != 401 {
			t.Errorf("%s %s without login: %d", method, path, st)
		}
	}
	var services []string
	if admin.do("GET", "/api/admin/connections", nil, &services); len(services) != 1 || services[0] != "reader" {
		t.Errorf("services = %q", services)
	}
	for _, c := range []struct {
		name string
		err  error
		want string
	}{
		{"success", nil, ""},
		{"refused", errors.New("api: status 401"), "api: status 401"},
		{"nobody listens", &url.Error{Op: "Post", URL: "https://user:secret@example.com", Err: &net.OpError{Op: "dial", Err: syscall.ECONNREFUSED}}, "connection refused"},
		{"unknown host", fmt.Errorf("api: %w", &net.DNSError{Err: "no such host", Name: "example.com"}), "host name not found"},
		{"wrong certificate", &url.Error{Op: "Propfind", URL: "https://example.com", Err: &tls.CertificateVerificationError{Err: x509.HostnameError{Certificate: &x509.Certificate{}, Host: "example.com"}}}, "invalid TLS certificate"},
		{"other request error", &url.Error{Op: "Get", URL: "https://example.com", Err: errors.New("bad redirect to https://example.com")}, "connection failed"},
		{"no answer", context.DeadlineExceeded, "timeout"},
	} {
		t.Run(c.name, func(t *testing.T) {
			answer = c.err
			var got app.ConnectionResult
			if st := admin.do("POST", test, nil, &got); st != 200 || got.Error != c.want {
				t.Errorf("%d %+v, want %q", st, got, c.want)
			}
		})
	}
}

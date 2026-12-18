package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type bearer string

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+string(b))
	return http.DefaultTransport.RoundTrip(r)
}

// agent connects an MCP client with the given token.
func (s *testServer) agent(t *testing.T, token string) (*mcp.ClientSession, error) {
	t.Helper()
	c := mcp.NewClient(&mcp.Implementation{Name: "test-agent", Version: "1"}, nil)
	transport := &mcp.StreamableClientTransport{Endpoint: s.URL + "/mcp", HTTPClient: &http.Client{Transport: bearer(token)}}
	sess, err := c.Connect(context.Background(), transport, nil)
	if err == nil {
		t.Cleanup(func() { sess.Close() })
	}
	return sess, err
}

// call runs a tool and returns its text, failing the test on a protocol error.
func call(t *testing.T, sess *mcp.ClientSession, name string, args map[string]any) (string, bool) {
	t.Helper()
	res, err := sess.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if len(res.Content) == 0 {
		t.Fatalf("%s: no content", name)
	}
	if img, ok := res.Content[0].(*mcp.ImageContent); ok {
		return img.MIMEType, res.IsError
	}
	return res.Content[0].(*mcp.TextContent).Text, res.IsError
}

func (c *client) token(name string) string {
	c.t.Helper()
	var tok struct {
		ID    int64  `json:"id"`
		Token string `json:"token"`
	}
	if st := c.do("POST", "/api/me/tokens", map[string]any{"name": name}, &tok); st != 201 {
		c.t.Fatalf("create token: %d", st)
	}
	return tok.Token
}

// TestMCPAgentAccess covers the MCP endpoint: tokens authenticate only
// there, tools see only their user's data, an upload lands in the inbox,
// and a revoked token stops working at once.
func TestMCPAgentAccess(t *testing.T) {
	s := newServer(t)
	admin := s.client(t)
	admin.do("POST", "/api/setup", map[string]any{"token": "setup-token", "username": "admin", "name": "Admin", "password": "correct horse battery"}, nil)
	admin.do("POST", "/api/admin/users", map[string]any{"username": "bob", "name": "Bob", "password": "bobs secret pw"}, nil)
	bob := s.client(t)
	bob.do("POST", "/api/login", map[string]any{"username": "bob", "password": "bobs secret pw"}, nil)
	_, _, adminReceipt, _ := seed(t, admin, 1)

	for _, token := range []string{"", "spesen_wrong"} {
		if _, err := s.agent(t, token); err == nil {
			t.Errorf("token %q connected", token)
		}
	}
	adminToken := admin.token("Claude")
	req, _ := http.NewRequest("GET", s.URL+"/api/me", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	if resp, err := http.DefaultClient.Do(req); err != nil || resp.StatusCode != 401 {
		t.Fatalf("token on /api: %v %v", resp.StatusCode, err)
	}

	sess, err := s.agent(t, adminToken)
	if err != nil {
		t.Fatal(err)
	}
	tools, err := sess.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range tools.Tools {
		names = append(names, tool.Name)
		if wantReadOnly := tool.Name != "upload_receipt"; tool.Annotations.ReadOnlyHint != wantReadOnly {
			t.Errorf("%s: readOnly = %v", tool.Name, tool.Annotations.ReadOnlyHint)
		}
	}
	slices.Sort(names)
	want := []string{"get_claim", "get_overview", "get_receipt", "get_receipt_image", "get_trip", "list_claims", "list_outlays", "list_receipts", "list_trips", "upload_receipt"}
	if !slices.Equal(names, want) {
		t.Fatalf("tools = %v", names)
	}

	if text, isErr := call(t, sess, "get_overview", nil); isErr || !strings.Contains(text, `"inboxReceipts":0`) {
		t.Errorf("overview: %s", text)
	}
	text, isErr := call(t, sess, "upload_receipt", map[string]any{"filename": "taxi.png", "content": base64.StdEncoding.EncodeToString(receiptPNG(7)), "note": "Taxi"})
	var uploaded struct {
		ID     int64  `json:"id"`
		Status string `json:"status"`
	}
	if isErr || json.Unmarshal([]byte(text), &uploaded) != nil || uploaded.Status != "inbox" {
		t.Fatalf("upload: %s", text)
	}
	if text, _ := call(t, sess, "list_receipts", map[string]any{"status": "inbox"}); !strings.Contains(text, `"filename":"taxi.png"`) {
		t.Errorf("inbox: %s", text)
	}
	if mime, isErr := call(t, sess, "get_receipt_image", map[string]any{"id": adminReceipt}); isErr || mime != "image/png" {
		t.Errorf("image: %s", mime)
	}
	if text, isErr := call(t, sess, "upload_receipt", map[string]any{"filename": "x.png", "content": "not base64!"}); !isErr || !strings.Contains(text, "upload.base64") {
		t.Errorf("bad base64: %s", text)
	}
	// The note limit counts characters, not bytes, like the web upload.
	file := base64.StdEncoding.EncodeToString(receiptPNG(8))
	if text, isErr := call(t, sess, "upload_receipt", map[string]any{"filename": "long.png", "content": file, "note": strings.Repeat("ü", 501)}); !isErr || !strings.Contains(text, "upload.note_too_long") {
		t.Errorf("501-character note: %s", text)
	}
	if text, isErr := call(t, sess, "upload_receipt", map[string]any{"filename": "long.png", "content": file, "note": strings.Repeat("ü", 500)}); isErr {
		t.Errorf("500-character note: %s", text)
	}
	if text, isErr := call(t, sess, "upload_receipt", map[string]any{"filename": "x.txt", "content": base64.StdEncoding.EncodeToString([]byte("hello"))}); !isErr || !strings.Contains(text, "upload.unsupported") {
		t.Errorf("unsupported file: %s", text)
	}

	bobSess, err := s.agent(t, bob.token("Agent"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range []string{"get_receipt", "get_receipt_image", "get_claim", "get_trip"} {
		if text, isErr := call(t, bobSess, tool, map[string]any{"id": adminReceipt}); !isErr || !strings.Contains(text, `"code":"not_found"`) {
			t.Errorf("bob %s of admin's ID: %s", tool, text)
		}
	}
	if text, _ := call(t, bobSess, "list_receipts", nil); text != "[]" {
		t.Errorf("bob sees receipts: %s", text)
	}

	var list []struct {
		ID         int64  `json:"id"`
		LastUsedAt string `json:"lastUsedAt"`
	}
	admin.do("GET", "/api/me/tokens", nil, &list)
	if len(list) != 1 || list[0].LastUsedAt == "" {
		t.Fatalf("tokens = %+v", list)
	}
	if st := admin.do("DELETE", fmt.Sprintf("/api/me/tokens/%d", list[0].ID), nil, nil); st != 204 {
		t.Fatalf("delete: %d", st)
	}
	if _, err := s.agent(t, adminToken); err == nil {
		t.Error("revoked token still connects")
	}
}

// TestMCPRejectsBrowserCrossOrigin keeps web pages from driving the
// endpoint with a token they got hold of.
func TestMCPRejectsBrowserCrossOrigin(t *testing.T) {
	s := newServer(t)
	req, _ := http.NewRequest("POST", s.URL+"/mcp", bytes.NewReader([]byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://evil.example")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Fatalf("cross-site POST: %d", resp.StatusCode)
	}
}

// TestMCPOlderClientGetsJSON keeps clients on the 2025-11-25 revision
// working, without sessions, and answers with JSON instead of a stream.
func TestMCPOlderClientGetsJSON(t *testing.T) {
	s := newServer(t)
	admin := s.client(t)
	admin.do("POST", "/api/setup", map[string]any{"token": "setup-token", "username": "admin", "name": "Admin", "password": "correct horse battery"}, nil)
	initialize := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"old","version":"1"}}}`
	req, _ := http.NewRequest("POST", s.URL+"/mcp", strings.NewReader(initialize))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+admin.token("old client"))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out struct {
		Result struct {
			ProtocolVersion string `json:"protocolVersion"`
			Instructions    string `json:"instructions"`
		} `json:"result"`
	}
	if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
		t.Fatalf("status %d, content type %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	if resp.Header.Get("Mcp-Session-Id") != "" {
		t.Error("stateless server opened a session")
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || out.Result.ProtocolVersion != "2025-11-25" || out.Result.Instructions == "" {
		t.Fatalf("initialize: %+v, %v", out, err)
	}
}

// TestMCPBehindLocalProxy keeps a reverse proxy on the same host working:
// it connects to the loopback address with the public host name.
func TestMCPBehindLocalProxy(t *testing.T) {
	s := newServer(t)
	admin := s.client(t)
	admin.do("POST", "/api/setup", map[string]any{"token": "setup-token", "username": "admin", "name": "Admin", "password": "correct horse battery"}, nil)
	req, _ := http.NewRequest("POST", s.URL+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"old","version":"1"}}}`))
	req.Host = "spesen.example.com"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+admin.token("proxy"))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

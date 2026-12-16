package folderimport

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/webdav"

	"github.com/blackdark/spesen/internal/app"
	"github.com/blackdark/spesen/internal/db"
	"github.com/blackdark/spesen/internal/export"
)

const maxBytes = 1 << 20

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// newApp starts the app with an administrator "admin" and a user "max".
func newApp(t *testing.T) (a *app.App, admin, max *app.User) {
	t.Helper()
	typst := os.Getenv("SPESEN_TYPST")
	if typst == "" {
		var err error
		if typst, err = exec.LookPath("typst"); err != nil {
			t.Skip("typst not installed; set SPESEN_TYPST")
		}
	}
	ctx, dir := context.Background(), t.TempDir()
	conn := must(db.Open(ctx, filepath.Join(dir, "t.db")))
	t.Cleanup(func() { conn.Close() })
	fonts := filepath.Join(dir, "fonts")
	if err := export.ExtractFonts(fonts); err != nil {
		t.Fatal(err)
	}
	a = must(app.New(ctx, conn, app.Config{DataDir: filepath.Join(dir, "data"), Typst: typst, FontDir: fonts, MaxUploadBytes: maxBytes, MaxPixels: 40e6, MaxPDFPages: 50}, quiet))
	admin = must(a.Setup(ctx, "t", "t", "admin", "Admin", "correct horse battery"))
	max = must(a.CreateUser(ctx, admin, "max", "Max", "correct horse battery", false))
	return a, admin, max
}

// server is a WebDAV server with the folder /Belege and basic auth.
type server struct {
	t        *testing.T
	fs       webdav.FileSystem
	url      string
	denyMove bool
}

func newServer(t *testing.T) *server {
	t.Helper()
	s := &server{t: t, fs: webdav.NewMemFS()}
	if err := s.fs.Mkdir(context.Background(), "/Belege", 0o755); err != nil {
		t.Fatal(err)
	}
	h := &webdav.Handler{Prefix: "/dav", FileSystem: s.fs, LockSystem: webdav.NewMemLS()}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, ok := r.BasicAuth(); !ok || u != "max" || p != "secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if s.denyMove && r.Method == "MOVE" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		h.ServeHTTP(w, r)
	}))
	t.Cleanup(ts.Close)
	s.url = ts.URL + "/dav/Belege"
	return s
}

func (s *server) put(name string, data []byte) {
	s.t.Helper()
	f := must(s.fs.OpenFile(context.Background(), "/Belege/"+name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644))
	defer f.Close()
	must(f.Write(data))
}

func (s *server) names(dir string) []string {
	f, err := s.fs.OpenFile(context.Background(), dir, os.O_RDONLY, 0)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []string
	for _, fi := range must(f.Readdir(-1)) {
		out = append(out, fi.Name())
	}
	slices.Sort(out)
	return out
}

func receiptPNG(n uint8) []byte {
	img := image.NewGray(image.Rect(0, 0, 60, 90))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	img.SetGray(int(n), 10, color.Gray{})
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		panic(err)
	}
	return b.Bytes()
}

func watch(t *testing.T, a *app.App, url, password string) *Watcher {
	t.Helper()
	return must(New(Config{URL: url, Username: "max", Password: password, Account: "Max", MaxBytes: maxBytes}, a, quiet))
}

func inboxOf(a *app.App, u *app.User) []string {
	var out []string
	for _, r := range must(a.ListReceipts(context.Background(), u, "inbox")) {
		out = append(out, r.Filename)
	}
	slices.Sort(out)
	return out
}

func equal(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s = %q, want %q", what, got, want)
	}
}

func TestA32FolderImport(t *testing.T) {
	a, admin, max := newApp(t)
	s := newServer(t)
	s.put("bon März 1.PNG", receiptPNG(1))
	s.put("kaputt.pdf", []byte("no pdf"))
	s.put("riesig.png", bytes.Repeat(receiptPNG(2), maxBytes/50))
	s.put("notiz.txt", []byte("keep me"))
	w := watch(t, a, s.url, "secret")

	if err := w.poll(context.Background(), time.Now()); err != nil {
		t.Fatal(err)
	}
	equal(t, "inbox before the files settled", inboxOf(a, max))

	now := time.Now().Add(2 * time.Minute)
	if err := w.poll(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	stamp := now.Format("20060102-150405") + "-"
	equal(t, "inbox", inboxOf(a, max), "bon März 1.PNG")
	equal(t, "folder", s.names("/Belege"), "Fehlgeschlagen", "Verarbeitet", "notiz.txt")
	equal(t, "processed", s.names("/Belege/Verarbeitet"), stamp+"bon März 1.PNG")
	equal(t, "failed", s.names("/Belege/Fehlgeschlagen"), stamp+"kaputt.pdf", stamp+"riesig.png")

	folders := a.WatchedFolders(max)
	if len(folders) != 1 || folders[0].Name != "Belege" || folders[0].Error != "" {
		t.Fatalf("folders = %+v", folders)
	}
	reasons := map[string]string{}
	for _, r := range folders[0].Rejected {
		reasons[r.Filename] = r.Reason.Code
	}
	if len(reasons) != 2 || reasons["kaputt.pdf"] != "upload.unsupported" || reasons["riesig.png"] != "upload.too_large" {
		t.Errorf("rejected = %v", reasons)
	}
	if n := len(a.WatchedFolders(admin)) + len(inboxOf(a, admin)); n != 0 {
		t.Error("another user sees the folder or its receipts")
	}

	if err := w.poll(context.Background(), now.Add(rejectedShownFor+time.Minute)); err != nil {
		t.Fatal(err)
	}
	if n := len(a.WatchedFolders(max)[0].Rejected); n != 0 {
		t.Errorf("%d old rejections are still shown", n)
	}
}

func TestA38CheckImportsNothing(t *testing.T) {
	a, admin, max := newApp(t)
	s := newServer(t)
	s.put("bon.png", receiptPNG(1))
	ctx := context.Background()

	if err := watch(t, a, s.url, "secret").Check(ctx); err != nil {
		t.Error(err)
	}
	equal(t, "inbox", inboxOf(a, max))
	equal(t, "folder", s.names("/Belege"), "bon.png")
	if err := watch(t, a, s.url, "wrong").Check(ctx); err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("wrong password: %v", err)
	}
	if err := a.SetActive(ctx, admin, max.ID, false, "left"); err != nil {
		t.Fatal(err)
	}
	if err := watch(t, a, s.url, "secret").Check(ctx); err == nil || !strings.Contains(err.Error(), `account "Max"`) {
		t.Errorf("deactivated account: %v", err)
	}
}

func TestA32FailedMoveDoesNotImportTwice(t *testing.T) {
	a, _, max := newApp(t)
	s := newServer(t)
	s.put("bon.png", receiptPNG(1))
	s.denyMove = true
	w := watch(t, a, s.url, "secret")
	now := time.Now().Add(2 * time.Minute)

	if err := w.poll(context.Background(), now); err == nil || !strings.Contains(err.Error(), "bon.png: MOVE: 403") {
		t.Fatalf("err = %v", err)
	}
	if got := a.WatchedFolders(max)[0].Error; !strings.Contains(got, "bon.png") {
		t.Errorf("shown error = %q", got)
	}
	receipts := must(a.ListReceipts(context.Background(), max, "inbox"))

	// After a restart the watcher knows nothing about the file.
	_ = watch(t, a, s.url, "secret").poll(context.Background(), now)
	equal(t, "inbox after a restart", inboxOf(a, max), "bon.png")

	// A receipt the user deleted does not come back.
	if err := a.DeleteInboxReceipt(context.Background(), max, receipts[0].ID); err != nil {
		t.Fatal(err)
	}
	s.denyMove = false
	if err := w.poll(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	equal(t, "inbox after deleting", inboxOf(a, max))
	equal(t, "folder", s.names("/Belege"), "Verarbeitet")
}

func TestA32FilesStayWhenImportIsImpossible(t *testing.T) {
	a, admin, max := newApp(t)
	s := newServer(t)
	s.put("bon.png", receiptPNG(1))
	now := time.Now().Add(2 * time.Minute)

	if err := watch(t, a, s.url, "wrong").poll(context.Background(), now); err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("wrong password: %v", err)
	}
	if got := a.WatchedFolders(max); len(got) != 1 || got[0].Error == "" {
		t.Errorf("the user is not told: %+v", got)
	}
	if err := a.SetActive(context.Background(), admin, max.ID, false, "left"); err != nil {
		t.Fatal(err)
	}
	if err := watch(t, a, s.url, "secret").poll(context.Background(), now); err == nil || !strings.Contains(err.Error(), `account "Max"`) {
		t.Errorf("deactivated account: %v", err)
	}
	equal(t, "folder", s.names("/Belege"), "bon.png")
}

// TestA32ServerWithoutFileProperties follows Bitrix24: the folder itself is
// listed without a trailing slash, files have neither size nor date, and
// unknown clients get the portal page instead of the file.
func TestA32ServerWithoutFileProperties(t *testing.T) {
	a, _, max := newApp(t)
	const base = "/user/1/disk/path/Belege"
	portalPage := true
	var moves []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "PROPFIND":
			const ok, missing = `<d:status>HTTP/1.1 200 OK</d:status></d:propstat>`, `<d:propstat><d:prop><d:getcontentlength/></d:prop><d:status>HTTP/1.1 404 Not Found</d:status></d:propstat>`
			const folder, file = `<d:propstat><d:prop><d:resourcetype><d:collection/></d:resourcetype></d:prop>` + ok + missing, `<d:propstat><d:prop><d:resourcetype/></d:prop>` + ok + missing
			w.WriteHeader(http.StatusMultiStatus)
			io.WriteString(w, `<?xml version="1.0"?><d:multistatus xmlns:d="DAV:">`+
				`<d:response><d:href>http://internal`+base+`</d:href>`+folder+`</d:response>`+
				`<d:response><d:href>`+base+`/Verarbeitet</d:href>`+folder+`</d:response>`+
				`<d:response><d:href>http://internal`+base+`/Bon%20M%C3%A4rz.png</d:href>`+file+`</d:response>`+
				`<d:response><d:href>`+base+`-alt/fremd.png</d:href>`+file+`</d:response></d:multistatus>`)
		case http.MethodGet:
			if r.URL.Path != base+"/Bon März.png" {
				t.Errorf("GET %s", r.URL.Path)
			}
			if portalPage || !strings.Contains(r.UserAgent(), "Microsoft-WebDAV-MiniRedir") {
				w.Header().Set("Content-Type", "text/html")
				io.WriteString(w, "<html>Feed</html>")
				return
			}
			w.Write(receiptPNG(1))
		case "MKCOL":
			w.WriteHeader(http.StatusMethodNotAllowed)
		case "MOVE":
			moves = append(moves, r.Header.Get("Destination"))
			w.WriteHeader(http.StatusCreated)
		}
	}))
	defer ts.Close()
	w := watch(t, a, ts.URL+base, "secret")
	now := time.Date(2026, 10, 24, 17, 30, 0, 0, time.UTC)
	poll := func(at time.Time) error { return w.poll(context.Background(), at) }

	if err := poll(now.Add(-2 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	equal(t, "inbox after the first sighting", inboxOf(a, max))
	if err := poll(now); err == nil || !strings.Contains(err.Error(), "web page") {
		t.Errorf("portal page: %v", err)
	}
	equal(t, "moves", moves)
	portalPage = false
	if err := poll(now); err != nil {
		t.Fatal(err)
	}
	equal(t, "inbox", inboxOf(a, max), "Bon März.png")
	equal(t, "moves", moves, ts.URL+base+"/Verarbeitet/20261024-173000-Bon%20M%C3%A4rz.png")
}

func TestUndatedFileSettlesOnceItStopsGrowing(t *testing.T) {
	w := must(New(Config{}, nil, quiet))
	start := time.Now()
	for _, c := range []struct {
		after time.Duration
		size  int64
		want  bool
	}{{0, 10, false}, {30 * time.Second, 10, false}, {2 * time.Minute, 20, false}, {3 * time.Minute, 20, true}} {
		if got := w.settled(entry{href: "x", size: c.size}, start.Add(c.after)); got != c.want {
			t.Errorf("after %s: settled = %v", c.after, got)
		}
	}
}

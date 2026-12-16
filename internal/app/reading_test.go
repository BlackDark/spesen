package app

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"testing"
	"time"
)

type fileRead struct {
	mime string
	data []byte
}

// fakeReader hands each file to the test and answers with what it sends back.
type fakeReader struct {
	files   chan fileRead
	answers chan any // *Suggestion or error
}

func newFakeReader() *fakeReader {
	return &fakeReader{files: make(chan fileRead), answers: make(chan any)}
}

func (r *fakeReader) Label() string { return "fake" }

func (r *fakeReader) Ping(context.Context) error { return nil }

func (r *fakeReader) Read(ctx context.Context, mime string, data []byte) (*Suggestion, error) {
	select {
	case r.files <- fileRead{mime, data}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	select {
	case a := <-r.answers:
		if err, ok := a.(error); ok {
			return nil, err
		}
		return a.(*Suggestion), nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (r *fakeReader) next(t *testing.T) fileRead {
	t.Helper()
	select {
	case f := <-r.files:
		return f
	case <-time.After(20 * time.Second):
		t.Fatal("no receipt was sent to the reader")
		return fileRead{}
	}
}

// startReading runs the worker until the returned function stops it.
func startReading(t *testing.T, a *App) func() {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		a.RunReading(ctx)
	}()
	stop := func() { cancel(); <-done }
	t.Cleanup(stop)
	return stop
}

func waitForReading(t *testing.T, a *App, u *User, id int64, state string) *Receipt {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for {
		r := must(a.GetReceipt(context.Background(), u, id))
		if r.Reading == state {
			return r
		}
		if time.Now().After(deadline) {
			t.Fatalf("reading = %q, want %q", r.Reading, state)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestA31ReadingSuggestsValues(t *testing.T) {
	a := newTestApp(t)
	reader := newFakeReader()
	a.Cfg.Reader = reader
	u := newUser(t, a)
	ctx := context.Background()
	startReading(t, a)

	photo := must(a.Upload(ctx, u, "taxi.png", syntheticReceipt(1), ""))
	if photo.Reading != "pending" {
		t.Fatalf("reading after upload = %q", photo.Reading)
	}
	sent := reader.next(t)
	if _, err := jpeg.Decode(bytes.NewReader(sent.data)); err != nil || sent.mime != "image/jpeg" {
		t.Errorf("sent %s, %v; want a re-encoded JPEG", sent.mime, err)
	}
	reader.answers <- &Suggestion{Supplier: "Taxi Nord", Currency: "EUR", GrossMinor: 2350, Uncertain: []string{"date"}}
	read := waitForReading(t, a, u, photo.ID, "done")
	if s := read.Suggestion; s == nil || s.Supplier != "Taxi Nord" || s.GrossMinor != 2350 || len(s.Uncertain) != 1 {
		t.Errorf("suggestion = %+v", s)
	}
	if read.Status != "inbox" || len(read.Expenses) != 0 {
		t.Errorf("reading confirmed or assigned the receipt: %+v", read)
	}
	if _, err := a.ReadReceipt(ctx, u, photo.ID); code(err) != "reading.not_possible" {
		t.Errorf("second reading: %v", err)
	}

	pdf := typstPDF(t, 2)
	invoice := must(a.Upload(ctx, u, "invoice.pdf", pdf, ""))
	if sent := reader.next(t); sent.mime != "application/pdf" || !bytes.Equal(sent.data, pdf) {
		t.Errorf("PDF was sent as %s, %d bytes", sent.mime, len(sent.data))
	}
	reader.answers <- errors.New("api: status 500")
	if r := waitForReading(t, a, u, invoice.ID, "failed"); r.Suggestion != nil {
		t.Errorf("failed reading has a suggestion: %+v", r.Suggestion)
	}

	must(a.ReadReceipt(ctx, u, invoice.ID))
	reader.next(t)
	must(a.ReadReceipt(ctx, u, invoice.ID)) // repeated request while it is read
	reader.answers <- &Suggestion{Supplier: "Hotel Beispiel"}
	waitForReading(t, a, u, invoice.ID, "done")
}

func TestA31ReadingSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	a := openTestApp(t, dir, nil)
	interrupted := newFakeReader()
	a.Cfg.Reader = interrupted
	u := newUser(t, a)
	ctx := context.Background()
	stop := startReading(t, a)
	r := must(a.Upload(ctx, u, "taxi.png", syntheticReceipt(1), ""))
	interrupted.next(t)
	stop()

	restarted := openTestApp(t, dir, nil)
	if got := must(restarted.GetReceipt(ctx, u, r.ID)); got.Reading != "" {
		t.Errorf("without a reader the receipt still waits: %q", got.Reading)
	}
	reader := newFakeReader()
	restarted.Cfg.Reader = reader
	startReading(t, restarted)
	reader.next(t)
	reader.answers <- &Suggestion{Supplier: "Taxi Nord"}
	waitForReading(t, restarted, u, r.ID, "done")
}

// TestReadingIgnoresReusedID deletes a receipt while it is read. SQLite gives
// its id to the next upload, which must not get the old receipt's values.
func TestReadingIgnoresReusedID(t *testing.T) {
	a := newTestApp(t)
	reader := newFakeReader()
	a.Cfg.Reader = reader
	u := newUser(t, a)
	ctx := context.Background()
	startReading(t, a)
	deleted := must(a.Upload(ctx, u, "old.png", syntheticReceipt(1), ""))
	reader.next(t)
	if err := a.DeleteInboxReceipt(ctx, u, deleted.ID); err != nil {
		t.Fatal(err)
	}
	next := must(a.Upload(ctx, u, "new.png", syntheticReceipt(2), ""))
	if next.ID != deleted.ID {
		t.Fatalf("id %d was not reused", deleted.ID)
	}
	reader.answers <- &Suggestion{Supplier: "Old"}
	reader.next(t)
	reader.answers <- &Suggestion{Supplier: "New"}
	if r := waitForReading(t, a, u, next.ID, "done"); r.Suggestion.Supplier != "New" {
		t.Errorf("supplier = %q", r.Suggestion.Supplier)
	}
}

func TestReadingOff(t *testing.T) {
	a := newTestApp(t)
	u := newUser(t, a)
	ctx := context.Background()
	r := must(a.Upload(ctx, u, "taxi.png", syntheticReceipt(1), ""))
	if r.Reading != "" {
		t.Errorf("reading = %q", r.Reading)
	}
	if _, err := a.ReadReceipt(ctx, u, r.ID); code(err) != "reading.off" {
		t.Errorf("error = %v", err)
	}
	a.Cfg.Reader = newFakeReader()
	if r := must(a.ReadReceipt(ctx, u, r.ID)); r.Reading != "pending" {
		t.Errorf("receipt uploaded before reading was on: %q", r.Reading)
	}
}

func TestReadingImageFitsProviderLimits(t *testing.T) {
	a := newTestApp(t)
	long := image.NewRGBA(image.Rect(0, 0, 100, 1500))
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, long, nil); err != nil {
		t.Fatal(err)
	}
	sent := must(a.readingImage(context.Background(), "image/jpeg", buf.Bytes()))
	size := must(jpeg.DecodeConfig(bytes.NewReader(sent)))
	if size.Height > readingMaxPixels || size.Height < readingMaxPixels*9/10 {
		t.Errorf("sent %d×%d", size.Width, size.Height)
	}
}

package app

import (
	"context"
	"net/url"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestA39ImportLog(t *testing.T) {
	a := newTestApp(t)
	reader := newFakeReader()
	a.Cfg.Reader = reader
	u := newUser(t, a)
	ctx := context.Background()
	startReading(t, a)

	// latest checks the number of entries and returns the newest one.
	latest := func(count int, source, outcome, filename string) ImportLogEntry {
		t.Helper()
		log := must(a.ImportLog(ctx, u, 100))
		if len(log) != count {
			t.Fatalf("%d entries, want %d: %+v", len(log), count, log)
		}
		if e := log[0]; e.Source != source || e.Outcome != outcome || e.Filename != filename {
			t.Errorf("entry = %+v, want %s %s %s", e, source, outcome, filename)
		}
		return log[0]
	}

	taxi := must(a.Upload(ctx, u, "taxi.png", syntheticReceipt(1), ""))
	if e := latest(1, "upload", "imported", "taxi.png"); e.ReceiptID != taxi.ID {
		t.Errorf("receipt = %d", e.ReceiptID)
	}
	reader.next(t)
	reader.answers <- &url.Error{Op: "Post", URL: "https://user:secret@example.com", Err: syscall.ECONNREFUSED}
	waitForReading(t, a, u, taxi.ID, "failed")
	if e := latest(2, "reader", "read_failed", "taxi.png"); e.Reason == nil || e.Reason.Code != "reading.provider" || e.Reason.Params["detail"] != "connection refused" {
		t.Errorf("reason = %+v", e.Reason)
	}
	must(a.ReadReceipt(ctx, u, taxi.ID))
	reader.next(t)
	reader.answers <- &Suggestion{Supplier: "Taxi Nord"}
	waitForReading(t, a, u, taxi.ID, "done")
	if e := latest(3, "reader", "read", "taxi.png"); e.Reader != "fake" || e.Reason != nil {
		t.Errorf("reading = %+v", e)
	}

	if err := a.ImportReceipt(ctx, u, "scan.png", syntheticReceipt(1)); err != nil {
		t.Fatal(err)
	}
	if e := latest(4, "folder", "duplicate", "scan.png"); e.ReceiptID != taxi.ID {
		t.Errorf("duplicate of receipt %d", e.ReceiptID)
	}
	if err := a.ImportReceipt(ctx, u, "notiz.pdf", []byte("no pdf")); err == nil {
		t.Fatal("a broken file was imported")
	}
	if e := latest(5, "folder", "rejected", "notiz.pdf"); e.ReceiptID != 0 || e.Reason == nil || e.Reason.Code != "upload.unsupported" {
		t.Errorf("rejection = %+v", e)
	}

	if err := a.DeleteInboxReceipt(ctx, u, taxi.ID); err != nil {
		t.Fatal(err)
	}
	hotel := must(a.Upload(ctx, u, "hotel.png", syntheticReceipt(2), ""))
	if hotel.ID != taxi.ID {
		t.Fatalf("id %d was not reused", taxi.ID)
	}
	reader.next(t)
	for _, e := range must(a.ImportLog(ctx, u, 100)) {
		if e.Filename != "hotel.png" && e.ReceiptID != 0 {
			t.Errorf("entry of the deleted receipt links to the next one: %+v", e)
		}
	}
	reader.answers <- &Suggestion{}
	waitForReading(t, a, u, hotel.ID, "done")

	a.now = func() time.Time { return time.Now().Add(importLogRetention + time.Hour) }
	if log := must(a.ImportLog(ctx, u, 100)); len(log) != 0 {
		t.Errorf("%d expired entries are still shown", len(log))
	}
	expiry, stop := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		a.RunImportLogExpiry(expiry)
	}()
	defer func() { stop(); <-done }()
	for deadline := time.Now().Add(20 * time.Second); len(must(queryIDs(ctx, a.DB, `SELECT id FROM import_log`))) > 0; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("expired entries are still stored")
		}
	}
}

func TestA39LogNamesUnreadableFileWithoutPath(t *testing.T) {
	a := newTestApp(t)
	u := newUser(t, a)
	ctx := context.Background()
	r := must(a.Upload(ctx, u, "taxi.png", syntheticReceipt(1), ""))
	if _, err := a.DB.Exec(`UPDATE receipts SET storage_key = 'files/00/missing.png'`); err != nil {
		t.Fatal(err)
	}
	a.Cfg.Reader = newFakeReader()
	must(a.ReadReceipt(ctx, u, r.ID))
	startReading(t, a)
	waitForReading(t, a, u, r.ID, "failed")
	e := must(a.ImportLog(ctx, u, 1))[0]
	if e.Outcome != "read_failed" || e.Reason == nil || e.Reason.Code != "reading.file" || strings.Contains(e.Reason.Message, "missing") {
		t.Errorf("entry = %+v, reason %+v", e, e.Reason)
	}
}

func TestBrokenImportLogDoesNotBlockReceipts(t *testing.T) {
	a := newTestApp(t)
	u := newUser(t, a)
	if _, err := a.DB.Exec(`DROP TABLE import_log`); err != nil {
		t.Fatal(err)
	}
	must(a.Upload(context.Background(), u, "taxi.png", syntheticReceipt(1), ""))
}

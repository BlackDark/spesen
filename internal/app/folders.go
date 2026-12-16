package app

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"slices"
)

// WatchedFolder is a folder whose files are imported into a user's inbox.
type WatchedFolder struct {
	Name     string         `json:"name"`
	LastRun  string         `json:"lastRun" format:"date-time"`
	Error    string         `json:"error,omitempty" doc:"why the last run was incomplete"`
	Rejected []RejectedFile `json:"rejected" doc:"recent files that could not be imported, newest first"`
}

// RejectedFile is a file that is no valid receipt.
type RejectedFile struct {
	Filename string `json:"filename"`
	At       string `json:"at" format:"date-time"`
	Reason   *Error `json:"reason"`
}

// ReceiptAccount finds the active account that receives imported receipts by
// its username or OIDC subject. Emails are not accepted: users can change
// their own, so one could claim another user's receipts.
func (a *App) ReceiptAccount(ctx context.Context, name string) (*User, error) {
	return scanUser(a.DB.QueryRowContext(ctx, `SELECT `+userCols+` FROM users u WHERE u.active = 1 AND (u.username = lower(?) OR u.oidc_subject = ?)`, name, name))
}

// ImportReceipt adds a file from a watched folder to the inbox. A file the
// user already has is skipped, so one that could not be moved out of the
// folder is not imported again after a restart.
func (a *App) ImportReceipt(ctx context.Context, u *User, filename string, data []byte) error {
	sum := sha256.Sum256(data)
	var known []int64
	err := a.tx(ctx, func(tx *sql.Tx) (err error) {
		known, err = queryIDs(ctx, tx, `SELECT id FROM receipts WHERE user_id = ? AND sha256 = ? AND status <> 'void' ORDER BY id LIMIT 1`, u.ID, hex.EncodeToString(sum[:]))
		if len(known) > 0 {
			a.logImport(ctx, tx, u.ID, ImportLogEntry{Source: "folder", Outcome: "duplicate", Filename: sanitizeName(filename, ""), ReceiptID: known[0]})
		}
		return err
	})
	if err != nil || len(known) > 0 {
		return err
	}
	_, err = a.addReceipt(ctx, u, "folder", filename, data, "")
	return err
}

// SetWatchedFolder records the state of the user's folder after a run.
func (a *App) SetWatchedFolder(u *User, f WatchedFolder) {
	f.Rejected = slices.Clone(f.Rejected)
	a.foldersMu.Lock()
	defer a.foldersMu.Unlock()
	a.folders[u.ID] = f
}

// WatchedFolders lists the folders imported for the user.
func (a *App) WatchedFolders(u *User) []WatchedFolder {
	a.foldersMu.RLock()
	defer a.foldersMu.RUnlock()
	if f, ok := a.folders[u.ID]; ok {
		return []WatchedFolder{f}
	}
	return []WatchedFolder{}
}

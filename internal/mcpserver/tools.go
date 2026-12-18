package mcpserver

import (
	"context"
	"encoding/base64"
	"fmt"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/blackdark/spesen/internal/app"
)

type (
	noInput struct{}
	idInput struct {
		ID int64 `json:"id" jsonschema:"ID from the matching list tool"`
	}
	receiptsInput struct {
		Status string `json:"status,omitempty" jsonschema:"inbox, confirmed or void; omit for all"`
	}
	pageInput struct {
		ID   int64 `json:"id" jsonschema:"receipt ID"`
		Page int   `json:"page,omitempty" jsonschema:"page number, from 1; default 1"`
	}
	uploadInput struct {
		Filename string `json:"filename" jsonschema:"original file name, e.g. taxi.pdf"`
		Content  string `json:"content" jsonschema:"file bytes in standard base64 (JPEG, PNG or PDF, at most 25 MiB)"`
		Note     string `json:"note,omitempty" jsonschema:"optional note for the user, e.g. what the receipt is for; at most 500 characters"`
	}
)

// maxNote matches the note limit of the web upload.
const maxNote = 500

var (
	readOnly = &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: new(false)}
	// Open world: with a cloud reader set up, an upload is sent to that provider.
	additive = &mcp.ToolAnnotations{DestructiveHint: new(false)}
)

// register adds the tools. They are few and task-shaped: reading the state
// and filing receipts. Confirming, claiming and submitting stay with the
// user in the web app, because they change what is paid out.
func (t *tools) register(s *mcp.Server) {
	a := t.app
	add(s, t, "get_overview", "Open work: receipts in the inbox, trips and outlays not yet claimed with their total, draft claims and the open payout.", readOnly,
		func(ctx context.Context, u *app.User, _ noInput) (*app.Dashboard, error) { return a.Dashboard(ctx, u) })
	add(s, t, "list_trips", "All business trips with their computed total and issues.", readOnly,
		func(ctx context.Context, u *app.User, _ noInput) ([]app.TripListItem, error) {
			return a.TripList(ctx, u)
		})
	add(s, t, "get_trip", "One trip with its itinerary, daily allowances, expenses and issues.", readOnly,
		func(ctx context.Context, u *app.User, in idInput) (*app.TripDetail, error) {
			return a.TripDetail(ctx, u, in.ID)
		})
	add(s, t, "list_outlays", "Standalone outlays (expenses without a trip) with their payable amount and issues.", readOnly,
		func(ctx context.Context, u *app.User, _ noInput) ([]app.OutlayListItem, error) {
			return a.OutlayList(ctx, u)
		})
	add(s, t, "list_receipts", "Receipts with their status, number, the expenses they support and values read from them.", readOnly,
		func(ctx context.Context, u *app.User, in receiptsInput) ([]*app.Receipt, error) {
			if in.Status != "" && in.Status != "inbox" && in.Status != "confirmed" && in.Status != "void" {
				return nil, app.Invalid("validation", "status must be inbox, confirmed or void")
			}
			return a.ListReceipts(ctx, u, in.Status)
		})
	add(s, t, "get_receipt", "One receipt with the values read from it, if any.", readOnly,
		func(ctx context.Context, u *app.User, in idInput) (*app.Receipt, error) {
			return a.GetReceipt(ctx, u, in.ID)
		})
	add(s, t, "get_receipt_image", "A page of an uploaded receipt as a PNG image, to look at it.", readOnly,
		func(ctx context.Context, u *app.User, in pageInput) (*mcp.CallToolResult, error) {
			f, err := a.ReceiptPreview(ctx, u, in.ID, max(in.Page, 1))
			if err != nil {
				return nil, err
			}
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.ImageContent{Data: f.Data, MIMEType: f.Mime}}}, nil
		})
	add(s, t, "upload_receipt", "Upload a receipt file into the user's inbox. It is read automatically when receipt reading is set up; the user confirms it in the web app. An identical file is flagged as duplicate.", additive,
		func(ctx context.Context, u *app.User, in uploadInput) (*app.Receipt, error) {
			data, err := base64.StdEncoding.DecodeString(in.Content)
			if err != nil {
				return nil, app.Invalid("upload.base64", "content is not valid base64")
			}
			// The same bound as the web upload, checked before the receipt is stored.
			if utf8.RuneCountInString(in.Note) > maxNote {
				return nil, app.Invalid("upload.note_too_long", "the note is too long", "max", fmt.Sprint(maxNote))
			}
			return a.Upload(ctx, u, in.Filename, data, in.Note)
		})
	add(s, t, "list_claims", "Expense claims with their status (draft, submitted, paid), period, versions and payout.", readOnly,
		func(ctx context.Context, u *app.User, _ noInput) ([]*app.Claim, error) { return a.ListClaims(ctx, u) })
	add(s, t, "get_claim", "One claim computed now: included trips, outlays and advances, totals, blockers, warnings, notices and suggested items.", readOnly,
		func(ctx context.Context, u *app.User, in idInput) (*app.Preview, error) {
			return a.PreviewClaim(ctx, u, in.ID)
		})
}

func add[In, Out any](s *mcp.Server, t *tools, name, description string, hints *mcp.ToolAnnotations, call func(context.Context, *app.User, In) (Out, error)) {
	mcp.AddTool(s, &mcp.Tool{Name: name, Description: description, Annotations: hints}, handle(t, call))
}

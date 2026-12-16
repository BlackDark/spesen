package extract

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// retryWaits are the pauses before repeating a rate-limited or failed request.
var retryWaits = []time.Duration{2 * time.Second, 5 * time.Second, 15 * time.Second}

// postJSON sends body to endpoint and decodes the JSON response into out. Rate
// limits (429) and server errors (5xx) are retried. Errors carry the status
// only, because a response body may echo receipt content.
func postJSON(ctx context.Context, endpoint string, header http.Header, body, out any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	for attempt := 0; ; attempt++ {
		status, err := postOnce(ctx, endpoint, header, b, out)
		if err != nil {
			return err
		}
		if status == http.StatusOK {
			return nil
		}
		temporary := status == http.StatusTooManyRequests || status >= 500
		if !temporary || attempt == len(retryWaits) {
			return fmt.Errorf("api: status %d", status)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(retryWaits[attempt]):
		}
	}
}

func postOnce(ctx context.Context, endpoint string, header http.Header, body []byte, out any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header = header.Clone()
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		// url.Error repeats the endpoint, which may carry credentials.
		if u, ok := errors.AsType[*url.Error](err); ok {
			err = u.Err
		}
		return 0, fmt.Errorf("api: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, nil
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out); err != nil {
		return 0, errors.New("api: the response is not the expected JSON")
	}
	return resp.StatusCode, nil
}

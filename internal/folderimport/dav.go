package folderimport

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
)

// entry is a file or folder in the watched folder.
type entry struct {
	href    string // absolute URL, escaped
	name    string // decoded base name
	size    int64  // -1 when the server does not report it
	modTime time.Time
	isDir   bool
}

// dav is a minimal WebDAV client. Servers differ in which properties they
// return (Bitrix24 omits getcontentlength on some entries), so missing
// properties are tolerated instead of failing the whole listing.
type dav struct {
	client   *http.Client
	base     *url.URL // the watched folder, with a trailing slash
	username string
	password string
}

// Bitrix24 serves its web portal page instead of the file to clients it does
// not recognise.
const userAgent = "Microsoft-WebDAV-MiniRedir/10.0.19045 (Spesen)"

// newDav creates a client for the folder at rawURL.
func newDav(rawURL, username, password string) (*dav, error) {
	u, err := url.Parse(strings.TrimRight(rawURL, "/") + "/")
	if err != nil {
		return nil, err
	}
	return &dav{client: &http.Client{Timeout: 2 * time.Minute}, base: u, username: username, password: password}, nil
}

const propfindBody = `<?xml version="1.0" encoding="utf-8"?>
<d:propfind xmlns:d="DAV:"><d:prop><d:resourcetype/><d:getcontentlength/><d:getlastmodified/></d:prop></d:propfind>`

type multistatus struct {
	Responses []struct {
		Href     string `xml:"href"`
		Propstat []struct {
			Status string `xml:"status"`
			Prop   struct {
				ResourceType struct {
					Collection *struct{} `xml:"collection"`
				} `xml:"resourcetype"`
				Length   string `xml:"getcontentlength"`
				Modified string `xml:"getlastmodified"`
			} `xml:"prop"`
		} `xml:"propstat"`
	} `xml:"response"`
}

// list returns the entries directly in the folder, without the folder itself.
func (d *dav) list(ctx context.Context) ([]entry, error) {
	req, err := d.request(ctx, "PROPFIND", d.base.String(), strings.NewReader(propfindBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Depth", "1")
	req.Header.Set("Content-Type", "application/xml; charset=utf-8")
	resp, err := d.do(req, http.StatusMultiStatus)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var ms multistatus
	if err := xml.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&ms); err != nil {
		return nil, errors.New("PROPFIND: the answer is not a WebDAV listing")
	}
	var out []entry
	for _, r := range ms.Responses {
		href, err := d.base.Parse(strings.TrimSpace(r.Href))
		if err != nil {
			continue
		}
		// Requests carry the credentials, so they only go to the configured
		// server, whatever address an answer names.
		href.Scheme, href.Host, href.User = d.base.Scheme, d.base.Host, nil
		if !d.inside(href) {
			continue
		}
		e := entry{href: href.String(), name: path.Base(strings.TrimRight(href.Path, "/")), size: -1, isDir: strings.HasSuffix(href.Path, "/")}
		for _, ps := range r.Propstat {
			if !strings.Contains(ps.Status, " 200") {
				continue // properties the server does not have
			}
			if ps.Prop.ResourceType.Collection != nil {
				e.isDir = true
			}
			if n, err := strconv.ParseInt(strings.TrimSpace(ps.Prop.Length), 10, 64); err == nil {
				e.size = n
			}
			if t, err := http.ParseTime(strings.TrimSpace(ps.Prop.Modified)); err == nil {
				e.modTime = t
			}
		}
		out = append(out, e)
	}
	return out, nil
}

// open fetches a file.
func (d *dav) open(ctx context.Context, href string) (io.ReadCloser, error) {
	req, err := d.request(ctx, http.MethodGet, href, nil)
	if err != nil {
		return nil, err
	}
	resp, err := d.do(req, http.StatusOK)
	if err != nil {
		return nil, err
	}
	// A login or error page instead of the file means the download failed;
	// the file must stay in the folder.
	if strings.HasPrefix(strings.ToLower(resp.Header.Get("Content-Type")), "text/html") {
		resp.Body.Close()
		return nil, errors.New("GET: the server answered with a web page instead of the file (login or redirect?)")
	}
	return resp.Body, nil
}

// mkdir creates a subfolder of the watched folder; an existing one is fine.
func (d *dav) mkdir(ctx context.Context, name string) error {
	req, err := d.request(ctx, "MKCOL", d.child(name+"/"), nil)
	if err != nil {
		return err
	}
	resp, err := d.do(req, http.StatusCreated, http.StatusMethodNotAllowed)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

// move moves a file to dest, a path relative to the watched folder, without
// overwriting.
func (d *dav) move(ctx context.Context, href, dest string) error {
	req, err := d.request(ctx, "MOVE", href, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Destination", d.child(dest))
	req.Header.Set("Overwrite", "F")
	resp, err := d.do(req, http.StatusCreated, http.StatusNoContent)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

// inside reports whether href is below the watched folder, not the folder itself.
func (d *dav) inside(href *url.URL) bool {
	return strings.HasPrefix(href.Path, d.base.Path) && href.Path != d.base.Path
}

// child is the escaped URL of a path below the watched folder.
func (d *dav) child(rel string) string {
	return d.base.ResolveReference(&url.URL{Path: strings.TrimLeft(rel, "/")}).String()
}

func (d *dav) request(ctx context.Context, method, target string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	if d.username != "" || d.password != "" {
		req.SetBasicAuth(d.username, d.password)
	}
	return req, nil
}

// do sends req and accepts only the given status codes; error messages carry
// the status code, never text from the server.
func (d *dav) do(req *http.Request, ok ...int) (*http.Response, error) {
	resp, err := d.client.Do(req)
	if err != nil {
		return nil, err
	}
	if slices.Contains(ok, resp.StatusCode) {
		return resp, nil
	}
	resp.Body.Close()
	return nil, fmt.Errorf("%s: %d %s", req.Method, resp.StatusCode, http.StatusText(resp.StatusCode))
}

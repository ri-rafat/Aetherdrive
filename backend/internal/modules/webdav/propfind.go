// WebDAV PROPFIND (Phase 5B): Depth 0 and Depth 1 multistatus responses
// with getcontentlength, getlastmodified, getcontenttype, getetag,
// resourcetype, and displayname — the properties every desktop/mobile
// sync client reads. Pure XML over net/http; no framework.
package webdav

import (
	"encoding/xml"
	"net/http"
	"time"

	"aetherdrive/internal/modules/files"
	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
)

type propfindXML struct {
	XMLName  xml.Name  `xml:"D:multistatus"`
	D        string    `xml:"xmlns:D,attr"`
	Response []respXML `xml:"D:response"`
}

type respXML struct {
	Href     string  `xml:"D:href"`
	Propstat propXML `xml:"D:propstat"`
}

type propXML struct {
	Status string   `xml:"D:status"`
	Props  propsXML `xml:"D:prop"`
}

type propsXML struct {
	DisplayName   string `xml:"D:displayname"`
	ResourceType  string `xml:"D:resourcetype"`
	ContentLength int64  `xml:"D:getcontentlength"`
	ContentType   string `xml:"D:getcontenttype"`
	LastModified  string `xml:"D:getlastmodified"`
	ETag          string `xml:"D:getetag"`
}

// propfind handles PROPFIND on the root, a folder, or a single resource.
func (h *Handler) propfind(w http.ResponseWriter, req *http.Request, user *authctx.User, segs []string) {
	depth := req.Header.Get("Depth")
	if depth == "" || depth == "infinity" {
		depth = "1"
	}
	target, err := h.resolve(req.Context(), user, segs)
	if err != nil {
		writeErr(w, err)
		return
	}
	base := "/webdav/" + joinSegs(segs)

	var responses []respXML
	if target == nil {
		// Root collection.
		responses = append(responses, collectionResp(base, "AetherDrive", segs))
		if depth != "0" {
			kids, kerr := h.files.ListChildren(req.Context(), user.ID, nil)
			if kerr != nil {
				writeErr(w, kerr)
				return
			}
			responses = append(responses, childResps(base, kids, segs)...)
		}
	} else if target.IsFolder {
		responses = append(responses, collectionResp(base, target.Name, segs))
		if depth != "0" {
			id := target.ID
			kids, kerr := h.files.ListChildren(req.Context(), user.ID, &id)
			if kerr != nil {
				writeErr(w, kerr)
				return
			}
			responses = append(responses, childResps(base, kids, segs)...)
		}
	} else {
		responses = append(responses, fileResp(base, target))
	}

	body := propfindXML{D: "D:", Response: responses}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(http.StatusMultiStatus)
	_ = xml.NewEncoder(w).Encode(body)
}

func collectionResp(href, name string, segs []string) respXML {
	return respXML{
		Href: xmlEscape(href) + "/",
		Propstat: propXML{
			Status: "HTTP/1.1 200 OK",
			Props: propsXML{
				DisplayName:  name,
				ResourceType: "<D:collection/>",
				LastModified: rfc1123(time.Now()),
				ETag:         etagFor(name, 0),
			},
		},
	}
}

func fileResp(href string, f *files.File) respXML {
	ct := f.MimeType
	if ct == "" {
		ct = "application/octet-stream"
	}
	return respXML{
		Href: xmlEscape(href),
		Propstat: propXML{
			Status: "HTTP/1.1 200 OK",
			Props: propsXML{
				DisplayName:   f.Name,
				ContentLength: f.SizeBytes,
				ContentType:   ct,
				LastModified:  rfc1123(parseTime(f.UpdatedAt)),
				ETag:          etagFor(f.SHA256, f.SizeBytes),
			},
		},
	}
}

func childResps(base string, kids []files.File, segs []string) []respXML {
	out := make([]respXML, 0, len(kids))
	for _, k := range kids {
		href := xmlEscape(base) + "/" + xmlEscape(k.Name)
		if k.IsFolder {
			r := collectionResp(href, k.Name, segs)
			r.Href += "/"
			out = append(out, r)
			continue
		}
		out = append(out, fileResp(href, &k))
	}
	return out
}

func etagFor(digest string, size int64) string {
	if digest == "" {
		digest = "none"
	}
	return "\"" + digest[:minLen(len(digest), 16)] + "-" + itoa64(size) + "\""
}

func minLen(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func rfc1123(t time.Time) string { return t.UTC().Format(http.TimeFormat) }

func parseTime(s string) time.Time {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t
	}
	return time.Now()
}

func xmlEscape(s string) string {
	var b xmlEscaper
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

type xmlEscaper struct{ out []byte }

func (e *xmlEscaper) Write(p []byte) (int, error) {
	e.out = append(e.out, p...)
	return len(p), nil
}

func (e *xmlEscaper) String() string { return string(e.out) }

func joinSegs(segs []string) string {
	out := ""
	for i, s := range segs {
		if i > 0 {
			out += "/"
		}
		out += s
	}
	return out
}

func itoa64(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// unused-guard keeps the apierr/authctx imports meaningful for future use.
var (
	_ = apierr.Internal
	_ = authctx.User{}
)

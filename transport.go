package smugmug

import (
	"io"
	"net/http"
	"net/http/httputil"
	"os"
	"slices"
	"strings"
)

// textContentTypes are the content types dumped in full by VerboseTransport,
// besides any text/* type.
func textContentTypes() []string {
	return []string{
		"application/geo+json",
		"application/geojson",
		"application/gpx+xml",
		"application/json",
		"application/ld+json",
		"application/vnd.google-earth.kml+xml",
		"application/x-www-form-urlencoded",
		"application/xml",
	}
}

func transport(t http.RoundTripper) http.RoundTripper {
	if t != nil {
		return t
	}
	return http.DefaultTransport
}

// VerboseTransport writes each request and response to Writer (stderr when
// nil), with the body only when its content type is text, then passes the
// request to Transport (http.DefaultTransport when nil).
type VerboseTransport struct {
	Writer    io.Writer
	Transport http.RoundTripper
}

func isText(header http.Header) bool {
	contentType := header.Get("Content-Type")
	if contentType == "" {
		return false
	}
	if strings.HasPrefix(contentType, "text/") {
		return true
	}
	mediaType, _, _ := strings.Cut(contentType, ";")
	return slices.Contains(textContentTypes(), strings.TrimSpace(mediaType))
}

// RoundTrip logs the request and its response.
func (t *VerboseTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	writer := t.Writer
	if writer == nil {
		writer = os.Stderr
	}
	out, err := httputil.DumpRequestOut(req, isText(req.Header))
	if err != nil {
		return nil, err
	}
	if _, err = writer.Write(out); err != nil {
		return nil, err
	}
	res, err := transport(t.Transport).RoundTrip(req)
	if err != nil {
		return nil, err
	}
	out, err = httputil.DumpResponse(res, isText(res.Header))
	if err != nil {
		return nil, err
	}
	if _, err = writer.Write(out); err != nil {
		return nil, err
	}
	return res, nil
}

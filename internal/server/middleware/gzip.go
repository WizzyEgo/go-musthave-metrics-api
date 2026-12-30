package middleware

import (
	"compress/gzip"
	"io"
	"net/http"

	"go-musthave-metrics-tpl/internal/compress"
)

// Gzip распаковывает запрос с Content-Encoding: gzip и сжимает ответ,
// если клиент прислал Accept-Encoding: gzip, а тип контента — application/json или text/html.
func Gzip(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := decompressRequest(r); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		if !acceptsGzip(r) {
			next.ServeHTTP(w, r)
			return
		}

		w.Header().Add("Vary", "Accept-Encoding")
		cw := &compressWriter{ResponseWriter: w}
		defer cw.Close()
		next.ServeHTTP(cw, r)
	})
}

func decompressRequest(r *http.Request) error {
	if !containsGzip(r.Header.Get("Content-Encoding")) {
		return nil
	}

	zr, err := compress.GetReader(r.Body)
	if err != nil {
		return err
	}
	r.Body = &gzipBody{Reader: zr, original: r.Body}
	return nil
}

func acceptsGzip(r *http.Request) bool {
	return containsGzip(r.Header.Get("Accept-Encoding"))
}

func containsGzip(header string) bool {
	return containsFold(header, "gzip")
}

func containsFold(s, substr string) bool {
	n := len(substr)
	if n == 0 {
		return true
	}
	for i := 0; i+n <= len(s); i++ {
		if equalFoldASCII(s[i:i+n], substr) {
			return true
		}
	}
	return false
}

func equalFoldASCII(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}

func compressible(contentType string) bool {
	return containsFold(contentType, "application/json") || containsFold(contentType, "text/html")
}

type gzipBody struct {
	*gzip.Reader
	original io.Closer
}

func (b *gzipBody) Close() error {
	compress.PutReader(b.Reader)
	return b.original.Close()
}

type compressWriter struct {
	http.ResponseWriter
	zw      *gzip.Writer
	decided bool
}

func (c *compressWriter) WriteHeader(statusCode int) {
	if c.decided {
		c.ResponseWriter.WriteHeader(statusCode)
		return
	}
	c.decided = true

	if compressible(c.Header().Get("Content-Type")) {
		c.Header().Set("Content-Encoding", "gzip")
		c.Header().Del("Content-Length")
		c.zw = compress.GetWriter(c.ResponseWriter)
	}
	c.ResponseWriter.WriteHeader(statusCode)
}

func (c *compressWriter) Write(p []byte) (int, error) {
	if !c.decided {
		c.WriteHeader(http.StatusOK)
	}
	if c.zw != nil {
		return c.zw.Write(p)
	}
	return c.ResponseWriter.Write(p)
}

func (c *compressWriter) Close() error {
	if c.zw == nil {
		return nil
	}
	err := c.zw.Close()
	compress.PutWriter(c.zw)
	c.zw = nil
	return err
}

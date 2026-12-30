// Package compress сжимает и распаковывает HTTP-тела в формате gzip.
package compress

import (
	"bytes"
	"compress/gzip"
	"io"
	"sync"
)

var writerPool = sync.Pool{
	New: func() any {
		zw, err := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed)
		if err != nil {
			panic(err)
		}
		return zw
	},
}

var readerPool sync.Pool

var bufferPool = sync.Pool{
	New: func() any {
		return new(bytes.Buffer)
	},
}

// NewWriter возвращает gzip.Writer с тем же уровнем сжатия, что использует агент и сервер.
func NewWriter(w io.Writer) (*gzip.Writer, error) {
	return gzip.NewWriterLevel(w, gzip.BestSpeed)
}

// NewReader распаковывает gzip-поток.
func NewReader(r io.Reader) (*gzip.Reader, error) {
	return gzip.NewReader(r)
}

// GetWriter берёт gzip.Writer из пула и направляет его в w.
func GetWriter(w io.Writer) *gzip.Writer {
	zw := writerPool.Get().(*gzip.Writer)
	zw.Reset(w)
	return zw
}

// PutWriter возвращает gzip.Writer в пул после Close.
func PutWriter(zw *gzip.Writer) {
	if zw == nil {
		return
	}
	zw.Reset(io.Discard)
	writerPool.Put(zw)
}

// GetReader берёт gzip.Reader из пула и читает поток r.
func GetReader(r io.Reader) (*gzip.Reader, error) {
	if v := readerPool.Get(); v != nil {
		zr := v.(*gzip.Reader)
		if err := zr.Reset(r); err != nil {
			readerPool.Put(zr)
			return nil, err
		}
		return zr, nil
	}
	return gzip.NewReader(r)
}

// PutReader закрывает gzip.Reader и возвращает его в пул.
func PutReader(zr *gzip.Reader) {
	if zr == nil {
		return
	}
	_ = zr.Close()
	readerPool.Put(zr)
}

// Encode сжимает data в gzip.
func Encode(data []byte) ([]byte, error) {
	buf := bufferPool.Get().(*bytes.Buffer)
	buf.Reset()
	defer bufferPool.Put(buf)

	zw := GetWriter(buf)
	if _, err := zw.Write(data); err != nil {
		_ = zw.Close()
		PutWriter(zw)
		return nil, err
	}
	if err := zw.Close(); err != nil {
		PutWriter(zw)
		return nil, err
	}
	PutWriter(zw)

	out := make([]byte, buf.Len())
	copy(out, buf.Bytes())
	return out, nil
}

package middleware

import (
	"bytes"
	"io"
	"net/http"
	"sync"

	"go-musthave-metrics-tpl/internal/hash"
)

var hashWriterPool = sync.Pool{
	New: func() any {
		return &hashWriter{}
	},
}

// HashSHA256 проверяет подпись тела запроса и подписывает тело ответа.
// Подпись — HMAC-SHA256 от несжатого тела. Middleware должен стоять внутри Gzip,
// чтобы декомпрессия запроса прошла раньше проверки, а ответ подписывался до сжатия.
// Пустой ключ отключает проверку и подпись.
//
// Заголовок не обязателен: автотесты и клиенты без ключа ходят на сервер,
// у которого ключ задан. Если HashSHA256 передан и не совпал, данные
// отбрасываются и возвращается 400.
func HashSHA256(key string) func(http.Handler) http.Handler {
	if key == "" {
		return func(next http.Handler) http.Handler { return next }
	}

	keyBytes := []byte(key)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, err := readAndRestoreBody(r)
			if err != nil {
				rejectHash(w, keyBytes)
				return
			}

			if got := r.Header.Get(hash.Header); got != "" && !hash.ValidKey(body, keyBytes, got) {
				rejectHash(w, keyBytes)
				return
			}

			hw := hashWriterPool.Get().(*hashWriter)
			hw.ResponseWriter = w
			hw.status = 0
			hw.body.Reset()
			next.ServeHTTP(hw, r)
			hw.finish(keyBytes)
			hw.ResponseWriter = nil
			hashWriterPool.Put(hw)
		})
	}
}

func readAndRestoreBody(r *http.Request) ([]byte, error) {
	if r.Body == nil || r.Body == http.NoBody {
		r.Body = http.NoBody
		return nil, nil
	}
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		_ = r.Body.Close()
		r.Body = http.NoBody
		return nil, nil
	}
	body, err := io.ReadAll(r.Body)
	closeErr := r.Body.Close()
	if err != nil {
		return nil, err
	}
	if closeErr != nil {
		return nil, closeErr
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	return body, nil
}

func rejectHash(w http.ResponseWriter, key []byte) {
	hw := hashWriterPool.Get().(*hashWriter)
	hw.ResponseWriter = w
	hw.status = http.StatusBadRequest
	hw.body.Reset()
	hw.finish(key)
	hw.ResponseWriter = nil
	hashWriterPool.Put(hw)
}

// hashWriter копит ответ, чтобы подписать несжатое тело до gzip.
type hashWriter struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

func (w *hashWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
}

func (w *hashWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.body.Write(p)
}

func (w *hashWriter) finish(key []byte) {
	w.Header().Set(hash.Header, hash.SumKey(w.body.Bytes(), key))
	status := w.status
	if status == 0 {
		status = http.StatusOK
	}
	w.ResponseWriter.WriteHeader(status)
	if w.body.Len() == 0 {
		return
	}
	_, _ = w.ResponseWriter.Write(w.body.Bytes())
}

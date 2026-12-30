package handler_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"go-musthave-metrics-tpl/internal/server/handler"
	"go-musthave-metrics-tpl/internal/server/storage"
)

func newExampleServer() *httptest.Server {
	return httptest.NewServer(handler.NewRouter(nil, storage.NewMemStorage()))
}

func doExampleRequest(method, rawURL, contentType string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(context.Background(), method, rawURL, body)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	return http.DefaultClient.Do(req)
}

func printResponse(resp *http.Response) {
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(resp.StatusCode)
	if text := strings.TrimSpace(string(body)); text != "" {
		fmt.Println(text)
	}
}

// ExampleUpdate показывает текстовое обновление gauge через POST /update/{type}/{name}/{value}.
func ExampleUpdate() {
	srv := newExampleServer()
	defer srv.Close()

	resp, err := doExampleRequest(http.MethodPost, srv.URL+"/update/gauge/Alloc/12.5", "text/plain", nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	printResponse(resp)

	// Output:
	// 200
}

// ExampleValue показывает чтение метрики через GET /value/{type}/{name}.
func ExampleValue() {
	srv := newExampleServer()
	defer srv.Close()

	update, err := doExampleRequest(http.MethodPost, srv.URL+"/update/gauge/Alloc/12.5", "text/plain", nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	update.Body.Close()

	resp, err := doExampleRequest(http.MethodGet, srv.URL+"/value/gauge/Alloc", "", nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	printResponse(resp)

	// Output:
	// 200
	// 12.5
}

// ExampleUpdateJSON показывает обновление gauge через POST /update.
func ExampleUpdateJSON() {
	srv := newExampleServer()
	defer srv.Close()

	resp, err := doExampleRequest(
		http.MethodPost,
		srv.URL+"/update",
		"application/json",
		strings.NewReader(`{"id":"Alloc","type":"gauge","value":12.5}`),
	)
	if err != nil {
		fmt.Println(err)
		return
	}
	printResponse(resp)

	// Output:
	// 200
	// {"id":"Alloc","type":"gauge","value":12.5}
}

// ExampleValueJSON показывает чтение метрики через POST /value.
func ExampleValueJSON() {
	srv := newExampleServer()
	defer srv.Close()

	update, err := doExampleRequest(
		http.MethodPost,
		srv.URL+"/update",
		"application/json",
		strings.NewReader(`{"id":"PollCount","type":"counter","delta":3}`),
	)
	if err != nil {
		fmt.Println(err)
		return
	}
	update.Body.Close()

	resp, err := doExampleRequest(
		http.MethodPost,
		srv.URL+"/value",
		"application/json",
		strings.NewReader(`{"id":"PollCount","type":"counter"}`),
	)
	if err != nil {
		fmt.Println(err)
		return
	}
	printResponse(resp)

	// Output:
	// 200
	// {"id":"PollCount","type":"counter","delta":3}
}

// ExampleUpdates показывает пакетное обновление через POST /updates.
func ExampleUpdates() {
	srv := newExampleServer()
	defer srv.Close()

	resp, err := doExampleRequest(
		http.MethodPost,
		srv.URL+"/updates/",
		"application/json",
		strings.NewReader(`[
			{"id":"Alloc","type":"gauge","value":1.5},
			{"id":"PollCount","type":"counter","delta":2}
		]`),
	)
	if err != nil {
		fmt.Println(err)
		return
	}
	printResponse(resp)

	// Output:
	// 200
	// [{"id":"Alloc","type":"gauge","value":1.5},{"id":"PollCount","type":"counter","delta":2}]
}

// ExampleIndex показывает HTML-список метрик на GET /.
func ExampleIndex() {
	srv := newExampleServer()
	defer srv.Close()

	update, err := doExampleRequest(http.MethodPost, srv.URL+"/update/gauge/Alloc/42", "text/plain", nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	update.Body.Close()

	resp, err := doExampleRequest(http.MethodGet, srv.URL+"/", "", nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(resp.StatusCode)
	fmt.Println(strings.Contains(string(body), "Alloc: 42"))

	// Output:
	// 200
	// true
}

// ExamplePing показывает проверку хранилища через GET /ping.
func ExamplePing() {
	srv := newExampleServer()
	defer srv.Close()

	resp, err := doExampleRequest(http.MethodGet, srv.URL+"/ping", "", nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	printResponse(resp)

	// Output:
	// 200
}

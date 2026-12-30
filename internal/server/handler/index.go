package handler

import (
	"bytes"
	"html"
	"net/http"
	"sort"
	"strconv"
	"sync"

	"go-musthave-metrics-tpl/internal/server/storage"
)

type metricItem struct {
	Name  string
	Value string
}

const (
	indexHeader = `<!DOCTYPE html>
<html lang="en">
<head>
	<meta charset="UTF-8">
	<title>Metrics</title>
</head>
<body>
	<h1>Metrics</h1>
	<ul>
`
	indexFooter = `	</ul>
</body>
</html>`
)

var indexBufPool = sync.Pool{
	New: func() any {
		return new(bytes.Buffer)
	},
}

// Index обрабатывает GET / и отдаёт HTML-список всех известных метрик.
func Index(store storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		gauges, counters := store.GetAll(r.Context())
		items := make([]metricItem, 0, len(gauges)+len(counters))

		for name, value := range gauges {
			items = append(items, metricItem{
				Name:  name,
				Value: strconv.FormatFloat(value, 'f', -1, 64),
			})
		}
		for name, value := range counters {
			items = append(items, metricItem{
				Name:  name,
				Value: strconv.FormatInt(value, 10),
			})
		}
		sort.Slice(items, func(i, j int) bool {
			return items[i].Name < items[j].Name
		})

		buf := indexBufPool.Get().(*bytes.Buffer)
		buf.Reset()
		defer indexBufPool.Put(buf)

		buf.Grow(len(indexHeader) + len(indexFooter) + len(items)*32)
		buf.WriteString(indexHeader)
		for _, item := range items {
			buf.WriteString("\t\t<li>")
			buf.WriteString(html.EscapeString(item.Name))
			buf.WriteString(": ")
			buf.WriteString(html.EscapeString(item.Value))
			buf.WriteString("</li>\n")
		}
		buf.WriteString(indexFooter)

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(buf.Bytes())
	}
}

package pool

import (
	"bytes"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	"go-musthave-metrics-tpl/internal/model"
)

type testItem struct {
	value  int
	resets int
}

func (i *testItem) Reset() {
	i.value = 0
	i.resets++
}

func newTestItem() *testItem {
	return &testItem{}
}

func TestGetCreatesItemWhenEmpty(t *testing.T) {
	created := 0
	p := New(func() *testItem {
		created++
		return &testItem{}
	})

	first, second := p.Get(), p.Get()
	if first == nil || second == nil {
		t.Fatal("Get returned nil")
	}
	if first == second {
		t.Fatal("Get returned the same item twice")
	}
	if created != 2 {
		t.Fatalf("created = %d, want 2", created)
	}
}

func TestPutResetsAndReusesItem(t *testing.T) {
	p := New(newTestItem)

	item := p.Get()
	item.value = 42
	p.Put(item)

	if item.value != 0 || item.resets != 1 {
		t.Fatalf("after Put item = %+v, want value 0 and 1 reset", *item)
	}

	got := p.Get()
	if got != item {
		t.Fatal("Get did not reuse the item returned to the pool")
	}
	if got.value != 0 {
		t.Fatalf("value = %d, want 0", got.value)
	}
	if p.Get() == item {
		t.Fatal("item was returned twice after a single Put")
	}
}

func TestPoolWithGeneratedReset(t *testing.T) {
	p := New(func() *model.Metrics { return new(model.Metrics) })

	m := p.Get()
	m.ID = "Alloc"
	m.MType = model.Gauge
	p.Put(m)

	got := p.Get()
	if got != m {
		t.Fatal("Get did not reuse metrics")
	}
	if got.ID != "" || got.MType != "" {
		t.Fatalf("metrics were not reset: %+v", *got)
	}
}

func TestPoolConcurrent(t *testing.T) {
	var created atomic.Int64
	p := New(func() *testItem {
		created.Add(1)
		return &testItem{}
	})

	const workers, iterations = 8, 200
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for range iterations {
				item := p.Get()
				if item.value != 0 {
					t.Errorf("value = %d, want 0", item.value)
				}
				item.value = 1
				p.Put(item)
			}
		})
	}
	wg.Wait()

	if n := created.Load(); n > workers {
		t.Fatalf("created = %d, want at most %d", n, workers)
	}
	if int64(len(p.items)) != created.Load() {
		t.Fatalf("pool holds %d items, want %d", len(p.items), created.Load())
	}
}

func ExamplePool() {
	p := New(func() *bytes.Buffer { return new(bytes.Buffer) })

	buf := p.Get()
	buf.WriteString("hello")
	fmt.Println(buf.Len())
	p.Put(buf)

	fmt.Println(p.Get().Len())
	// Output:
	// 5
	// 0
}

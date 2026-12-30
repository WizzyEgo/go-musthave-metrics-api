// Package pool содержит generic-пул для повторного использования объектов
// с методом Reset().
//
// Сгенерированные утилитой cmd/reset методы Reset() объявлены на указателе,
// поэтому в качестве параметра типа передаётся указатель на структуру:
//
//	p := pool.New(func() *model.Metrics { return new(model.Metrics) })
//	m := p.Get()
//	defer p.Put(m)
package pool

import "sync"

// Resetter ограничивает типы объектов, которые можно хранить в Pool.
type Resetter interface {
	Reset()
}

// Pool хранит свободные объекты типа T для повторного использования.
// Pool безопасен для одновременного использования из нескольких горутин.
// Создавать Pool нужно конструктором New.
type Pool[T Resetter] struct {
	mu      sync.Mutex
	items   []T
	newItem func() T
}

// New создаёт пустой пул. Функция newItem создаёт новый объект,
// когда в пуле нет свободных.
func New[T Resetter](newItem func() T) *Pool[T] {
	return &Pool[T]{newItem: newItem}
}

// Get возвращает свободный объект из пула. Если пул пуст,
// Get создаёт новый объект функцией, переданной в New.
func (p *Pool[T]) Get() T {
	p.mu.Lock()
	n := len(p.items)
	if n == 0 {
		p.mu.Unlock()
		return p.newItem()
	}

	item := p.items[n-1]
	var zero T
	p.items[n-1] = zero // не удерживаем ссылку на выданный объект
	p.items = p.items[:n-1]
	p.mu.Unlock()

	return item
}

// Put сбрасывает состояние объекта вызовом Reset() и помещает его в пул.
// После вызова Put использовать item нельзя.
func (p *Pool[T]) Put(item T) {
	item.Reset()

	p.mu.Lock()
	p.items = append(p.items, item)
	p.mu.Unlock()
}

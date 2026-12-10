package cache

import (
	"sync"
	"time"
)

type TTLMap[K comparable, V any] struct {
	m        map[K]*item[V]
	l        sync.Mutex
	stopChan chan any
}

func NewTTLMap[K comparable, V any]() (m *TTLMap[K, V]) {
	m = &TTLMap[K, V]{
		m:        make(map[K]*item[V]),
		stopChan: make(chan any, 1),
	}

	return
}

func (m *TTLMap[K, V]) Start() {
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				m.l.Lock()
				now := time.Now()
				for k, v := range m.m {
					if now.Unix()-v.CreatedAt >= int64(v.TTL) {
						delete(m.m, k)
					}
				}
				m.l.Unlock()

			case <-m.stopChan:
				return
			}
		}
	}()
}

func (m *TTLMap[K, V]) Stop() {
	m.stopChan <- struct{}{}
}

func (m *TTLMap[K, V]) Set(k K, v V, ttl int) {
	m.l.Lock()
	it, ok := m.m[k]
	if !ok {
		it = newItem(v)
		m.m[k] = it
	} else {
		it.Value = v
	}
	it.CreatedAt = time.Now().Unix()
	it.TTL = ttl
	m.l.Unlock()
}

func (m *TTLMap[K, V]) Get(k K) (v V, age int) {
	m.l.Lock()
	if it, ok := m.m[k]; ok {
		v = it.Value
		age = int(time.Now().Unix() - it.CreatedAt)
	}
	m.l.Unlock()
	return
}

func (m *TTLMap[K, V]) Exists(k K) (exists bool) {
	m.l.Lock()
	_, exists = m.m[k]
	m.l.Unlock()
	return
}

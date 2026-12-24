package concurrent

import (
	"cmp"
	"errors"
	"maps"
	"sort"
	"sync"
)

var (
	_ Map[int, int]             = &rwMap[int, int]{}
	_ OrderedMap[int, int, int] = &orderedMap[int, int, int]{}
)

var ErrOrderedMapKeyMismatch = errors.New("ordered map key mismatch")

type rwMap[K comparable, V any] struct {
	raw   map[K]V
	mutex sync.RWMutex
}

func (m *rwMap[K, V]) Get(k K) (value V, exist bool) {
	m.mutex.RLock()
	value, exist = m.raw[k]
	m.mutex.RUnlock()

	return value, exist
}

func (m *rwMap[K, V]) Set(k K, v V) {
	m.mutex.Lock()
	m.raw[k] = v
	m.mutex.Unlock()
}

func (m *rwMap[K, V]) Delete(k K) {
	m.mutex.Lock()
	delete(m.raw, k)
	m.mutex.Unlock()
}

func (m *rwMap[K, V]) Len() int {
	m.mutex.RLock()
	length := len(m.raw)
	m.mutex.RUnlock()

	return length
}

func (m *rwMap[K, V]) Clear() {
	m.mutex.Lock()
	m.raw = make(map[K]V)
	m.mutex.Unlock()
}

func (m *rwMap[K, V]) Range(f func(K, V) bool) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	for k, v := range m.raw {
		if !f(k, v) {
			break
		}
	}
}

func (m *rwMap[K, V]) Each(f func(K, V)) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	for k, v := range m.raw {
		f(k, v)
	}
}

func (m *rwMap[K, V]) Keys() []K {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	keys := make([]K, 0, len(m.raw))
	for k := range maps.Keys(m.raw) {
		keys = append(keys, k)
	}

	return keys
}

func (m *rwMap[K, V]) Values() []V {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	values := make([]V, 0, len(m.raw))
	for v := range maps.Values(m.raw) {
		values = append(values, v)
	}

	return values
}

func (m *rwMap[K, V]) Clone() map[K]V {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	return maps.Clone(m.raw)
}

func (m *rwMap[K, V]) Replace(input map[K]V) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.raw = maps.Clone(input)
	if m.raw == nil {
		// maps.Clone(nil) returns nil, which would panic on the next Set.
		m.raw = make(map[K]V)
	}
}

func NewRwMap[K comparable, V any]() Map[K, V] {
	return &rwMap[K, V]{raw: map[K]V{}}
}

type orderedNode[K comparable, T cmp.Ordered, V any] struct {
	key   K
	value V
	order T
	seq   uint64
}

type orderedMap[K comparable, T cmp.Ordered, V any] struct {
	mutex        sync.RWMutex
	raw          map[K]*orderedNode[K, T, V]
	ordered      []*orderedNode[K, T, V]
	extractKey   func(V) K
	extractOrder func(V) T
	nextSeq      uint64
}

func (m *orderedMap[K, T, V]) Get(k K) (value V, exist bool) {
	m.mutex.RLock()
	node, exist := m.raw[k]
	if exist {
		value = node.value
	}
	m.mutex.RUnlock()

	return value, exist
}

func (m *orderedMap[K, T, V]) Set(k K, v V) error {
	if extractedKey := m.extractKey(v); extractedKey != k {
		return ErrOrderedMapKeyMismatch
	}

	order := m.extractOrder(v)

	m.mutex.Lock()
	defer m.mutex.Unlock()

	if node, exist := m.raw[k]; exist {
		if node.order != order {
			index, found := m.findNodeIndex(orderKey[T]{order: node.order, seq: node.seq}, node)
			if found {
				m.ordered = append(m.ordered[:index], m.ordered[index+1:]...)
			}
			node.order = order
			insertIndex := m.searchInsertIndex(orderKey[T]{order: node.order, seq: node.seq})
			m.ordered = insertNodeAt(m.ordered, insertIndex, node)
		}

		node.value = v

		return nil
	}

	node := &orderedNode[K, T, V]{
		key:   k,
		value: v,
		order: order,
		seq:   m.nextSeq,
	}
	m.nextSeq++

	m.raw[k] = node
	insertIndex := m.searchInsertIndex(orderKey[T]{order: node.order, seq: node.seq})
	m.ordered = insertNodeAt(m.ordered, insertIndex, node)

	return nil
}

func (m *orderedMap[K, T, V]) Delete(k K) {
	m.mutex.Lock()
	node, exist := m.raw[k]
	if exist {
		delete(m.raw, k)
		index, found := m.findNodeIndex(orderKey[T]{order: node.order, seq: node.seq}, node)
		if found {
			m.ordered = append(m.ordered[:index], m.ordered[index+1:]...)
		}
	}
	m.mutex.Unlock()
}

func (m *orderedMap[K, T, V]) Len() int {
	m.mutex.RLock()
	length := len(m.raw)
	m.mutex.RUnlock()

	return length
}

func (m *orderedMap[K, T, V]) Clear() {
	m.mutex.Lock()
	m.raw = make(map[K]*orderedNode[K, T, V])
	m.ordered = nil
	m.nextSeq = 0
	m.mutex.Unlock()
}

func (m *orderedMap[K, T, V]) Before(t T, limit int) []V {
	if limit <= 0 {
		return []V{}
	}

	m.mutex.RLock()
	defer m.mutex.RUnlock()

	end := sort.Search(len(m.ordered), func(i int) bool {
		return m.ordered[i].order >= t
	})
	start := end - limit
	if start < 0 {
		start = 0
	}

	return collectOrderedValues(m.ordered[start:end])
}

func (m *orderedMap[K, T, V]) After(t T, limit int) []V {
	if limit <= 0 {
		return []V{}
	}

	m.mutex.RLock()
	defer m.mutex.RUnlock()

	start := sort.Search(len(m.ordered), func(i int) bool {
		return m.ordered[i].order > t
	})
	end := start + limit
	if end > len(m.ordered) {
		end = len(m.ordered)
	}

	return collectOrderedValues(m.ordered[start:end])
}

func (m *orderedMap[K, T, V]) RangeByOrder(f func(V) bool) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	for _, node := range m.ordered {
		if !f(node.value) {
			break
		}
	}
}

func NewOrderedMap[K comparable, T cmp.Ordered, V any](
	extractKey func(V) K,
	extractOrder func(V) T,
) OrderedMap[K, T, V] {
	return &orderedMap[K, T, V]{
		raw:          make(map[K]*orderedNode[K, T, V]),
		ordered:      []*orderedNode[K, T, V]{},
		extractKey:   extractKey,
		extractOrder: extractOrder,
	}
}

type orderKey[T cmp.Ordered] struct {
	order T
	seq   uint64
}

func (m *orderedMap[K, T, V]) searchInsertIndex(target orderKey[T]) int {
	return sort.Search(len(m.ordered), func(i int) bool {
		return compareOrderKey(orderKey[T]{order: m.ordered[i].order, seq: m.ordered[i].seq}, target) >= 0
	})
}

func (m *orderedMap[K, T, V]) findNodeIndex(target orderKey[T], node *orderedNode[K, T, V]) (int, bool) {
	index := m.searchInsertIndex(target)
	for index < len(m.ordered) && compareOrderKey(orderKey[T]{order: m.ordered[index].order, seq: m.ordered[index].seq}, target) == 0 {
		if m.ordered[index] == node {
			return index, true
		}
		index++
	}

	return 0, false
}

func compareOrderKey[T cmp.Ordered](left, right orderKey[T]) int {
	if cmpResult := cmp.Compare(left.order, right.order); cmpResult != 0 {
		return cmpResult
	}
	if left.seq < right.seq {
		return -1
	}
	if left.seq > right.seq {
		return 1
	}

	return 0
}

func insertNodeAt[K comparable, T cmp.Ordered, V any](
	nodes []*orderedNode[K, T, V],
	index int,
	node *orderedNode[K, T, V],
) []*orderedNode[K, T, V] {
	nodes = append(nodes, nil)
	copy(nodes[index+1:], nodes[index:])
	nodes[index] = node

	return nodes
}

func collectOrderedValues[K comparable, T cmp.Ordered, V any](nodes []*orderedNode[K, T, V]) []V {
	values := make([]V, len(nodes))
	for index, node := range nodes {
		values[index] = node.value
	}

	return values
}

package concurrent_test

import (
	"sort"
	"sync"
	"testing"

	"github.com/alioth-center/cornerstone/concurrent"
)

type orderedItem struct {
	ID        int
	Timestamp int64
	Name      string
}

func TestRwMap_BasicOperations(t *testing.T) {
	m := concurrent.NewRwMap[string, int]()

	if got := m.Len(); got != 0 {
		t.Fatalf("initial len = %d, want 0", got)
	}

	if v, ok := m.Get("missing"); ok || v != 0 {
		t.Fatalf("get missing = (%v, %v), want (0, false)", v, ok)
	}

	m.Set("a", 1)
	m.Set("b", 2)

	if got := m.Len(); got != 2 {
		t.Fatalf("len after set = %d, want 2", got)
	}

	if v, ok := m.Get("a"); !ok || v != 1 {
		t.Fatalf("get a = (%v, %v), want (1, true)", v, ok)
	}

	m.Delete("a")
	if _, ok := m.Get("a"); ok {
		t.Fatalf("key a should be deleted")
	}
	if got := m.Len(); got != 1 {
		t.Fatalf("len after delete = %d, want 1", got)
	}

	m.Clear()
	if got := m.Len(); got != 0 {
		t.Fatalf("len after clear = %d, want 0", got)
	}
}

func TestRwMap_RangeEachKeysClone(t *testing.T) {
	m := concurrent.NewRwMap[int, string]()
	m.Set(1, "one")
	m.Set(2, "two")
	m.Set(3, "three")

	visitedByRange := make(map[int]string)
	rangeCount := 0
	m.Range(func(k int, v string) bool {
		visitedByRange[k] = v
		rangeCount++
		return true
	})
	if rangeCount != 3 {
		t.Fatalf("range count = %d, want 3", rangeCount)
	}

	eachCount := 0
	visitedByEach := make(map[int]string)
	m.Each(func(k int, v string) {
		visitedByEach[k] = v
		eachCount++
	})
	if eachCount != 3 {
		t.Fatalf("each count = %d, want 3", eachCount)
	}

	keys := m.Keys()
	sort.Ints(keys)
	wantKeys := []int{1, 2, 3}
	for i, k := range wantKeys {
		if keys[i] != k {
			t.Fatalf("keys[%d]=%d, want %d", i, keys[i], k)
		}
	}

	clone := m.Clone()
	if len(clone) != 3 {
		t.Fatalf("clone len = %d, want 3", len(clone))
	}
	clone[4] = "four"
	if _, ok := m.Get(4); ok {
		t.Fatalf("modifying clone should not affect original map")
	}
}

func TestRwMap_RangeStopEarly(t *testing.T) {
	m := concurrent.NewRwMap[int, int]()
	for i := 0; i < 10; i++ {
		m.Set(i, i)
	}

	count := 0
	m.Range(func(k, v int) bool {
		count++
		return false
	})

	if count != 1 {
		t.Fatalf("range stop early count = %d, want 1", count)
	}
}

func TestRwMap_ConcurrentAccess(t *testing.T) {
	m := concurrent.NewRwMap[int, int]()

	const workers = 20
	const perWorker = 200

	var wg sync.WaitGroup
	wg.Add(workers)

	for w := 0; w < workers; w++ {
		w := w
		go func() {
			defer wg.Done()
			base := w * perWorker
			for i := 0; i < perWorker; i++ {
				k := base + i
				m.Set(k, k)
				if v, ok := m.Get(k); !ok || v != k {
					t.Errorf("get(%d)=(%d,%v), want (%d,true)", k, v, ok, k)
				}
			}
		}()
	}
	wg.Wait()

	if got := m.Len(); got != workers*perWorker {
		t.Fatalf("len after concurrent writes = %d, want %d", got, workers*perWorker)
	}

	var readWG sync.WaitGroup
	readWG.Add(workers)
	for w := 0; w < workers; w++ {
		w := w
		go func() {
			defer readWG.Done()
			base := w * perWorker
			for i := 0; i < perWorker; i++ {
				k := base + i
				if v, ok := m.Get(k); !ok || v != k {
					t.Errorf("concurrent read get(%d)=(%d,%v), want (%d,true)", k, v, ok, k)
				}
			}
		}()
	}
	readWG.Wait()
}

func TestRwMap_Replace(t *testing.T) {
	m := concurrent.NewRwMap[string, int]()
	m.Set("stale-a", 1)
	m.Set("stale-b", 2)

	m.Replace(map[string]int{"x": 10, "y": 20, "z": 30})

	if got := m.Len(); got != 3 {
		t.Fatalf("len after replace = %d, want 3", got)
	}

	for _, stale := range []string{"stale-a", "stale-b"} {
		if v, ok := m.Get(stale); ok {
			t.Fatalf("get(%q) = (%d, true) after replace, want a miss", stale, v)
		}
	}

	want := map[string]int{"x": 10, "y": 20, "z": 30}
	for key, wantValue := range want {
		if v, ok := m.Get(key); !ok || v != wantValue {
			t.Fatalf("get(%q) = (%v, %v), want (%d, true)", key, v, ok, wantValue)
		}
	}

	keys := m.Keys()
	sort.Strings(keys)
	if len(keys) != 3 || keys[0] != "x" || keys[1] != "y" || keys[2] != "z" {
		t.Fatalf("keys after replace = %v, want [x y z]", keys)
	}

	values := m.Values()
	sort.Ints(values)
	if len(values) != 3 || values[0] != 10 || values[1] != 20 || values[2] != 30 {
		t.Fatalf("values after replace = %v, want [10 20 30]", values)
	}

	clone := m.Clone()
	if len(clone) != 3 || clone["x"] != 10 || clone["y"] != 20 || clone["z"] != 30 {
		t.Fatalf("clone after replace = %v, want map[x:10 y:20 z:30]", clone)
	}
}

func TestRwMap_ReplaceClonesInput(t *testing.T) {
	m := concurrent.NewRwMap[int, string]()

	input := map[int]string{1: "one", 2: "two"}
	m.Replace(input)

	input[1] = "mutated"
	input[3] = "three"

	if v, ok := m.Get(1); !ok || v != "one" {
		t.Fatalf("get(1) = (%v, %v), want (one, true): replacing must copy its input", v, ok)
	}
	if v, ok := m.Get(3); ok {
		t.Fatalf("get(3) = (%v, true), want a miss: replacing must copy its input", v)
	}
	if got := m.Len(); got != 2 {
		t.Fatalf("len = %d, want 2", got)
	}

	m.Set(4, "four")
	if v, ok := input[4]; ok {
		t.Fatalf("source map holds %q for key 4, want it untouched by the map's own writes", v)
	}
}

func TestRwMap_ReplaceEmptyAndNil(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input map[string]int
	}{
		{name: "empty", input: map[string]int{}},
		{name: "nil", input: nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := concurrent.NewRwMap[string, int]()
			m.Set("a", 1)
			m.Set("b", 2)

			m.Replace(tc.input)

			if got := m.Len(); got != 0 {
				t.Fatalf("len after replace = %d, want 0", got)
			}
			if v, ok := m.Get("a"); ok {
				t.Fatalf("get(a) = (%v, true) after replace, want a miss", v)
			}

			m.Set("c", 3)
			if v, ok := m.Get("c"); !ok || v != 3 {
				t.Fatalf("get(c) after set = (%v, %v), want (3, true): the map must stay writable", v, ok)
			}
			if got := m.Len(); got != 1 {
				t.Fatalf("len after set = %d, want 1", got)
			}
		})
	}
}

func TestRwMap_ReplaceIsAtomic(t *testing.T) {
	const (
		generations = 2
		perGen      = 1000
		readers     = 8
		readsEach   = 2000
	)

	snapshots := make([]map[int]int, generations)
	for g := range snapshots {
		snapshots[g] = make(map[int]int, perGen)
		for i := 0; i < perGen; i++ {
			key := g*perGen + i
			snapshots[g][key] = key
		}
	}

	m := concurrent.NewRwMap[int, int]()

	stop := make(chan struct{})
	var replacerWG sync.WaitGroup
	replacerWG.Add(1)
	go func() {
		defer replacerWG.Done()
		for g := 0; ; g++ {
			select {
			case <-stop:
				return
			default:
				m.Replace(snapshots[g%generations])
			}
		}
	}()

	var readWG sync.WaitGroup
	readWG.Add(readers)
	for r := 0; r < readers; r++ {
		r := r
		go func() {
			defer readWG.Done()
			for i := 0; i < readsEach; i++ {
				key := (r*readsEach + i) % (generations * perGen)
				if v, ok := m.Get(key); ok && v != key {
					t.Errorf("concurrent get(%d) = (%d, true), want (%d, true)", key, v, key)
				}
				if got := m.Len(); got != 0 && got != perGen {
					t.Errorf("concurrent len = %d, want 0 or %d: replace must swap atomically", got, perGen)
				}
			}
		}()
	}
	readWG.Wait()

	close(stop)
	replacerWG.Wait()

	if got := m.Len(); got != perGen {
		t.Fatalf("len after concurrent replaces = %d, want %d", got, perGen)
	}
}

func TestRwSlice_BasicOperations(t *testing.T) {
	s := concurrent.NewRwSlice[int]()

	if got := s.Len(); got != 0 {
		t.Fatalf("initial len = %d, want 0", got)
	}
	if v, ok := s.Last(); ok || v != 0 {
		t.Fatalf("last on empty = (%v, %v), want (0, false)", v, ok)
	}

	if v, ok := s.Get(0); ok || v != 0 {
		t.Fatalf("get missing = (%v, %v), want (0, false)", v, ok)
	}

	s.Append(1, 2, 3)
	if got := s.Len(); got != 3 {
		t.Fatalf("len after append = %d, want 3", got)
	}

	if v, ok := s.Get(1); !ok || v != 2 {
		t.Fatalf("get(1) = (%v, %v), want (2, true)", v, ok)
	}
	if v, ok := s.Last(); !ok || v != 3 {
		t.Fatalf("last after append = (%v, %v), want (3, true)", v, ok)
	}

	if ok := s.Set(1, 20); !ok {
		t.Fatalf("set(1) should succeed")
	}
	if v, ok := s.Get(1); !ok || v != 20 {
		t.Fatalf("get(1) after set = (%v, %v), want (20, true)", v, ok)
	}

	if ok := s.Set(10, 100); ok {
		t.Fatalf("set(10) should fail")
	}

	if v, ok := s.Delete(1); !ok || v != 20 {
		t.Fatalf("delete(1) = (%v, %v), want (20, true)", v, ok)
	}

	if got := s.Len(); got != 2 {
		t.Fatalf("len after delete = %d, want 2", got)
	}

	if v, ok := s.Delete(10); ok || v != 0 {
		t.Fatalf("delete(10) = (%v, %v), want (0, false)", v, ok)
	}
	if v, ok := s.Last(); !ok || v != 3 {
		t.Fatalf("last after delete = (%v, %v), want (3, true)", v, ok)
	}

	clone := s.Clone()
	if len(clone) != 2 || clone[0] != 1 || clone[1] != 3 {
		t.Fatalf("clone = %v, want [1 3]", clone)
	}
	clone[0] = 999
	if v, ok := s.Get(0); !ok || v != 1 {
		t.Fatalf("modifying clone should not affect original, get(0) = (%v, %v)", v, ok)
	}

	s.Clear()
	if got := s.Len(); got != 0 {
		t.Fatalf("len after clear = %d, want 0", got)
	}
	if v, ok := s.Last(); ok || v != 0 {
		t.Fatalf("last after clear = (%v, %v), want (0, false)", v, ok)
	}
}

func TestRwSlice_RangeEachStopEarly(t *testing.T) {
	s := concurrent.NewRwSlice[string]()
	s.Append("a", "b", "c")

	rangeVisited := make([]string, 0, 3)
	s.Range(func(i int, value string) bool {
		rangeVisited = append(rangeVisited, value)
		return i < 1
	})
	if len(rangeVisited) != 2 || rangeVisited[0] != "a" || rangeVisited[1] != "b" {
		t.Fatalf("range visited = %v, want [a b]", rangeVisited)
	}

	eachVisited := make([]string, 0, 3)
	s.Each(func(i int, value string) {
		eachVisited = append(eachVisited, value)
	})
	if len(eachVisited) != 3 || eachVisited[0] != "a" || eachVisited[1] != "b" || eachVisited[2] != "c" {
		t.Fatalf("each visited = %v, want [a b c]", eachVisited)
	}
}

func TestRwSlice_ConcurrentAccess(t *testing.T) {
	s := concurrent.NewRwSlice[int]()

	const workers = 20
	const perWorker = 200
	total := workers * perWorker

	for i := 0; i < total; i++ {
		s.Append(0)
	}

	var wg sync.WaitGroup
	wg.Add(workers)

	for w := 0; w < workers; w++ {
		w := w
		go func() {
			defer wg.Done()
			base := w * perWorker
			for i := 0; i < perWorker; i++ {
				idx := base + i
				if ok := s.Set(idx, idx); !ok {
					t.Errorf("set(%d) failed", idx)
					continue
				}
				if v, ok := s.Get(idx); !ok || v != idx {
					t.Errorf("get(%d)=(%d,%v), want (%d,true)", idx, v, ok, idx)
				}
			}
		}()
	}
	wg.Wait()

	if got := s.Len(); got != total {
		t.Fatalf("len after concurrent writes = %d, want %d", got, total)
	}

	var readWG sync.WaitGroup
	readWG.Add(workers)
	for w := 0; w < workers; w++ {
		w := w
		go func() {
			defer readWG.Done()
			base := w * perWorker
			for i := 0; i < perWorker; i++ {
				idx := base + i
				if v, ok := s.Get(idx); !ok || v != idx {
					t.Errorf("concurrent read get(%d)=(%d,%v), want (%d,true)", idx, v, ok, idx)
				}
			}
		}()
	}
	readWG.Wait()
}

func TestOrderedMap_BasicQueries(t *testing.T) {
	m := concurrent.NewOrderedMap[int, int64, orderedItem](
		func(item orderedItem) int { return item.ID },
		func(item orderedItem) int64 { return item.Timestamp },
	)

	items := []orderedItem{
		{ID: 1, Timestamp: 30, Name: "thirty"},
		{ID: 2, Timestamp: 10, Name: "ten"},
		{ID: 3, Timestamp: 20, Name: "twenty"},
		{ID: 4, Timestamp: 40, Name: "forty"},
	}
	for _, item := range items {
		if err := m.Set(item.ID, item); err != nil {
			t.Fatalf("set(%d) error = %v", item.ID, err)
		}
	}

	if got := m.Len(); got != 4 {
		t.Fatalf("len = %d, want 4", got)
	}

	got, ok := m.Get(3)
	if !ok || got.Name != "twenty" {
		t.Fatalf("get(3) = (%v, %v), want ({3 20 twenty}, true)", got, ok)
	}

	before := m.Before(35, 2)
	if len(before) != 2 || before[0].ID != 3 || before[1].ID != 1 {
		t.Fatalf("before(35,2) = %v, want IDs [3 1]", before)
	}

	after := m.After(15, 2)
	if len(after) != 2 || after[0].ID != 3 || after[1].ID != 1 {
		t.Fatalf("after(15,2) = %v, want IDs [3 1]", after)
	}

	visited := make([]int, 0, 4)
	m.RangeByOrder(func(item orderedItem) bool {
		visited = append(visited, item.ID)
		return true
	})
	if len(visited) != 4 || visited[0] != 2 || visited[1] != 3 || visited[2] != 1 || visited[3] != 4 {
		t.Fatalf("range by order = %v, want [2 3 1 4]", visited)
	}
}

func TestOrderedMap_DuplicateOrderStable(t *testing.T) {
	m := concurrent.NewOrderedMap[int, int64, orderedItem](
		func(item orderedItem) int { return item.ID },
		func(item orderedItem) int64 { return item.Timestamp },
	)

	items := []orderedItem{
		{ID: 1, Timestamp: 10, Name: "first"},
		{ID: 2, Timestamp: 10, Name: "second"},
		{ID: 3, Timestamp: 10, Name: "third"},
	}
	for _, item := range items {
		if err := m.Set(item.ID, item); err != nil {
			t.Fatalf("set(%d) error = %v", item.ID, err)
		}
	}

	got := m.Before(11, 10)
	if len(got) != 3 || got[0].ID != 1 || got[1].ID != 2 || got[2].ID != 3 {
		t.Fatalf("before(11,10) = %v, want IDs [1 2 3]", got)
	}
}

func TestOrderedMap_UpdateReorders(t *testing.T) {
	m := concurrent.NewOrderedMap[int, int64, orderedItem](
		func(item orderedItem) int { return item.ID },
		func(item orderedItem) int64 { return item.Timestamp },
	)

	for _, item := range []orderedItem{
		{ID: 1, Timestamp: 10},
		{ID: 2, Timestamp: 20},
		{ID: 3, Timestamp: 30},
	} {
		if err := m.Set(item.ID, item); err != nil {
			t.Fatalf("set(%d) error = %v", item.ID, err)
		}
	}

	if err := m.Set(2, orderedItem{ID: 2, Timestamp: 25}); err != nil {
		t.Fatalf("update error = %v", err)
	}

	got := m.After(10, 10)
	if len(got) != 2 || got[0].ID != 2 || got[1].ID != 3 {
		t.Fatalf("after(10,10) = %v, want IDs [2 3]", got)
	}
}

func TestOrderedMap_DeleteClearAndBoundaries(t *testing.T) {
	m := concurrent.NewOrderedMap[int, int64, orderedItem](
		func(item orderedItem) int { return item.ID },
		func(item orderedItem) int64 { return item.Timestamp },
	)

	for _, item := range []orderedItem{
		{ID: 1, Timestamp: 10},
		{ID: 2, Timestamp: 20},
		{ID: 3, Timestamp: 30},
	} {
		if err := m.Set(item.ID, item); err != nil {
			t.Fatalf("set(%d) error = %v", item.ID, err)
		}
	}

	if got := m.Before(0, 5); len(got) != 0 {
		t.Fatalf("before(0,5) len = %d, want 0", len(got))
	}
	if got := m.After(100, 5); len(got) != 0 {
		t.Fatalf("after(100,5) len = %d, want 0", len(got))
	}
	if got := m.Before(25, 0); len(got) != 0 {
		t.Fatalf("before(25,0) len = %d, want 0", len(got))
	}

	m.Delete(2)
	got := m.After(0, 10)
	if len(got) != 2 || got[0].ID != 1 || got[1].ID != 3 {
		t.Fatalf("after delete = %v, want IDs [1 3]", got)
	}

	m.Clear()
	if got := m.Len(); got != 0 {
		t.Fatalf("len after clear = %d, want 0", got)
	}
	if got := m.After(0, 10); len(got) != 0 {
		t.Fatalf("after clear len = %d, want 0", len(got))
	}
}

func TestOrderedMap_KeyMismatch(t *testing.T) {
	m := concurrent.NewOrderedMap[int, int64, orderedItem](
		func(item orderedItem) int { return item.ID },
		func(item orderedItem) int64 { return item.Timestamp },
	)

	err := m.Set(1, orderedItem{ID: 2, Timestamp: 10})
	if err != concurrent.ErrOrderedMapKeyMismatch {
		t.Fatalf("set mismatch error = %v, want %v", err, concurrent.ErrOrderedMapKeyMismatch)
	}
	if got := m.Len(); got != 0 {
		t.Fatalf("len after mismatch = %d, want 0", got)
	}
}

func newBenchmarkOrderedMap(size int) concurrent.OrderedMap[int, int64, orderedItem] {
	m := concurrent.NewOrderedMap[int, int64, orderedItem](
		func(item orderedItem) int { return item.ID },
		func(item orderedItem) int64 { return item.Timestamp },
	)
	for i := 0; i < size; i++ {
		if err := m.Set(i, orderedItem{ID: i, Timestamp: int64(i)}); err != nil {
			panic(err)
		}
	}

	return m
}

func BenchmarkRwMap_Set(b *testing.B) {
	m := concurrent.NewRwMap[int, int]()
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		m.Set(i, i)
	}
}

func BenchmarkRwMap_Get_Hit(b *testing.B) {
	m := concurrent.NewRwMap[int, int]()
	for i := range 100000 {
		m.Set(i, i)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = m.Get(i % 100000)
	}
}

func BenchmarkRwMap_Get_Miss(b *testing.B) {
	m := concurrent.NewRwMap[int, int]()
	for i := 0; i < 100000; i++ {
		m.Set(i, i)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = m.Get(i + 200000)
	}
}

func BenchmarkRwMap_MixedParallel(b *testing.B) {
	m := concurrent.NewRwMap[int, int]()
	for i := range 100000 {
		m.Set(i, i)
	}

	b.ReportAllocs()
	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		local := 0
		for pb.Next() {
			local++
			if local%4 == 0 {
				m.Set(local%100000, local)
			} else {
				_, _ = m.Get(local % 100000)
			}
		}
	})
}

func BenchmarkRwMap_Replace(b *testing.B) {
	const size = 1000

	src := make(map[int]int, size)
	for i := 0; i < size; i++ {
		src[i] = i
	}

	m := concurrent.NewRwMap[int, int]()
	m.Replace(src)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		m.Replace(src)
	}
}

func BenchmarkRwMap_ReplaceParallel(b *testing.B) {
	const size = 1000

	src := make(map[int]int, size)
	for i := 0; i < size; i++ {
		src[i] = i
	}

	m := concurrent.NewRwMap[int, int]()
	m.Replace(src)

	b.ReportAllocs()
	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			m.Replace(src)
		}
	})
}

func BenchmarkOrderedMap_Set(b *testing.B) {
	m := concurrent.NewOrderedMap[int, int64, orderedItem](
		func(item orderedItem) int { return item.ID },
		func(item orderedItem) int64 { return item.Timestamp },
	)
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if err := m.Set(i, orderedItem{ID: i, Timestamp: int64(i)}); err != nil {
			b.Fatalf("set(%d) error = %v", i, err)
		}
	}
}

func BenchmarkOrderedMap_Get_Hit(b *testing.B) {
	m := newBenchmarkOrderedMap(100000)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = m.Get(i % 100000)
	}
}

func BenchmarkOrderedMap_Before(b *testing.B) {
	m := newBenchmarkOrderedMap(100000)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = m.Before(int64(i%100000), 64)
	}
}

func BenchmarkOrderedMap_After(b *testing.B) {
	m := newBenchmarkOrderedMap(100000)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = m.After(int64(i%100000), 64)
	}
}

func BenchmarkOrderedMap_UpdateReorder(b *testing.B) {
	m := newBenchmarkOrderedMap(100000)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		key := i % 100000
		if err := m.Set(key, orderedItem{
			ID:        key,
			Timestamp: int64(100000 + i),
		}); err != nil {
			b.Fatalf("update(%d) error = %v", key, err)
		}
	}
}

func BenchmarkOrderedMap_MixedParallel(b *testing.B) {
	m := newBenchmarkOrderedMap(100000)

	b.ReportAllocs()
	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		local := 0
		for pb.Next() {
			local++
			key := local % 100000
			switch local % 4 {
			case 0:
				if err := m.Set(key, orderedItem{
					ID:        key,
					Timestamp: int64(100000 + local),
				}); err != nil {
					b.Fatalf("set(%d) error = %v", key, err)
				}
			case 1:
				_, _ = m.Get(key)
			case 2:
				_ = m.Before(int64(key), 32)
			default:
				_ = m.After(int64(key), 32)
			}
		}
	})
}

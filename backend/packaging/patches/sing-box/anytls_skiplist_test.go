package skiplist

import (
	"github.com/sagernet/sing/common"
	"testing"
)

func TestOpenBoxAnyTLSLowMemorySkiplist(t *testing.T) {
	s := NewSkipList[int, int]()
	if common.LowMemory && s.rander != nil {
		t.Fatal("low-memory pool retained a private RNG")
	}
	for i := 9999; i >= 0; i-- {
		s.Insert(i, i*2)
	}
	for i := 0; i < 10000; i++ {
		v := s.Find(i)
		if v == nil || *v != i*2 {
			t.Fatalf("wrong value for %d", i)
		}
	}
	i := 0
	for it := s.Iterate(); it.IsNotEnd(); it.MoveToNext() {
		if it.Key() != i {
			t.Fatalf("out of order: %d at %d", it.Key(), i)
		}
		i++
	}
	for i := 0; i < 10000; i++ {
		if !s.Remove(i) {
			t.Fatalf("missing %d", i)
		}
	}
	if !s.IsEmpty() {
		t.Fatal("pool did not empty")
	}
}

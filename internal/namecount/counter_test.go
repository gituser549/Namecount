package namecount

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestCountOneStoresAndIncrementsName(t *testing.T) {
	var counts sync.Map

	for i := 0; i < 3; i++ {
		if err := CountOne("Анна", &counts); err != nil {
			t.Fatalf("CountOne returned error: %v", err)
		}
	}

	raw, ok := counts.Load("Анна")
	if !ok {
		t.Fatal("expected name to be stored")
	}

	got := raw.(*atomic.Int64).Load()
	if got != 3 {
		t.Fatalf("count = %d, want 3", got)
	}
}

func TestCountOneRejectsInvalidName(t *testing.T) {
	var counts sync.Map

	err := CountOne("Anna", &counts)
	if err == nil {
		t.Fatal("expected invalid name error")
	}

	if _, ok := counts.Load("Anna"); ok {
		t.Fatal("invalid name was stored")
	}
}

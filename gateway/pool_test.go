package gateway

import (
	"fmt"
	"reflect"
	"testing"
)

func newTestPool(t *testing.T, n int) *pool {
	t.Helper()
	targets := make([]string, n)
	for i := range targets {
		targets[i] = fmt.Sprintf("http://localhost:%d", 9000+i)
	}
	p, err := newPool(targets)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TesNextRotates(t *testing.T) {
	p := newTestPool(t, 3)

	var got []string
	for i := 0; i < 6; i++ {
		got = append(got, p.next().url.Port())
	}

	want := []string{"9000", "9001", "9002", "9000", "9001", "9002"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestNextSkipsDeadBackend(t *testing.T) {
	p := newTestPool(t, 3)
	p.backends[1].alive.Store(false)

	for i := 0; i < 6; i++ {
		if p.next().url.Port() == "9001" {
			t.Fatal("next() returned a dead backend")
		}
	}
}

func TestNextReturnsNilWhenAllDown(t *testing.T) {
	p := newTestPool(t, 2)
	for _, b := range p.backends {
		b.alive.Store(false)
	}

	if p.next() != nil {
		t.Fatal("expected nil when every backend is down")
	}
}

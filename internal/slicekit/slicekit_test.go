package slicekit

import "testing"

func TestFilterIndependent(t *testing.T) {
	src := []int{1, 2, 3, 4, 5}
	got := Filter(src, func(v int) bool { return v%2 == 0 })
	if len(got) != 2 || got[0] != 2 || got[1] != 4 {
		t.Fatalf("filter=%v", got)
	}
	got = append(got, 99, 100, 101)
	if src[0] != 1 || src[2] != 3 || src[4] != 5 {
		t.Fatalf("src mutated: %v", src)
	}
}

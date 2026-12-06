package mapper

import "testing"

func TestMapSliceReturnsEmptySliceForNil(t *testing.T) {
	var input []int
	got := MapSlice(input, func(v int) string { return string(rune('0' + v)) })
	if got == nil {
		t.Fatal("MapSlice(nil) must return an empty slice, not nil")
	}
	if len(got) != 0 {
		t.Fatalf("MapSlice(nil) = %v, want empty", got)
	}
}

func TestMapSliceMapsInOrder(t *testing.T) {
	got := MapSlice([]int{1, 2, 3}, func(v int) int { return v * 2 })
	want := []int{2, 4, 6}
	if len(got) != len(want) {
		t.Fatalf("MapSlice() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("MapSlice()[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestMapPtrPreservesNil(t *testing.T) {
	var input *string
	if got := MapPtr(input, func(v string) int { return len(v) }); got != nil {
		t.Fatalf("MapPtr(nil) = %v, want nil", got)
	}
}

func TestMapPtrMapsValue(t *testing.T) {
	value := "abcd"
	got := MapPtr(&value, func(v string) int { return len(v) })
	if got == nil || *got != 4 {
		t.Fatalf("MapPtr() = %v, want 4", got)
	}
}

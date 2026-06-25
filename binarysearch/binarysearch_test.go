package binarysearch

import "testing"

func TestSearch(t *testing.T) {
	tests := []struct {
		name   string
		arr    []int
		target int
		want   int
	}{
		{"found at middle", []int{1, 3, 5, 7, 9}, 5, 2},
		{"found at start", []int{1, 3, 5, 7, 9}, 1, 0},
		{"found at end", []int{1, 3, 5, 7, 9}, 9, 4},
		{"not found", []int{1, 3, 5, 7, 9}, 4, -1},
		{"empty slice", []int{}, 1, -1},
		{"single element found", []int{42}, 42, 0},
		{"single element not found", []int{42}, 99, -1},
		{"two elements found first", []int{1, 2}, 1, 0},
		{"two elements found second", []int{1, 2}, 2, 1},
		{"negative numbers", []int{-10, -5, 0, 5, 10}, -5, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Search(tt.arr, tt.target)
			if got != tt.want {
				t.Errorf("Search(%v, %d) = %d, want %d", tt.arr, tt.target, got, tt.want)
			}
		})
	}
}

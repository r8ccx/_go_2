
package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{name: "zero size", size: 0},
		{name: "negative size", size: -10},
		{name: "positive size", size: 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := generateRandomElements(tt.size)

			expectedSize := tt.size
			if expectedSize < 0 {
				expectedSize = 0
			}

			if len(data) != expectedSize {
				t.Fatalf("expected size %d, got %d", expectedSize, len(data))
			}

			for _, value := range data {
				if value <= 0 {
					t.Fatalf("expected a positive number, got %d", value)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "empty", data: nil, want: 0},
		{name: "one element", data: []int{7}, want: 7},
		{name: "ordered", data: []int{1, 3, 2}, want: 3},
		{name: "negative values", data: []int{-5, -2, -9}, want: -2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Fatalf("maximum() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "empty", data: nil, want: 0},
		{name: "smaller than chunks", data: []int{-5, -2, -9}, want: -2},
		{name: "seven elements", data: []int{1, 2, 3, 4, 5, 6, 7}, want: 7},
		{name: "exact chunks", data: []int{1, 9, 3, 8, 2, 7, 4, 6}, want: 9},
		{name: "nine elements", data: []int{1, 20, 3, 40, 5, 60, 7, 80, 100}, want: 100},
		{name: "not divisible", data: []int{1, 20, 3, 40, 5, 60, 7, 80, 9, 100, 11}, want: 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxChunks(tt.data); got != tt.want {
				t.Fatalf("maxChunks() = %d, want %d", got, tt.want)
			}
		})
	}
}

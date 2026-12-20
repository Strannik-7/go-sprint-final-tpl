package main

import (
	"math/rand"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{name: "zero size", size: 0},
		{name: "negative size", size: -5},
		{name: "single element", size: 1},
		{name: "many elements", size: 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			elements := generateRandomElements(tt.size)

			expectedLen := max(tt.size, 0)
			if len(elements) != expectedLen {
				t.Fatalf("generateRandomElements(%d) returned %d elements, want %d", tt.size, len(elements), expectedLen)
			}

			for i, value := range elements {
				if value <= 0 {
					t.Fatalf("element %d = %d, want positive value", i, value)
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
		{name: "nil slice", data: nil, want: 0},
		{name: "empty slice", data: []int{}, want: 0},
		{name: "single element", data: []int{42}, want: 42},
		{name: "maximum at start", data: []int{9, 3, 5}, want: 9},
		{name: "maximum at end", data: []int{3, 5, 9}, want: 9},
		{name: "maximum in middle", data: []int{3, 9, 5}, want: 9},
		{name: "repeated maximum", data: []int{7, 7, 7}, want: 7},
		{name: "large values", data: []int{1, 1_000_000_000, 999_999_999}, want: 1_000_000_000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum(%v) = %d, want %d", tt.data, got, tt.want)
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
		{name: "nil slice", data: nil, want: 0},
		{name: "empty slice", data: []int{}, want: 0},
		{name: "single element", data: []int{5}, want: 5},
		{name: "fewer elements than chunks", data: []int{4, 8, 2}, want: 8},
		{name: "length equal to chunks", data: []int{1, 2, 3, 4, 5, 6, 7, 8}, want: 8},
		{name: "length with remainder", data: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}, want: 11},
		{name: "maximum in last chunk", data: []int{1, 1, 1, 1, 1, 1, 1, 1, 1, 100}, want: 100},
		{name: "maximum in first chunk", data: []int{100, 1, 1, 1, 1, 1, 1, 1, 1, 1}, want: 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxChunks(tt.data); got != tt.want {
				t.Errorf("maxChunks(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunksMatchesMaximum(t *testing.T) {
	const size = 100_003

	rng := rand.New(rand.NewSource(1))
	data := make([]int, size)
	for i := range data {
		data[i] = rng.Intn(maxElementValue) + 1
	}

	if got, want := maxChunks(data), maximum(data); got != want {
		t.Errorf("maxChunks() = %d, want %d", got, want)
	}
}

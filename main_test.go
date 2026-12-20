package main

import (
	"math"
	"math/rand"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name    string
		size    int
		wantLen int
	}{
		{name: "нулевой размер", size: 0, wantLen: 0},
		{name: "отрицательный размер", size: -10, wantLen: 0},
		{name: "один элемент", size: 1, wantLen: 1},
		{name: "небольшой слайс", size: 100, wantLen: 100},
		{name: "большой слайс", size: 1_000_000, wantLen: 1_000_000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if len(got) != tt.wantLen {
				t.Fatalf("len(generateRandomElements(%d)) = %d, want %d", tt.size, len(got), tt.wantLen)
			}

			for i, value := range got {
				if value <= 0 {
					t.Fatalf("generateRandomElements(%d)[%d] = %d, want positive value", tt.size, i, value)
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
		{name: "nil-слайс", data: nil, want: 0},
		{name: "пустой слайс", data: []int{}, want: 0},
		{name: "один элемент", data: []int{42}, want: 42},
		{name: "максимум в начале", data: []int{100, 5, 12, 3}, want: 100},
		{name: "максимум в середине", data: []int{1, 50, 100, 20, 3}, want: 100},
		{name: "максимум в конце", data: []int{1, 2, 3, 4, 55}, want: 55},
		{name: "одинаковые элементы", data: []int{7, 7, 7, 7}, want: 7},
		{name: "нули", data: []int{0, 0, 0}, want: 0},
		{name: "отрицательные числа", data: []int{-45, -70, -15, -43, -12}, want: -12},
		{name: "положительные и отрицательные", data: []int{-10, 0, 10, -5}, want: 10},
		{name: "минимальное значение int", data: []int{math.MinInt, math.MinInt}, want: math.MinInt},
		{name: "максимальное значение int", data: []int{math.MinInt, math.MaxInt, 0}, want: math.MaxInt},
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
		{name: "nil-слайс", data: nil, want: 0},
		{name: "пустой слайс", data: []int{}, want: 0},
		{name: "один элемент", data: []int{15}, want: 15},
		{name: "меньше CHUNKS элементов", data: []int{3, 9, 1, 7, 2}, want: 9},
		{name: "меньше CHUNKS, отрицательные числа", data: []int{-5, -2, -9}, want: -2},
		{name: "ровно CHUNKS элементов", data: []int{1, 2, 3, 4, 5, 6, 7, 8}, want: 8},
		{name: "максимум в первом срезе", data: []int{777, 2, 3, 4, 5, 6, 7, 8, 9, 10}, want: 777},
		{name: "максимум в хвосте", data: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 999}, want: 999},
		{
			name: "отрицательные числа",
			data: []int{-80, -70, -60, -50, -40, -30, -20, -10, -90, -100, -110, -120, -130, -140, -150, -160},
			want: -10,
		},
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
	rng := rand.New(rand.NewSource(1))

	for size := 0; size <= 100; size++ {
		data := make([]int, size)
		for i := range data {
			data[i] = rng.Intn(1000) + 1
		}

		want := maximum(data)
		if got := maxChunks(data); got != want {
			t.Fatalf("maxChunks(%v) = %d, want %d", data, got, want)
		}
	}
}

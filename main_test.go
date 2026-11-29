package main

import (
	"reflect"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name    string
		size    int
		wantLen int
	}{
		{name: "нулевой размер", size: 0, wantLen: 0},
		{name: "отрицательный размер", size: -5, wantLen: 0},
		{name: "один элемент", size: 1, wantLen: 1},
		{name: "небольшой слайс", size: 100, wantLen: 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if len(got) != tt.wantLen {
				t.Fatalf("generateRandomElements(%d): длина слайса %d, ожидается %d",
					tt.size, len(got), tt.wantLen)
			}
			for i, value := range got {
				if value <= 0 {
					t.Errorf("generateRandomElements(%d): элемент с индексом %d равен %d, ожидается положительное число",
						tt.size, i, value)
					break
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name  string
		slice []int
		want  int
	}{
		{name: "пустой слайс", slice: []int{}, want: 0},
		{name: "nil-слайс", slice: nil, want: 0},
		{name: "один элемент", slice: []int{42}, want: 42},
		{name: "максимум в начале", slice: []int{9, 3, 5}, want: 9},
		{name: "максимум в конце", slice: []int{3, 5, 9}, want: 9},
		{name: "максимум в середине", slice: []int{3, 9, 5}, want: 9},
		{name: "дубликаты максимума", slice: []int{7, 7, 7}, want: 7},
		{name: "большие значения", slice: []int{1, 2_000_000_000, 3}, want: 2_000_000_000},
		{name: "все отрицательные", slice: []int{-9, -3, -5}, want: -3},
		{name: "один отрицательный элемент", slice: []int{-7}, want: -7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.slice)
			if got != tt.want {
				t.Errorf("maximum(%v) = %d, ожидается %d", tt.slice, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name  string
		slice []int
		want  int
	}{
		{name: "пустой слайс", slice: []int{}, want: 0},
		{name: "nil-слайс", slice: nil, want: 0},
		{name: "один элемент", slice: []int{5}, want: 5},
		{name: "длина меньше CHUNKS", slice: []int{3, 8, 1}, want: 8},
		{name: "длина равна CHUNKS", slice: []int{1, 5, 9, 2, 8, 3, 7, 4}, want: 9},
		{name: "длина не делится на CHUNKS", slice: []int{10, 2, 30, 4, 50, 6, 70, 8, 99, 11}, want: 99},
		{name: "все отрицательные", slice: []int{-10, -2, -30, -4, -50, -6, -70, -8, -99, -11}, want: -2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.slice)
			if got != tt.want {
				t.Errorf("maxChunks(%v) = %d, ожидается %d", tt.slice, got, tt.want)
			}
		})
	}
}

func TestMaxChunksMatchesMaximum(t *testing.T) {
	sizes := []int{0, 1, 7, 8, 9, 100, 10_001}
	for _, size := range sizes {
		data := generateRandomElements(size)
		if got, want := maxChunks(data), maximum(data); got != want {
			t.Errorf("size %d: maxChunks = %d, maximum = %d — результаты расходятся", size, got, want)
		}
	}
}

func TestGenerateRandomElementsIsRandom(t *testing.T) {
	a := generateRandomElements(100)
	b := generateRandomElements(100)
	if reflect.DeepEqual(a, b) {
		t.Error("два слайса случайных чисел совпали — генерация не случайна")
	}
}

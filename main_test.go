package main

// Пишите тесты в этом файле

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{name: "positive size", size: 10},
		{name: "zero size", size: 0},
		{name: "single element", size: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := generateRandomElements(tt.size)
			assert.Len(t, data, tt.size)
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{name: "empty slice", data: []int{}, expected: 0},
		{name: "nil slice", data: nil, expected: 0},
		{name: "single element", data: []int{5}, expected: 5},
		{name: "multiple elements", data: []int{3, 7, 2, 9, 4}, expected: 9},
		{name: "all equal", data: []int{6, 6, 6}, expected: 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.data)
			assert.Equal(t, tt.expected, result)
		})
	}
}

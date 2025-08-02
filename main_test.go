package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		expected int
	}{
		{"Zero size", 0, 0},
		{"Positive size", 10, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)
			if len(result) != tt.expected {
				t.Errorf("generateRandomElements(%d) returned slice of length %d, expected %d",
					tt.size, len(result), tt.expected)
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{"Empty slice", []int{}, 0},
		{"Single element", []int{5}, 5},
		{"Multiple elements", []int{3, 1, 4, 1, 5, 9, 2, 6, 5}, 9},
		{"Negative numbers", []int{-1, -5, -2, -8}, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.input)
			if result != tt.expected {
				t.Errorf("maximum(%v) = %d, want %d", tt.input, result, tt.expected)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{"Empty slice", []int{}, 0},
		{"Single element", []int{5}, 5},
		{"Multiple elements", []int{3, 1, 4, 1, 5, 9, 2, 6, 5}, 9},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maxChunks(tt.input)
			if result != tt.expected {
				t.Errorf("maxChunks(%v) = %d, want %d", tt.input, result, tt.expected)
			}
		})
	}

	t.Run("Large slice", func(t *testing.T) {
		data := generateRandomElements(1000)
		expected := maximum(data)
		result := maxChunks(data)
		if result != expected {
			t.Errorf("maxChunks(%v) = %d, want %d", data, result, expected)
		}
	})
}

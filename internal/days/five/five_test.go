package five

import (
	"testing"

	"github.com/MatPardoe/adventOfCodeLibrary/parsing"
	"github.com/stretchr/testify/assert"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		output int
	}{
		{
			name:   "example",
			input:  parsing.ReadInput("resources/example.txt"),
			output: 4268,
		},
		{
			name:   "question",
			input:  parsing.ReadInput("resources/input.txt"),
			output: 16122,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Part1(tt.input)
			assert.Equal(t, tt.output, result)
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		output int
	}{
		{
			name:   "example",
			input:  parsing.ReadInput("resources/example.txt"),
			output: 35332647,
		},
		{
			name:   "question",
			input:  parsing.ReadInput("resources/input.txt"),
			output: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Part2(tt.input)
			assert.Equal(t, tt.output, result)
		})
	}
}

func TestPress(t *testing.T) {
	tests := []struct {
		name   string
		input  int
		output int
		b      button
	}{
		{
			name:   "A from 0",
			input:  0,
			output: 3,
			b:      appending{value: "3"},
		},
		{
			name:   "A from 3",
			input:  3,
			output: 33,
			b:      appending{value: "3"},
		},
		{
			name:   "* from 0",
			input:  0,
			output: 0,
			b:      multiply{value: 11}, // technically my parsing doesn't handle this as it assumes it will only be between 0 and 9 (inclusive), however based on the example and my input that assumption is fine
		},
		{
			name:   "* from 123",
			input:  123,
			output: 1353,
			b:      multiply{value: 11},
		},
		{
			name:   "* from 123",
			input:  123,
			output: 1353,
			b:      multiply{value: 11},
		},
		{
			name:   "/ from 118",
			input:  118,
			output: 16,
			b:      divide{value: 7},
		},
		{
			name:   "/ from 16",
			input:  16,
			output: 2,
			b:      divide{value: 7},
		},
		{
			name:   "A->B from 101",
			input:  101,
			output: 808,
			b:      conversion{from: "1", to: "8"},
		},
		{
			name:   "A->B from 0",
			input:  0,
			output: 8,
			b:      conversion{from: "0", to: "8"},
		},
		{
			name:   "Octal from 123",
			input:  123,
			output: 173,
			b:      octal{},
		},
		{
			name:   "Octal from 173",
			input:  173,
			output: 255,
			b:      octal{},
		},
		{
			name:   "Delete from 26",
			input:  26,
			output: 2,
			b:      delete{},
		},
		{
			name:   "Delete from 2",
			input:  2,
			output: 0,
			b:      delete{},
		},
		{
			name:   "Delete from 0",
			input:  0,
			output: 0,
			b:      delete{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.b.press(tt.input)
			assert.Equal(t, tt.output, result)
		})
	}
}

// benchmarking
var r int // used to avoid compiler optimisation

func BenchmarkPart1(b *testing.B) {
	benchmarks := []struct {
		name  string
		input string
	}{
		{
			name:  "example",
			input: parsing.ReadInput("resources/example.txt"),
		},
		{
			name:  "question",
			input: parsing.ReadInput("resources/input.txt"),
		},
	}
	var result int
	for _, tt := range benchmarks {
		b.Run(tt.name, func(b *testing.B) {
			for b.Loop() {
				result = Part1(tt.input)
			}
		})
		r = result
	}
	r = result
}

func BenchmarkPart2(b *testing.B) {
	benchmarks := []struct {
		name  string
		input string
	}{
		{
			name:  "example",
			input: parsing.ReadInput("resources/example.txt"),
		},
		{
			name:  "question",
			input: parsing.ReadInput("resources/input.txt"),
		},
	}
	var result int
	for _, tt := range benchmarks {
		b.Run(tt.name, func(b *testing.B) {
			for b.Loop() {
				result = Part2(tt.input)
			}
		})
		r = result
	}
	r = result
}

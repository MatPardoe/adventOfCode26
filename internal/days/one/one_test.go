package one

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
			output: 186276,
		},
		{
			name:   "question",
			input:  parsing.ReadInput("resources/input.txt"),
			output: 76923790,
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
			output: 193050,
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

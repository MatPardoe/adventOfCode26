package four

import (
	"strings"

	"github.com/MatPardoe/adventOfCodeLibrary/parsing"
)

func Part1(input string) int {
	barcodes := parsing.ParseByLine(input, func(s string) string { return s })
	sum := 0
	for _, barcode := range barcodes {
		sum = sum + identifyShortestSequence(barcode)
	}
	return sum
}

func identifyShortestSequence(barcode string) int {
	barcodeSlice := parsing.ParseByValue(barcode, "", func(s string) string { return s })
	for i := 1; i < len(barcode); i++ {
		sequence := make([]string, i)
		copy(sequence, barcodeSlice[:i]) // full copy to prevent us modifying the underlying barcodeSlice
		if match(sequence, barcodeSlice) {
			return i
		}
	}
	return len(barcode)
}

func match(sequence, barcode []string) bool {
	for count, value := range barcode {
		if value == sequence[count%len(sequence)] || value == "?" {
			continue
		}
		if sequence[count%len(sequence)] == "?" {
			sequence[count%len(sequence)] = value
			continue
		}
		return false
	}
	return true
}

func Part2(input string) int {
	barcode := strings.Join(parsing.ParseByLine(input, func(s string) string { return s }), "")
	return identifyShortestSequence(barcode)
}

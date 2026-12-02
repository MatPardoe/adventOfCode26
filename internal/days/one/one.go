package one

import "github.com/MatPardoe/adventOfCodeLibrary/parsing"

func Part1(input string) int {
	counts := make(map[int]int)
	for _, i := range parsing.ParseByLine(input, parsing.PanicIfNotInt) {
		counts[i]++
	}
	var count1, val1, count2, val2, count3, val3 int
	for value, count := range counts {
		if count > count3 {
			count3 = count
			val3 = value
		}
		if count3 > count2 {
			tempCount := count3
			count3 = count2
			count2 = tempCount
			tempVal := val3
			val3 = val2
			val2 = tempVal
		}
		if count2 > count1 {
			tempCount := count2
			count2 = count1
			count1 = tempCount
			tempVal := val2
			val2 = val1
			val1 = tempVal
		}
	}
	return val1 * val2 * val3
}

func Part2(input string) int {
	counts := make(map[int]int)
	max := 0
	for _, i := range parsing.ParseByLine(input, parsing.PanicIfNotInt) {
		counts[i]++
		max++
	}
	var count1, val1, count2, val2, count3, val3 int
	count1 = max
	count2 = max
	count3 = max
	for value, count := range counts {
		if count < count3 {
			count3 = count
			val3 = value
		}
		if count3 < count2 {
			tempCount := count3
			count3 = count2
			count2 = tempCount
			tempVal := val3
			val3 = val2
			val2 = tempVal
		}
		if count2 < count1 {
			tempCount := count2
			count2 = count1
			count1 = tempCount
			tempVal := val2
			val2 = val1
			val1 = tempVal
		}
	}
	return val1 * val2 * val3
}

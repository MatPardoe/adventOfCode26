package two

import "github.com/MatPardoe/adventOfCodeLibrary/parsing"

var conversion = map[string]int{
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

func Part1(input string) int {
	input = "r" + input // adding r to designate our starting location
	colours := parsing.ParseByValue(input, "", func(s string) string { return s })
	distanceCovered := 0
	for i := range len(colours) - 1 {
		distanceCovered = distanceCovered + getMovement(colours[i], colours[i+1])
	}
	return distanceCovered
}

func getMovement(current, next string) int {
	// conversion map assumes you are starting on "r"
	// if you aren't you can take away where you currently are to pretend that you are starting on "r"
	// if you are moving less than one you need to loop round again so add 6
	movement := conversion[next] - conversion[current]
	if movement < 1 {
		movement = movement + 6
	}
	return movement
}

func Part2(input string) int {
	colours := parsing.ParseByValue(input, "", func(s string) string { return s })
	colourCounts := make(map[string]int)
	for _, colour := range colours {
		colourCounts[colour] = colourCounts[colour] + 1
	}

	distanceCovered := 0
	currentColour := "r"
	for {
		distanceCovered = distanceCovered + 6*colourCounts[currentColour]
		colourCounts[currentColour] = 0

		options := make([]string, 0)
		for _, c := range []string{"r", "o", "y", "g", "b", "v"} {
			if colourCounts[c] > 0 {
				options = append(options, c)
			}
		}

		if len(options) == 0 {
			break
		}

		largestDistance := 0
		var largestColour string
		for _, option := range options {
			distance := getMovement(currentColour, option)
			if distance > largestDistance {
				largestDistance = distance
				largestColour = option
			}
		}

		distanceCovered = distanceCovered + largestDistance
		colourCounts[largestColour] = colourCounts[largestColour] - 1
		currentColour = largestColour
	}
	return distanceCovered
}

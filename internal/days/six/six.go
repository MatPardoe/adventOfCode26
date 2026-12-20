package six

import "github.com/MatPardoe/adventOfCodeLibrary/parsing"

func Part1(input string) int {
	lines := parsing.ParseByLine(input, func(s string) string { return s })
	connections := make(map[int][]int)
	for _, line := range lines {
		processLine(line, connections)
	}

	currentPoint := 0 // find a corner to start with, they will only be connected to two other connections
	for point, connectedPoints := range connections {
		if len(connectedPoints) == 2 { // we've found a corner
			currentPoint = point
			break
		}
	}

	// build a top line (actual orientation doesn't matter)
	topLine := []int{currentPoint}
	currentPoint = connections[currentPoint][0] // again it doesn't matter which way we go to generate a line

	for { // while we haven't hit another corner
		potentialNextPoints := connections[currentPoint]
		if len(potentialNextPoints) == 2 { // we've hit a corner
			topLine = append(topLine, currentPoint)
			break
		}
		nextPoint := 0
		for _, potentialNextPoint := range potentialNextPoints {
			if len(connections[potentialNextPoint]) < 4 && potentialNextPoint != topLine[len(topLine)-1] {
				nextPoint = potentialNextPoint
				break
			}
		}
	}

	// once we have got a full topLine we can go to the middle of it (and to one side of it to keep the line straight) to generate a middle line, once we have that we just take the one in the middle of it

	return 0
}

func processLine(line string, connections map[int][]int) {
	// unless it is proved wrong I am going to assume that each connection is only shown once, if that isn't the case I will need to do some more processing in this function to remove duplicates
	temp := parsing.ParseByValue(line, "-", func(s string) string { return s })
	side1 := parsing.PanicIfNotInt(temp[0])
	side2 := parsing.ParseByValue(temp[1], ",", parsing.PanicIfNotInt)
	value, ok := connections[side1]
	if ok {
		connections[side1] = append(value, side2...)
	} else {
		connections[side1] = side2
	}

	for _, val := range side2 {
		value, ok := connections[val]
		if ok {
			connections[val] = append(value, side1)
		} else {
			connections[val] = []int{side1}
		}
	}
}

func Part2(input string) int {
	return 0
}

package three

import (
	"github.com/MatPardoe/adventOfCodeLibrary/grid"
	"github.com/MatPardoe/adventOfCodeLibrary/parsing"
)

func Part1(input string) int {
	forest := parsing.ParseByLine(input, func(line string) []bool {
		return parsing.ParseByValue(line, "", func(s string) bool { return s == "#" })
	})

	squareCount := 0
	for row := range forest {
		for col := range forest[0] {
			if forest[row][col] {
				squareCount = squareCount + findSquares(forest, row, col)
			}
		}
	}
	return squareCount
}

func findSquares(forest [][]bool, topLeftRow, topLeftCol int) int {
	squareCount := 0
	for i := 1; topLeftRow+i < len(forest) && topLeftCol+i < len(forest[0]); i++ {
		if forest[topLeftRow][topLeftCol] && forest[topLeftRow+i][topLeftCol] &&
			forest[topLeftRow][topLeftCol+i] && forest[topLeftRow+i][topLeftCol+i] {
			squareCount++
		}
	}
	return squareCount
}

func Part2(input string) int {
	forest := parsing.ParseByLine(input, func(line string) []bool {
		return parsing.ParseByValue(line, "", func(s string) bool { return s == "#" })
	})

	squareCount := 0
	for row := range forest {
		for col := range forest[0] {
			if forest[row][col] {
				squareCount = squareCount + findSquaresIncludingRotations(forest, row, col)
			}
		}
	}
	return squareCount
}

func findSquaresIncludingRotations(forest [][]bool, topLeftRow, topLeftCol int) int {
	squareCount := 0
	for i := 1; i < len(forest) && i < len(forest[0]); i++ { // we have had to go wider than in part one because ones that start out of bounds could end up in bounds
		for j := 0; j < i; j++ {
			one := grid.Location{Row: topLeftRow, Col: topLeftCol}                    // pivot, initially top left
			two := grid.Location{Row: topLeftRow + i - j, Col: topLeftCol - j}        // initially bottom left, swings upwards and left
			three := grid.Location{Row: topLeftRow + j, Col: topLeftCol + i - j}      // initially top right, swings downwards and left
			four := grid.Location{Row: topLeftRow + i, Col: topLeftCol + i - (2 * j)} // initially bottom right, swings across at double the pace to go from bottom right to bottom left
			if !(grid.IsInGrid(forest, one) && grid.IsInGrid(forest, two) &&
				grid.IsInGrid(forest, three) && grid.IsInGrid(forest, four)) {
				continue // depnding on which one it is, it could come back in range so continue rather than break
			}
			if forest[one.Row][one.Col] && forest[two.Row][two.Col] &&
				forest[three.Row][three.Col] && forest[four.Row][four.Col] {
				squareCount++
			}
		}
	}
	return squareCount
}

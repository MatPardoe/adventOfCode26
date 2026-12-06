package five

import (
	"fmt"
	"strings"

	"github.com/MatPardoe/adventOfCodeLibrary/parsing"
)

type button interface {
	press(int) int
}

func Part1(input string) int {
	buttons := parsing.ParseByValue(input, " ", create_button)
	valuesReached := make(map[int]struct{})

	for _, b1 := range buttons {
		output := b1.press(0)
		valuesReached[output] = struct{}{}
		for _, b2 := range buttons {
			output2 := b2.press(output)
			valuesReached[output2] = struct{}{}
			for _, b3 := range buttons {
				output3 := b3.press(output2)
				valuesReached[output3] = struct{}{}
			}
		}
	}

	sum := 0
	for value := range valuesReached {
		sum = sum + value
	}
	return sum
}

func create_button(input string) button {
	if input == "[bksp]" {
		return delete{}
	}
	if input == "[oct]" {
		return octal{}
	}
	inputSlice := parsing.ParseByValue(input, "", func(s string) string { return s })
	if len(inputSlice) == 6 {
		return conversion{from: inputSlice[1], to: inputSlice[4]}
	}
	if inputSlice[1] == "/" {
		return divide{value: parsing.PanicIfNotInt(inputSlice[2])}
	}
	if inputSlice[1] == "*" {
		return multiply{value: parsing.PanicIfNotInt(inputSlice[2])}
	}
	return appending{value: inputSlice[1]}
}

type appending struct {
	value string
}

func (a appending) press(previousValue int) int { // They haven't defined which end you append it to (I would and have assumed the end)
	stringRepresentation := fmt.Sprintf("%d%s", previousValue, a.value)
	// stringRepresentation := fmt.Sprintf("%s%d", a.value, previousValue) // this feels like the wrong way round but I might aswell test it
	return parsing.PanicIfNotInt(stringRepresentation)
}

type multiply struct {
	value int
}

func (m multiply) press(previousValue int) int {
	return previousValue * m.value
}

type divide struct {
	value int
}

func (d divide) press(previousValue int) int {
	return previousValue / d.value // I think this does rounding correctly (rounding down/truncating)
}

type conversion struct {
	from, to string
}

func (c conversion) press(previousValue int) int {
	stringRepresentation := fmt.Sprintf("%d", previousValue)
	stringRepresentation = strings.ReplaceAll(stringRepresentation, c.from, c.to)
	return parsing.PanicIfNotInt(stringRepresentation)
}

type octal struct{}

func (octal) press(previousValue int) int {
	stringRepresentation := fmt.Sprintf("%o", previousValue)
	return parsing.PanicIfNotInt(stringRepresentation)
}

type delete struct{}

func (delete) press(previousValue int) int {
	return previousValue / 10
}

func Part2(input string) int {
	buttons := parsing.ParseByValue(input, " ", create_button)
	valuesReached := make(map[int]struct{})

	// I was concerned this was going to take far to long, but it seems find (that's just what happens when you get short input)
	newValues := []int{0}
	for len(newValues) > 0 {
		valuesFound := []int{}
		// for each new value that we have seen what value we get for each possible button
		for _, b := range buttons {
			for _, newValue := range newValues {
				value := b.press(newValue)
				if value < 10000 {
					valuesFound = append(valuesFound, value)
				}
			}
		}

		newValues = []int{}
		// if any of the values we reached are new values that we haven't reached before they are new values
		for _, value := range valuesFound {
			_, ok := valuesReached[value]
			if !ok {
				valuesReached[value] = struct{}{}
				newValues = append(newValues, value)
			}
		}
	}

	sum := 0
	for value := range valuesReached {
		sum = sum + value
	}
	return sum
}

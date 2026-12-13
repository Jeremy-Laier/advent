package main

import (
	_ "embed"
	"strings"
)

//go:embed input.txt
var fileBytes []byte

func main() {
	var input string

	for line := range strings.Lines(string(fileBytes)) {
		input = strings.TrimSpace(string(line))
	}

	println("pt1: ", pt1(input))
	println("pt2: ", pt1(pt2(strings.Split(input, ""))))
}

func pt1(input string) int {
	// repeating pattern of
	// red, orange, yellow, green, blue, violet
	// r,   o,      y,      g,     b,    v
	//      1,                     3(4),
	//                             6(10), 1(11),
	//                             5(16),

	// travel distance = target index - starting index + (6 - target index if have to loop)?
	// have to loop = if target index < starting index
	// if have to loop, starting index + len ( starting index)

	// if blue to orange => (6 - 5) + 1 + 'o'(1)? => 1 + 1 + 1 => 3
	// if blue to blue => (6-5) + 1 + 'b'(4) => 1 + 1 + 4 => 6
	// if x to Y =>
	disMap := map[string]int{
		"r": 0,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	}

	curInd := 0
	steps := 0

	for _, b := range input {
		steps += calcDistance(curInd, b)

		curInd = disMap[string(b)]
	}

	return steps
}

func pt2(input []string) string {
	/**
		pt 2 is to rearrange the given string into an maximal distance travelled

		rybryb -> rrbbyy -> 32
		vrvbvg -> rvvvbg -> 33

	  groovyyoyo -> ... -> 55
		roygbvroygbvroygbv -> ... -> 103
	*/

	rearranged := []string{}

	// for each element in the input,
	// find the next largest distance and add it to the next elem in the list
	// we can move around all of them
	// the first element should be distance from 'r'
	curInd := 0

	breakoutIndex := 0
	for {
		if breakoutIndex == len(input) {
			break
		}

		farthest := -1
		var farthestWP string
		replacementIndx := -1

		for i := 0; i < len(input); i++ {
			if input[i] == "Z" {
				continue
			}
			dis := calcDistance(curInd, rune(input[i][0]))
			if dis > farthest {
				farthest = dis
				farthestWP = input[i]
				replacementIndx = i
			}

		}

		input[replacementIndx] = "Z"

		rearranged = append(rearranged, farthestWP)

		breakoutIndex++
	}

	return strings.Join(rearranged, "")
}

func calcDistance(curInd int, b rune) int {
	disMap := map[string]int{
		"r": 0,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	}

	tarInd := disMap[string(b)]
	if curInd < tarInd {
		// if the current index is less than the target, we just walk to it
		return tarInd - curInd
	} else if curInd == tarInd {
		return 6
	} else if curInd > tarInd {
		return 6 - curInd + tarInd
	}

	panic("unreachable code")
}

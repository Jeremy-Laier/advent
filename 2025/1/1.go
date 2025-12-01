package main

import (
	"fmt"
	"strconv"
)

var test_input []string = []string{
	"L68",
	"L30",
	"R48",
	"L5",
	"R60",
	"L55",
	"L1",
	"L99",
	"R14",
	"L82",
}

func main() {
	fmt.Println(pt1(test_input))
}

func pt1(input []string) int {
	start_position := 50

	for _, instruction := range input {
		fmt.Println(instruction)

		rotation := string(instruction[0])

		d1 := string(instruction[1])
		d2 := ""
		if len(instruction) == 3 {
			d2 = string(instruction[2])
		}

		counts, ok := strconv.Atoi(fmt.Sprintf("%s%s", d1, d2))
		if ok != nil {
			panic(fmt.Sprintf("failed to parse into counts %+v", ok))
		}

		if rotation == "L" {
			fmt.Println("start position: ", start_position)
			fmt.Println("rotating left: ", counts)
			start_position -= counts

			if start_position < 0 {
				start_position = 100 + start_position
			}
			if start_position > 99 {
				start_position = 100 - start_position
			}
			fmt.Println("next position: ", start_position)
			continue
		}

		if rotation == "R" {
			fmt.Println("start position: ", start_position)
			fmt.Println("rotating right: ", counts)
			start_position += counts
			if start_position > 99 {
				start_position = 100 - start_position
			}
			if start_position < 0 {
				start_position = 100 + start_position
			}
			fmt.Println("next position: ", start_position)
			continue
		}

	}

	return 0
}

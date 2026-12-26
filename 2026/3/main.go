package main

import (
	"cmp"
	_ "embed"
	"slices"
	"strings"
)

//go:embed input.txt
var fileBytes []byte

func main() {
	var inputGrid [][]string

	for line := range strings.Lines(string(fileBytes)) {
		input := strings.TrimSpace(string(line))
		var row []string
		for _, elem := range input {
			row = append(row, string(elem))
		}

		inputGrid = append(inputGrid, row)
	}

	println("pt 1: ", pt1(inputGrid))
	println("pt 2: ", pt2(inputGrid))
}

func pt1(grid [][]string) int {
	/*
		count number of times a square appears on the board
		#...#
		1....
		2....
		3....
		#...#

		and

		#.###
		.##.#
		##.##
		.#.#.
		.##.#

		have 1

	*/

	// i think i can just iterate through the grid and count going from top left to bottom right 0 to len-1 ascending
	// so check for 1 length squares, then 2 length squares ... until i hit the max length squares
	// dont care if grid is even or not

	squares := 0
	numCols := len(grid)
	for colInd := range grid {
		numRows := len(grid[colInd])
		for rowInd := range grid[colInd] {

			// start from 1, check if there are 4 corners of trees (#)
			i := 1
			for {
				if rowInd+i >= numRows || colInd+i >= numCols {
					break
				}

				tl, tr, bl, br := grid[colInd][rowInd], grid[colInd+i][rowInd], grid[colInd][rowInd+i], grid[colInd+i][rowInd+i]

				if tl == "#" && tr == "#" && bl == "#" && br == "#" {
					squares += 1
				}

				i++
			}
		}
	}

	return squares
}

func pt2(grid [][]string) int {
	/*
		squares can be rotated now.

		.#...
		....#
		.....
		#....
		...#.

		counting from top left, grab four corners of a square,
		then rotate each vertex one orientation, we choose counter clockwise.
		top left is moved -> 0,0 -> 0,1 -> rowInd + 1
		top right is moved  -> 0,4 -> 1,4 -> colInd + 1
		bottom left is moved -> 4,0 -> 3,0 -> colInd -1
		bottom right is moved -> 4,4 -> 4,3 -> rowInd - 1

		top left is 0,0 -> we print that row first...
		top right is 0,4
		bottom left is 4,0
		bottom right is 4,4

		.#...    #...#   top left -> left + 1
		....# -> ..... ->top right-> up   + 1
		.....    .....   bot left -> down + 1
		#....    .....   bot right-> righ + 1
		...#.    #...#

		..#..    #...#   top left -> left + 2
		..... -> ..... ->top right-> up   + 2
		#...#    .....   bot left -> down + 2
		.....    .....   bot right-> righ + 2
		..#..    #...#

		...#.    #...#   top left -> left + 3
		#.... -> ..... ->top right-> up   + 3
		.....    .....   bot left -> down + 3
		....#    .....   bot right-> righ + 3
		.#...    #...#

		#...#    #...#   top left -> left + 4 => break at len(5)-1
		..... -> ..... ->top right-> up   + 4
		.....    .....   bot left -> down + 4
		.....    .....   bot right-> righ + 4
		#...#    #...#



		is valid because it could be rotated in the following way:

		TL: left 1
		TR: up 1
		BL: down 1
		BR: right 1

		problem is how can i dedupe and not count more than once

		only rotate from certain positions? Maybe it is similar in that we can iterate on every position and do the same hard coded rotation l1,u1,d1,r1 and if it works it works ? what if we dont have to dedupe it does it automatically if we iterate in order? we only rotate from one direction and iterate in one direction

	*/

	numCols := len(grid)
	type Square struct {
		x int
		y int
	}

	// ok whatever i did not find the algo to dedupe by design
	// so we UH just make a hashmap where the index is the 4 corners lol
	squares := make(map[[4]Square]bool)

	for colInd := range grid {
		numRows := len(grid[colInd])
		for rowInd := range grid[colInd] {

			// start from 1, check if there are 4 corners of trees (#)
			i := 1
			for {
				if rowInd+i >= numRows || colInd+i >= numCols {
					break
				}

				tl, tr, bl, br := grid[colInd][rowInd], grid[colInd+i][rowInd], grid[colInd][rowInd+i], grid[colInd+i][rowInd+i]

				if tl == "#" && tr == "#" && bl == "#" && br == "#" {
					verteces := []Square{
						{
							x: rowInd,
							y: colInd,
						},
						{

							x: rowInd,
							y: colInd + i,
						},
						{

							x: rowInd + i,
							y: colInd,
						},
						{

							x: rowInd + i,
							y: colInd + i,
						},
					}
					squares[[4]Square(verteces)] = true
				}

				for n := 1; n < len(grid[colInd]); n++ {
					topLeftX, topLeftY := rowInd, colInd
					topRightX, topRightY := rowInd+i, colInd
					bottomLeftX, bottomLeftY := rowInd, colInd+i
					bottomRightX, bottomRightY := rowInd+i, colInd+i

					topLeftX = topLeftX + n
					topRightY = topRightY + n
					bottomLeftY = bottomLeftY - n
					bottomRightX = bottomRightX - n

					if topLeftX < 0 || topLeftX >= numRows {
						break
					}
					if topLeftY < 0 || topLeftY >= numRows {
						break
					}

					if topRightX < 0 || topRightX >= numRows {
						break
					}
					if topRightY < 0 || topRightY >= numRows {
						break
					}

					if bottomLeftX < 0 || bottomLeftX >= numRows {
						break
					}
					if bottomLeftY < 0 || bottomLeftY >= numRows {
						break
					}

					if bottomRightX < 0 || bottomRightX >= numRows {
						break
					}
					if bottomRightY < 0 || bottomRightY >= numRows {
						break
					}

					tl = grid[topLeftY][topLeftX]
					tr = grid[topRightY][topRightX]
					bl = grid[bottomLeftY][bottomLeftX]
					br = grid[bottomRightY][bottomRightX]
					if tl == "#" && tr == "#" && bl == "#" && br == "#" {
						verteces := []Square{
							{
								x: topLeftX,
								y: topLeftY,
							},
							{

								x: topRightX,
								y: topRightY,
							},
							{

								x: bottomLeftX,
								y: bottomLeftY,
							},
							{

								x: bottomRightX,
								y: bottomRightY,
							},
						}

						slices.SortFunc(verteces, func(a, b Square) int {
							if n := cmp.Compare(a.x, b.x); n != 0 {
								return n
							}
							return cmp.Compare(a.y, b.y)

						})
						squares[[4]Square(verteces)] = true
					}
				}
				i++
			}
		}
	}

	return len(squares)
}

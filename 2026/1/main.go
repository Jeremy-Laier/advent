// day 1 pt 1 and pt 2 were the most common 3 items in list
// and 3 least common elemnents in list multipled
// I just did the same func for both and swapped out using reverse
package main

import (
	"cmp"
	_ "embed"
	"fmt"
	"log"
	"maps"
	"slices"
	"strconv"
	"strings"
)

//go:embed pt1.txt
var fileBytes []byte

func main() {
	var contents []int

	for line := range strings.Lines(string(fileBytes)) {
		entry := strings.TrimSpace(string(line))

		n, err := strconv.Atoi(entry)
		if err != nil {
			log.Fatalf("conversion error: %+v", err)
		}
		contents = append(contents, n)
	}

	pt1 := pt1(contents)
	fmt.Printf("\npt 1: %d", pt1)
}

func pt1(li []int) int {
	// take list
	// find 3 most common entries
	// multiple them together
	// return result of multiplication

	hmap := make(map[int]int)

	for i := range li {
		_, ok := hmap[li[i]]
		if !ok {
			hmap[li[i]] = 1
		} else {
			hmap[li[i]] += 1
		}
	}

	fmt.Printf("%+v", hmap)
	sortedHmap := slices.SortedFunc(maps.Keys(hmap), func(a, b int) int {
		return cmp.Compare(hmap[a], hmap[b])
	})

	fmt.Printf("\n%+v", sortedHmap)

	num1, num2, num3 := 1, 1, 1
	for i, k := range sortedHmap {
		if i == 0 {
			num1 = k
		} else if i == 1 {
			num2 = k
		} else if i == 2 {
			num3 = k
		} else {
			break
		}
	}

	return num1 * num2 * num3
}

package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
)

var waypoint = map[rune]int{
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

func main() {

	f, err := os.Open("input.txt")

	if err != nil {
		log.Fatal(err)
	}

	defer f.Close()
	scanner := bufio.NewScanner(f)

	total := 0
	total2 := 0
	for scanner.Scan() {
		values := scanner.Text()
		total = sol1(values)
		ordered := []rune(values)
		hasR := false
		sort.SliceStable(ordered, func(i, j int) bool {
			hasR = hasR || ordered[i] == 'r'
			return waypoint[ordered[i]] > waypoint[ordered[j]]
		})

		total2 = sol1(string(ordered))
		if hasR {
			total2++
		}

	}
	fmt.Println(total, total2)
}

func sol1(values string) int {
	total := 0
	previous := 'r'
	for _, char := range values {
		diff := waypoint[char] - waypoint[previous]
		if diff < 0 {
			total = total + (6 - waypoint[previous]) + waypoint[char]
		} else if diff > 0 {
			total = total - waypoint[previous] + waypoint[char]
		} else {
			total += 6
		}
		previous = char
	}
	return total
}

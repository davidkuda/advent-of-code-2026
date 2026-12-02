package main

import (
	"fmt"
	"os"
)

func main() {
	chars, err := os.ReadFile("./input.txt")
	if err != nil {
		fmt.Printf("could not read input.txt: %v\n", err)
		os.Exit(1)
	}

	sol := travelDistance(chars)

	fmt.Println("travel distance:", sol)
}

// The waypoints appear in a repeating pattern of six colors:
// - red (r)
// - orange (o)
// - yellow (y)
// - green (g)
// - blue (b)
// - violet (v)
//
// The robot starts at a red waypoint.
func travelDistance(chars []byte) int {
	// start at r:
	chars = append([]byte{'r'}, chars...)

	// input can have invisible LF control character (ASCII 10 or 0xA)
	if chars[len(chars)-1] == 10 {
		chars = chars[:len(chars)-1]
	}

	for i, b := range chars {
		switch b {
		case 'r':
			chars[i] = 0
		case 'o':
			chars[i] = 1
		case 'y':
			chars[i] = 2
		case 'g':
			chars[i] = 3
		case 'b':
			chars[i] = 4
		case 'v':
			chars[i] = 5
		default:
			fmt.Printf("bad input, received byte=%v\n", chars[i])
			os.Exit(1)
		}
	}

	left, right := 0, 1

	steps := 0

	var addition int

	for right < len(chars) {
		if chars[left] < chars[right] {
			addition = int(chars[right]) - int(chars[left])
		} else {
			addition = int(chars[right]) - int(chars[left]) + 6
		}

		steps += addition

		left++
		right++
	}

	return steps
}

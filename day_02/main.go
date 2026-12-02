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

	max := maxDistance(chars)
	fmt.Println("max distance:", max)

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

	intRepresentation(chars)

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

func maxDistance(chars []byte) int {
	// start at r:
	chars = append([]byte{'r'}, chars...)

	// input can have invisible LF control character (ASCII 10 or 0xA)
	if chars[len(chars)-1] == 10 {
		chars = chars[:len(chars)-1]
	}

	fmt.Println(string(chars))
	intRepresentation(chars)

	frequency := [6]int{}

	for _, char := range chars {
		frequency[char]++
	}

	fmt.Println("chars:    ", chars)
	fmt.Println("frequency:", frequency)

	var addition, distance int

	// reverse frequency:
	left, right := 0, len(frequency)-1
	for left < right {
		frequency[left], frequency[right] = frequency[right], frequency[left]
		left++
		right--
	}
	// now r is at end

	// first jump from r to next biggest distance:
	// if two r, jump is 6:
	if frequency[5] > 1 {
		addition = 6
	} else {
		for i, val := range frequency {
			if val > 0 {
				addition = 5 - i
				break
			}
		}
	}
	fmt.Printf("first addition: %d\n", addition)
	distance += addition
	frequency[5]--

	fmt.Println("distance so far:", distance)

	fmt.Println("reverse frequency:", frequency)
	var l, r int
	for l < len(frequency) {
		for frequency[l] == 0 {
			l++
		}
		r = l + 1
		for r < len(frequency) && frequency[r] == 0 {
			r++
		}
		if r == len(frequency) {
			break
		}
		// now we have a span that we can add:
		addition = 6 - (r - l)
		fmt.Printf("next addition: %d\n", addition)
		distance += addition
		l = r
	}
	fmt.Println("distance so far:", distance)

	fmt.Println("reverse freqs:", frequency)

	// then, let's cover distance from letter to same letter:

	// consume used chars:
	for i := range frequency {
		if frequency[i] > 0 {
			frequency[i]--
		}
	}
	fmt.Println("reverse freqs:", frequency)

	for _, freq := range frequency {
		distance = distance + freq*6
	}

	return distance
}

// takes letters and represents them as integer from 0 to 5
func intRepresentation(input []byte) {
	for i, b := range input {
		switch b {
		case 'r':
			input[i] = 0
		case 'o':
			input[i] = 1
		case 'y':
			input[i] = 2
		case 'g':
			input[i] = 3
		case 'b':
			input[i] = 4
		case 'v':
			input[i] = 5
		default:
			fmt.Printf("bad input, received byte=%v\n", input[i])
			os.Exit(1)
		}
	}
}

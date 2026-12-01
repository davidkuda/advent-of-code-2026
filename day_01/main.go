package main

import (
	"container/heap"
	"fmt"
	"os"
	"strconv"
)

func main() {
	fmt.Println("Advent of Code 2026, Day 1.")

	chars, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println("could not read file: ", err)
		os.Exit(1)
	}

	nums := make([]int, 0)
	var left, right int
	for right < len(chars) {
		if chars[right] == '\n' || right == len(chars) {
			numByte := chars[left:right]
			numString := string(numByte)
			numInt, err := strconv.Atoi(numString)
			if err != nil {
				fmt.Printf("could not Atoi numString=%s: %v\n", numString, err)
				os.Exit(1)
			}
			nums = append(nums, numInt)

			left = right + 1
		}

		right++
	}

	frequency := [1000]int{}
	for _, num := range nums {
		frequency[num]++
	}

	h := &FreqHeap{}

	for i, n := range frequency {
		f := Freq{i, n}
		heap.Push(h, f)

		if h.Len() > 3 {
			heap.Pop(h)
		}
	}

	fmt.Println("these are the three most frequent numbers:")
	fmt.Println(*h)

	product := (*h)[0].val * (*h)[1].val * (*h)[2].val
	fmt.Println("this is the product of the three numbers:")
	fmt.Println(product)
}

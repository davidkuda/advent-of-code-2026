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

	h := &FreqMinHeap{}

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

	// second star of the day: use a max heap instead:

	maxHeap := &FreqMaxHeap{}

	for i, n := range frequency {
		if n == 0 {
			continue
		}

		f := Freq{i, n}
		heap.Push(maxHeap, f)

		if maxHeap.Len() > 3 {
			heap.Pop(maxHeap)
		}
	}

	fmt.Println("these are the three least frequent numbers:")
	fmt.Println(*maxHeap)

	product2 := (*maxHeap)[0].val * (*maxHeap)[1].val * (*maxHeap)[2].val
	fmt.Println("this is the product of the three numbers:")
	fmt.Println(product2)
}

package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Adjacency List:")
	g := inputToGraph("test_input.txt")
	for i, v := range g.adj {
		fmt.Printf("%4d: %v\n", i, v)
	}

	removals := make(map[int]bool)

	countOfMiddleNodes := 0
	for i, v := range g.adj {
		if len(v) == 2 || len(v) == 3 {
			clear(g.adj[i])
			g.adj[i] = nil
			removals[i] = true
		} else if len(v) == 4 {
			countOfMiddleNodes++
		}
	}

	if countOfMiddleNodes == 1 {
		fmt.Println("We found the middle node of the square:")
		for i, v := range g.adj {
			if len(v) == 4 {
				fmt.Println("the middle node is:", i)
				return
			}
		}
	}

	for _, v := range g.adj {
		for key := range v {
			if removals[key] {
				delete(v, key)
			}
		}
	}

	for i, v := range g.adj {
		fmt.Printf("%4d: %v\n", i, v)
	}
}

type graph struct {
	adj  []map[int]bool
	size int
}

func inputToGraph(inputFile string) *graph {
	b, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Printf("could not read file %s: %v\n", inputFile, err)
		os.Exit(1)
	}

	lines := strings.Split(string(b), "\n")

	g := graph{}
	g.adj = make([]map[int]bool, len(lines)+2)
	for i := range g.adj {
		g.adj[i] = make(map[int]bool)
	}

	for _, line := range lines {
		if len(line) == 0 {
			continue
		}
		// two elements: left ist vertex, right are edges
		split := strings.Split(line, "-")

		vertex, err := strconv.Atoi(split[0])
		if err != nil {
			fmt.Printf("could not convert ascii to int with input=%v: %v\n", split[0], err)
			os.Exit(1)
		}

		for edgeStr := range strings.SplitSeq(split[1], ",") {
			edge, err := strconv.Atoi(edgeStr)
			if err != nil {
				fmt.Printf("could not convert ascii to int with edgeStr=%v: %v\n", edgeStr, err)
				os.Exit(1)
			}
			g.adj[vertex][edge] = true

			// since undirected graph, we need to add the edge to the other vertex, too.
			g.adj[edge][vertex] = true
		}
	}

	return &g
}

package main

import (
	"testing"
)

func TestFindSquares(t *testing.T) {
	var tests = []struct {
		input    [][]byte
		expected int
	}{
		// test 0:
		{
			[][]byte{
				[]byte("#.#"),
				[]byte("..."),
				[]byte(".##"),
				[]byte(".##"),
				[]byte("#.#"),
			},
			1,
		},
		// test 1:
		{
			[][]byte{
				[]byte("#...#"),
				[]byte("....."),
				[]byte("....."),
				[]byte("....."),
				[]byte("#...#"),
			},
			1,
		},
		// test 2:
		{
			[][]byte{
				[]byte(".#..#"),
				[]byte("....."),
				[]byte("....."),
				[]byte(".#..#"),
				[]byte("....."),
			},
			1,
		},
		// test 3:
		{
			[][]byte{
				[]byte("#...#.."),
				[]byte("......."),
				[]byte("..#...#"),
				[]byte("......."),
				[]byte("#...#.."),
				[]byte("......."),
				[]byte("..#...#"),
			},
			2,
		},
		// test 4:
		{
			[][]byte{
				[]byte("#.#.#"),
				[]byte("....."),
				[]byte("#.#.#"),
				[]byte("....."),
				[]byte("#.#.#"),
			},
			5,
		},
		// test 5:
		{
			[][]byte{
				[]byte("#####"),
				[]byte("#####"),
				[]byte("#####"),
				[]byte("#####"),
				[]byte("#####"),
			},
			30,
		},
		// test 6:
		{
			[][]byte{
				[]byte("#.###"),
				[]byte(".##.#"),
				[]byte("##.##"),
				[]byte(".#.#."),
				[]byte(".##.#"),
			},
			1,
		},
	}

	var fail bool

	for i, test := range tests {
		n := findSquares(test.input)
		if n != test.expected {
			fail = true
			t.Logf("test %d: wrong number of squares: got=%d expected=%d", i, n, test.expected)
		} else {
			t.Logf("test %d passed!", i)
		}
	}
	if fail {
		t.Fatal("tests not passed")
	}
}

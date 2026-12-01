package main

type Freq struct {
	val, freq int
}

type FreqHeap []Freq

func (h FreqHeap) Len() int {
    return len(h)
}

func (h FreqHeap) Less(i, j int) bool {
    return h[i].freq < h[j].freq
}

func (h FreqHeap) Swap(i, j int) {
    h[i], h[j] = h[j], h[i]
}

func (h *FreqHeap) Push(x any) {
    *h = append(*h, x.(Freq))
}

func (h *FreqHeap) Pop() any {
    old := *h
    n := len(old)
    x := old[n-1]
    *h = old[:n-1]
    return x
}

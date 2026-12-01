package main

type Freq struct {
	val, freq int
}

type FreqMinHeap []Freq

func (h FreqMinHeap) Len() int {
    return len(h)
}

func (h FreqMinHeap) Less(i, j int) bool {
    return h[i].freq < h[j].freq
}

func (h FreqMinHeap) Swap(i, j int) {
    h[i], h[j] = h[j], h[i]
}

func (h *FreqMinHeap) Push(x any) {
    *h = append(*h, x.(Freq))
}

func (h *FreqMinHeap) Pop() any {
    old := *h
    n := len(old)
    x := old[n-1]
    *h = old[:n-1]
    return x
}

type FreqMaxHeap []Freq

func (h FreqMaxHeap) Len() int {
    return len(h)
}

func (h FreqMaxHeap) Less(i, j int) bool {
    return h[i].freq > h[j].freq
}

func (h FreqMaxHeap) Swap(i, j int) {
    h[i], h[j] = h[j], h[i]
}

func (h *FreqMaxHeap) Push(x any) {
    *h = append(*h, x.(Freq))
}

func (h *FreqMaxHeap) Pop() any {
    old := *h
    n := len(old)
    x := old[n-1]
    *h = old[:n-1]
    return x
}

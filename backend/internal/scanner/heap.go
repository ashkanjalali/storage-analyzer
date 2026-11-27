package scanner

import "container/heap"

type fileHeap []FileInfo

func (h fileHeap) Len() int           { return len(h) }
func (h fileHeap) Less(i, j int) bool { return h[i].Size < h[j].Size }
func (h fileHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *fileHeap) Push(v any)        { *h = append(*h, v.(FileInfo)) }
func (h *fileHeap) Pop() any {
	old := *h
	n := len(old)
	v := old[n-1]
	*h = old[:n-1]
	return v
}

func addLargest(h *fileHeap, item FileInfo, limit int) {
	if limit <= 0 {
		return
	}
	if h.Len() < limit {
		heap.Push(h, item)
		return
	}
	if item.Size > (*h)[0].Size {
		heap.Pop(h)
		heap.Push(h, item)
	}
}

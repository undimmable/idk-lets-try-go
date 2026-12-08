package main

import "fmt"

type Heap struct {
	_heap []int
}

func leftIndex(i int) int {
	return 2 * i + 1
}

func rightIndex(i int) int {
	return 2 * i + 2
}

func parentIndex(i int) int {
	return (i - 1) / 2
}

func (heap *Heap) Push(value int) {
	heap._heap = append(heap._heap, value)
	heap._SiftUp(len(heap._heap) - 1)
}

func (heap *Heap) Pop() int {
	value := heap._heap[0]
	heap._heap[0] = heap._heap[len(heap._heap) - 1]
	heap._heap = heap._heap[:len(heap._heap) - 1]
	heap._SiftDown(0)
	return value
}

func (heap *Heap) _SiftUp(i int) {
	for i > 0 {
		parentIndex := parentIndex(i)
		if heap._heap[i] < heap._heap[parentIndex] {
			heap._heap[i], heap._heap[parentIndex] = heap._heap[parentIndex], heap._heap[i]
			i = parentIndex
		} else {
			break
		}
	}
}

func (heap *Heap) _SiftDown(i int) {
	size := len(heap._heap)
	for {
		smallest := i
		left := leftIndex(i)
		right := rightIndex(i)

		if left < size && heap._heap[left] < heap._heap[smallest] {
			smallest = left
		}
		if right < size && heap._heap[right] < heap._heap[smallest] {
			smallest = right
		}

		if smallest != i {
			heap._heap[i], heap._heap[smallest] = heap._heap[smallest], heap._heap[i]
			i = smallest
		} else {
			break
		}
	}
}

func (heap Heap) Size() int {
	return len(heap._heap)
}

func (heap *Heap) Heapify() {
	startIndex := (len(heap._heap) / 2) - 1
	for i := startIndex; i >= 0; i -- {
		heap._SiftDown(i)
	}
}

func main() {
	heap := Heap{[]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 0, -1, -2, -3, -4, -5, -6, -7, -8}}
	heap.Heapify()
	for i := 0; heap.Size() > 0; i++ {
		value := heap.Pop()
		if value != i - 8 {
			panic(fmt.Sprintf("Expected %d, but got %d instead", i, value))
		}
	}
}

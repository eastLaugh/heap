package heaps

import (
	"cmp"
)

func sinkFunc[E any](arr []E, i int, less func(a, b E) bool) {
	for {
		min_pos := i
		if j := i*2 + 1; j < len(arr) && less(arr[j], arr[min_pos]) {
			min_pos = j
		}

		if j2 := i*2 + 2; j2 < len(arr) && less(arr[j2], arr[min_pos]) {
			min_pos = j2
		}

		if i == min_pos {
			break
		}

		arr[i], arr[min_pos] = arr[min_pos], arr[i]
		i = min_pos

	}
}

func swimFunc[E any](arr []E, i int, less func(a, b E) bool) {
	for {
		fa := (i - 1) / 2
		if i == fa || !less(arr[i], arr[fa]) {
			break
		}

		arr[i], arr[fa] = arr[fa], arr[i]
		i = fa
	}
}

func HeapifyFunc[E any](arr []E, less func(a, b E) bool) {
	for i := len(arr)/2 - 1; i >= 0; i-- {
		sinkFunc(arr, i, less)
	}
}

func Heapify[E cmp.Ordered](arr []E) {
	HeapifyFunc(arr, cmp.Less[E])
}

// This function consumes Slice arr, use like this:
//
//	arr = heaps.Push(arr, x)
func PushFunc[E any](arr []E, x E, less func(a, b E) bool) (ret []E) {
	ret = append(arr, x)
	swimFunc(ret, len(ret)-1, less)
	return
}

func Push[E cmp.Ordered](arr []E, x E) (ret []E) {
	return PushFunc(arr, x, cmp.Less[E])
}

// This function consumes Slice arr, use like this:
//
//	arr = heaps.Pop(arr)
func PopFunc[E any](arr []E, less func(a, b E) bool) (ret []E) {
	end := len(arr) - 1
	arr[0] = arr[end]
	ret = arr[:end]
	sinkFunc(ret, 0, less)
	return
}

func Pop[E cmp.Ordered](arr []E) (ret []E) {
	return PopFunc(arr, cmp.Less[E])
}

func FixFunc[E any](arr []E, i int, less func(a, b E) bool) {
	old := arr[i]
	sinkFunc(arr, i, less)
	if !less(arr[i], old) && !less(old, arr[i]) {
		// sink and swim are idempotent, so we can call them in any order
		swimFunc(arr, i, less)
	}
}

func Fix[E cmp.Ordered](arr []E, i int) {
	FixFunc(arr, i, cmp.Less[E])
}

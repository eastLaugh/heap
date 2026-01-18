package heaps

import (
	"cmp"
)

func Heapify[E cmp.Ordered](arr []E) {
	for i := len(arr)/2 - 1; i >= 0; i-- {
		sink(arr, i)
	}
}

func sink[E cmp.Ordered](arr []E, i int) {
	for {
		min_pos := i
		if j := i*2 + 1; j < len(arr) && arr[j] < arr[min_pos] {
			min_pos = j
		}

		if j2 := i*2 + 2; j2 < len(arr) && arr[j2] < arr[min_pos] {
			min_pos = j2
		}

		if i == min_pos {
			break
		}

		arr[i], arr[min_pos] = arr[min_pos], arr[i]
		i = min_pos

	}
}

func swim[E cmp.Ordered](arr []E, i int) {
	for {
		fa := (i - 1) / 2
		if i == fa || arr[fa] <= arr[i] {
			break
		}

		arr[i], arr[fa] = arr[fa], arr[i]
		i = fa
	}
}

// This function consumes Slice arr, use like this:
//
//	arr = heaps.Push(arr, x)
func Push[E cmp.Ordered](arr []E, x E) (ret []E) {
	ret = append(arr, x)
	swim(ret, len(ret)-1)
	return
}

// This function consumes Slice arr, use like this:
//
//	arr = heaps.Pop(arr)
func Pop[E cmp.Ordered](arr []E) (ret []E) {
	end := len(arr) - 1
	arr[0] = arr[end]
	ret = arr[:end]
	sink(ret, 0)
	return
}

func Fix[E cmp.Ordered](arr []E, i int) {
	old := arr[i]
	sink(arr, i)
	if arr[i] == old {
		// sink and swim are idempotent, so we can call them in any order
		swim(arr, i)
	}
}

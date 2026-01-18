package heaps

import (
	"cmp"
	"math/rand"
	"slices"
	"testing"
)

func verifyHeap[E cmp.Ordered](t *testing.T, arr []E) {
	for i := 0; i < len(arr); i++ {
		left := i*2 + 1
		right := i*2 + 2
		if left < len(arr) && cmp.Compare(arr[i], arr[left]) > 0 {
			t.Errorf("堆性质违反: arr[%d]=%v > arr[%d]=%v", i, arr[i], left, arr[left])
		}
		if right < len(arr) && cmp.Compare(arr[i], arr[right]) > 0 {
			t.Errorf("堆性质违反: arr[%d]=%v > arr[%d]=%v", i, arr[i], right, arr[right])
		}
	}
}

func TestHeapify(t *testing.T) {
	tests := []struct {
		name string
		arr  []int
	}{
		{"空数组", []int{}},
		{"单元素", []int{1}},
		{"两元素", []int{2, 1}},
		{"已排序升序", []int{1, 2, 3, 4, 5}},
		{"已排序降序", []int{5, 4, 3, 2, 1}},
		{"随机数组", []int{3, 1, 4, 1, 5, 9, 2, 6}},
		{"重复元素", []int{3, 3, 3, 3, 3}},
		{"大数组", []int{9, 8, 7, 6, 5, 4, 3, 2, 1, 0, 10, 11, 12, 13, 14, 15}},
		{"负数", []int{-5, -1, -3, -2, -4}},
		{"混合正负", []int{5, -3, 0, -1, 2, -4}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			arr := make([]int, len(tt.arr))
			copy(arr, tt.arr)
			Heapify(arr)
			verifyHeap(t, arr)
		})
	}
}

func TestHeapifyLarge(t *testing.T) {
	arr := make([]int, 1000)
	for i := range arr {
		arr[i] = rand.Intn(10000)
	}
	Heapify(arr)
	verifyHeap(t, arr)
}

func TestHeapifyString(t *testing.T) {
	arr := []string{"banana", "apple", "cherry", "date", "elderberry"}
	Heapify(arr)
	verifyHeap(t, arr)
}

func TestPush(t *testing.T) {
	tests := []struct {
		name        string
		initial     []int
		push        int
		expectedMin int
	}{
		{"空堆推入", []int{}, 5, 5},
		{"单元素堆推入更小", []int{3}, 1, 1},
		{"单元素堆推入更大", []int{1}, 5, 1},
		{"堆推入最小", []int{2, 3, 4}, 1, 1},
		{"堆推入最大", []int{1, 2, 3}, 10, 1},
		{"堆推入中间值", []int{1, 5, 7}, 3, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			arr := make([]int, len(tt.initial))
			copy(arr, tt.initial)
			Heapify(arr)
			arr = Push(arr, tt.push)
			verifyHeap(t, arr)
			if len(arr) != len(tt.initial)+1 {
				t.Errorf("期望长度%d，实际%d", len(tt.initial)+1, len(arr))
			}
			if arr[0] != tt.expectedMin {
				t.Errorf("期望最小值%d，实际%d", tt.expectedMin, arr[0])
			}
		})
	}
}

func TestPushMany(t *testing.T) {
	var arr []int
	for i := 0; i < 100; i++ {
		arr = Push(arr, rand.Intn(1000))
		verifyHeap(t, arr)
	}
	if len(arr) != 100 {
		t.Errorf("期望长度100，实际%d", len(arr))
	}
}

func TestPop(t *testing.T) {
	tests := []struct {
		name        string
		arr         []int
		expectedMin int
	}{
		{"单元素", []int{1}, 1},
		{"两元素", []int{1, 2}, 1},
		{"多元素", []int{1, 3, 2, 5, 4}, 1},
		{"重复元素", []int{1, 1, 1, 2, 2}, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			arr := make([]int, len(tt.arr))
			copy(arr, tt.arr)
			Heapify(arr)

			originalLen := len(arr)
			min := arr[0]
			if min != tt.expectedMin {
				t.Errorf("期望最小值%d，实际%d", tt.expectedMin, min)
			}

			arr = Pop(arr)
			if len(arr) != originalLen-1 {
				t.Errorf("期望长度%d，实际%d", originalLen-1, len(arr))
			}
			verifyHeap(t, arr)
		})
	}
}

func TestPopAll(t *testing.T) {
	arr := []int{5, 2, 8, 1, 9, 3, 7, 4, 6}
	Heapify(arr)

	var popped []int
	for len(arr) > 0 {
		popped = append(popped, arr[0])
		arr = Pop(arr)
		verifyHeap(t, arr)
	}

	if !slices.IsSorted(popped) {
		t.Errorf("弹出序列未排序: %v", popped)
	}
}

func TestPushPopSequence(t *testing.T) {
	var arr []int

	// 依次推入元素
	pushSeq := []int{5, 2, 8, 1, 9, 3, 7, 4, 6, 0, 10}
	for _, v := range pushSeq {
		arr = Push(arr, v)
		verifyHeap(t, arr)
	}

	// 依次弹出，验证每次弹出的是最小值
	sorted := make([]int, len(pushSeq))
	copy(sorted, pushSeq)
	slices.Sort(sorted)

	for i, exp := range sorted {
		if len(arr) == 0 {
			t.Errorf("堆已空，但期望还有元素")
			break
		}
		min := arr[0]
		if min != exp {
			t.Errorf("第%d次弹出: 期望%d，实际%d", i+1, exp, min)
		}
		arr = Pop(arr)
		verifyHeap(t, arr)
	}

	if len(arr) != 0 {
		t.Errorf("所有元素弹出后，堆应为空，但还有%d个元素", len(arr))
	}
}

func TestPushPopInterleaved(t *testing.T) {
	var arr []int

	// 混合推入和弹出
	arr = Push(arr, 5)
	arr = Push(arr, 2)
	arr = Push(arr, 8)
	verifyHeap(t, arr)

	arr = Pop(arr) // 弹出2
	verifyHeap(t, arr)
	if arr[0] != 5 {
		t.Errorf("弹出后最小值应为5，实际%d", arr[0])
	}

	arr = Push(arr, 1)
	arr = Push(arr, 9)
	verifyHeap(t, arr)
	if arr[0] != 1 {
		t.Errorf("推入1后最小值应为1，实际%d", arr[0])
	}

	arr = Pop(arr) // 弹出1
	arr = Pop(arr) // 弹出5
	verifyHeap(t, arr)
	if arr[0] != 8 {
		t.Errorf("弹出后最小值应为8，实际%d", arr[0])
	}
}

func TestHeapSort(t *testing.T) {
	arr := []int{64, 34, 25, 12, 22, 11, 90, 88, 76, 50, 42}
	Heapify(arr)

	var sorted []int
	for len(arr) > 0 {
		sorted = append(sorted, arr[0])
		arr = Pop(arr)
	}

	if !slices.IsSorted(sorted) {
		t.Errorf("堆排序失败: %v", sorted)
	}
}

func TestEmptyPop(t *testing.T) {
	arr := []int{1}
	arr = Pop(arr)
	if len(arr) != 0 {
		t.Errorf("弹出最后一个元素后应为空，实际长度%d", len(arr))
	}
}

func TestFix(t *testing.T) {
	tests := []struct {
		name        string
		arr         []int
		index       int
		newValue    int
		description string
	}{
		{"修改根节点变小", []int{5, 3, 4, 1, 2}, 0, 0, "根节点变小应向上移动"},
		{"修改根节点变大", []int{1, 3, 4, 5, 2}, 0, 10, "根节点变大应向下移动"},
		{"修改中间节点变小", []int{1, 3, 4, 5, 2, 6, 7}, 2, 0, "中间节点变小应向上移动"},
		{"修改中间节点变大", []int{1, 2, 3, 4, 5, 6, 7}, 1, 10, "中间节点变大应向下移动"},
		{"修改叶子节点变小", []int{1, 3, 4, 5, 2, 6, 7}, 4, 0, "叶子节点变小应向上移动"},
		{"修改叶子节点变大", []int{1, 2, 3, 4, 5, 6, 7}, 6, 10, "叶子节点变大应向下移动"},
		{"修改为相同值", []int{1, 3, 4, 5, 2}, 2, 4, "值不变应保持堆性质"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			arr := make([]int, len(tt.arr))
			copy(arr, tt.arr)
			Heapify(arr)
			verifyHeap(t, arr)

			arr[tt.index] = tt.newValue
			Fix(arr, tt.index)
			verifyHeap(t, arr)
		})
	}
}

func TestFixRoot(t *testing.T) {
	arr := []int{1, 3, 2, 5, 4, 6, 7}
	Heapify(arr)
	verifyHeap(t, arr)

	// 修改根节点为更大的值
	arr[0] = 10
	Fix(arr, 0)
	verifyHeap(t, arr)
	if arr[0] != 2 {
		t.Errorf("修复后根节点应为2，实际%d", arr[0])
	}
}

func TestFixLeaf(t *testing.T) {
	arr := []int{1, 3, 2, 5, 4, 6, 7}
	Heapify(arr)
	verifyHeap(t, arr)

	// 修改叶子节点为更小的值
	arr[6] = 0
	Fix(arr, 6)
	verifyHeap(t, arr)
	if arr[0] != 0 {
		t.Errorf("修复后根节点应为0，实际%d", arr[0])
	}
}

func TestFixMiddle(t *testing.T) {
	arr := []int{1, 5, 3, 7, 9, 4, 6, 8, 10}
	Heapify(arr)
	verifyHeap(t, arr)

	// 修改中间节点
	arr[1] = 0
	Fix(arr, 1)
	verifyHeap(t, arr)
	if arr[0] != 0 {
		t.Errorf("修复后根节点应为0，实际%d", arr[0])
	}

	arr[1] = 20
	Fix(arr, 1)
	verifyHeap(t, arr)
}

func TestFixMultiple(t *testing.T) {
	arr := []int{10, 20, 30, 40, 50, 60, 70}
	Heapify(arr)
	verifyHeap(t, arr)

	// 连续修改多个位置
	arr[3] = 5
	Fix(arr, 3)
	verifyHeap(t, arr)

	arr[2] = 1
	Fix(arr, 2)
	verifyHeap(t, arr)

	arr[1] = 100
	Fix(arr, 1)
	verifyHeap(t, arr)
}

func TestFixLarge(t *testing.T) {
	arr := make([]int, 100)
	for i := range arr {
		arr[i] = rand.Intn(1000)
	}
	Heapify(arr)
	verifyHeap(t, arr)

	// 随机修改几个位置
	for i := 0; i < 10; i++ {
		idx := rand.Intn(len(arr))
		newVal := rand.Intn(2000)
		arr[idx] = newVal
		Fix(arr, idx)
		verifyHeap(t, arr)
	}
}

func TestFixString(t *testing.T) {
	arr := []string{"apple", "banana", "cherry", "date", "elderberry"}
	Heapify(arr)
	verifyHeap(t, arr)

	arr[2] = "aaa"
	Fix(arr, 2)
	verifyHeap(t, arr)
	if arr[0] != "aaa" {
		t.Errorf("修复后根节点应为'aaa'，实际%s", arr[0])
	}
}

func BenchmarkFix_Root(b *testing.B) {
	arr := make([]int, 1000)
	for i := range arr {
		arr[i] = rand.Intn(10000)
	}
	Heapify(arr)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		arr[0] = 10000
		Fix(arr, 0)
	}
}

func BenchmarkFix_Leaf(b *testing.B) {
	arr := make([]int, 1000)
	for i := range arr {
		arr[i] = rand.Intn(10000)
	}
	Heapify(arr)
	leafIdx := len(arr) - 1

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		arr[leafIdx] = 0
		Fix(arr, leafIdx)
	}
}

func BenchmarkFix_Middle(b *testing.B) {
	arr := make([]int, 1000)
	for i := range arr {
		arr[i] = rand.Intn(10000)
	}
	Heapify(arr)
	middleIdx := len(arr) / 2

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		arr[middleIdx] = rand.Intn(10000)
		Fix(arr, middleIdx)
	}
}

func BenchmarkFix_Random(b *testing.B) {
	arr := make([]int, 1000)
	for i := range arr {
		arr[i] = rand.Intn(10000)
	}
	Heapify(arr)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		idx := rand.Intn(len(arr))
		arr[idx] = rand.Intn(10000)
		Fix(arr, idx)
	}
}

func BenchmarkFix_Small(b *testing.B) {
	arr := make([]int, 10)
	for i := range arr {
		arr[i] = rand.Intn(100)
	}
	Heapify(arr)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		idx := rand.Intn(len(arr))
		arr[idx] = rand.Intn(100)
		Fix(arr, idx)
	}
}

func BenchmarkFix_Large(b *testing.B) {
	arr := make([]int, 10000)
	for i := range arr {
		arr[i] = rand.Intn(100000)
	}
	Heapify(arr)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		idx := rand.Intn(len(arr))
		arr[idx] = rand.Intn(100000)
		Fix(arr, idx)
	}
}

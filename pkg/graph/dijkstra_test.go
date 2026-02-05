package graph

import (
	"fmt"
	"math"
	"math/rand"
	"testing"
)

// dfsShortestPath 使用 DFS 暴力搜索从源点到所有节点的最短路径
// 这是一个 O(2^n) 的暴力方法，用于验证 Dijkstra 的正确性
func dfsShortestPath(g [][]Edge, source int) []int {
	n := len(g)
	dist := make([]int, n)
	for i := range dist {
		dist[i] = math.MaxInt
	}

	var dfs func(u int, currentDist int)
	dfs = func(u int, currentDist int) {
		if currentDist >= dist[u] {
			return // 剪枝：如果当前路径长度已经不小于已知最短距离，则不需要继续
		}
		dist[u] = currentDist

		for _, e := range g[u] {
			dfs(e.v, currentDist+e.w)
		}
	}

	dfs(source, 0)
	return dist
}

// generateConnectedRandomGraph 生成一个连通的随机有向图
// 确保从源点可以到达所有节点（或尽可能多的节点）
func generateConnectedRandomGraph(n int, edgeDensity float64, maxWeight int) [][]Edge {
	if n == 0 {
		return [][]Edge{}
	}

	g := make([][]Edge, n)
	rng := rand.New(rand.NewSource(rand.Int63()))

	// 首先确保图是连通的：为每个节点（除了第一个）添加一条到它的边
	for v := 1; v < n; v++ {
		u := rng.Intn(v) // 从已存在的节点中选择
		weight := rng.Intn(maxWeight) + 1
		g[u] = append(g[u], Edge{v: v, w: weight})
	}

	// 然后随机添加更多边
	for u := 0; u < n; u++ {
		for v := 0; v < n; v++ {
			if u != v && rng.Float64() < edgeDensity {
				// 检查边是否已存在
				exists := false
				for _, e := range g[u] {
					if e.v == v {
						exists = true
						break
					}
				}
				if !exists {
					weight := rng.Intn(maxWeight) + 1
					g[u] = append(g[u], Edge{v: v, w: weight})
				}
			}
		}
	}

	return g
}

func TestDijkstra(t *testing.T) {
	tests := []struct {
		name   string
		graph  [][]Edge
		source int
	}{
		{
			name:   "单节点",
			graph:  [][]Edge{{}},
			source: 0,
		},
		{
			name: "两个节点有边",
			graph: [][]Edge{
				{{v: 1, w: 5}},
				{},
			},
			source: 0,
		},
		{
			name: "三个节点链",
			graph: [][]Edge{
				{{v: 1, w: 1}},
				{{v: 2, w: 2}},
				{},
			},
			source: 0,
		},
		{
			name: "带环的图",
			graph: [][]Edge{
				{{v: 1, w: 1}},
				{{v: 0, w: 2}, {v: 2, w: 3}},
				{},
			},
			source: 0,
		},
		{
			name: "多条路径",
			graph: [][]Edge{
				{{v: 1, w: 5}, {v: 2, w: 1}},
				{{v: 3, w: 2}},
				{{v: 3, w: 1}},
				{},
			},
			source: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.source >= len(tt.graph) && len(tt.graph) > 0 {
				t.Skip("源点超出图的范围")
				return
			}

			dijkstraResult := Dijkstra(tt.graph, tt.source)
			dfsResult := dfsShortestPath(tt.graph, tt.source)

			if len(dijkstraResult) != len(dfsResult) {
				t.Errorf("结果长度不匹配: Dijkstra=%d, DFS=%d", len(dijkstraResult), len(dfsResult))
				return
			}

			for i := range dijkstraResult {
				if dijkstraResult[i] != dfsResult[i] {
					t.Errorf("节点 %d 的距离不匹配: Dijkstra=%d, DFS=%d",
						i, dijkstraResult[i], dfsResult[i])
				}
			}
		})
	}
}

func TestDijkstraRandom(t *testing.T) {
	// 测试多个随机图
	for testCase := 0; testCase < 10; testCase++ {
		n := rand.Intn(8) + 3                   // 3-10 个节点
		edgeDensity := 0.3 + rand.Float64()*0.4 // 0.3-0.7 的边密度
		maxWeight := 10 + rand.Intn(20)         // 权重范围 1-30
		source := rand.Intn(n)

		graph := generateConnectedRandomGraph(n, edgeDensity, maxWeight)

		t.Run(fmt.Sprintf("随机图_%d节点_密度%.2f_权重%d_源点%d",
			n, edgeDensity, maxWeight, source), func(t *testing.T) {

			dijkstraResult := Dijkstra(graph, source)
			dfsResult := dfsShortestPath(graph, source)

			if len(dijkstraResult) != len(dfsResult) {
				t.Errorf("结果长度不匹配: Dijkstra=%d, DFS=%d",
					len(dijkstraResult), len(dfsResult))
				return
			}

			for i := range dijkstraResult {
				if dijkstraResult[i] != dfsResult[i] {
					t.Errorf("节点 %d 的距离不匹配: Dijkstra=%d, DFS=%d",
						i, dijkstraResult[i], dfsResult[i])
				}
			}
		})
	}
}

func TestDijkstraLargeRandom(t *testing.T) {
	if testing.Short() {
		t.Skip("跳过大型随机测试")
	}

	// 测试较大的随机图（DFS 会很慢，但可以验证正确性）
	for testCase := 0; testCase < 3; testCase++ {
		n := 10 + rand.Intn(5)                  // 10-14 个节点
		edgeDensity := 0.2 + rand.Float64()*0.3 // 0.2-0.5 的边密度
		maxWeight := 20 + rand.Intn(30)         // 权重范围 1-50
		source := rand.Intn(n)

		graph := generateConnectedRandomGraph(n, edgeDensity, maxWeight)

		t.Run(fmt.Sprintf("大型随机图_%d节点_密度%.2f_权重%d_源点%d",
			n, edgeDensity, maxWeight, source), func(t *testing.T) {

			dijkstraResult := Dijkstra(graph, source)
			dfsResult := dfsShortestPath(graph, source)

			if len(dijkstraResult) != len(dfsResult) {
				t.Errorf("结果长度不匹配: Dijkstra=%d, DFS=%d",
					len(dijkstraResult), len(dfsResult))
				return
			}

			for i := range dijkstraResult {
				if dijkstraResult[i] != dfsResult[i] {
					t.Errorf("节点 %d 的距离不匹配: Dijkstra=%d, DFS=%d",
						i, dijkstraResult[i], dfsResult[i])
				}
			}
		})
	}
}

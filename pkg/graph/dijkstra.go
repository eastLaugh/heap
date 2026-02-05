package graph

import (
	"cmp"
	"math"
	"slices"

	"github.com/eastLaugh/heap/pkg/heaps"
)

type Edge struct {
	v int
	w int
}

type Node struct {
	v    int
	dist int
}

func less(a, b Node) bool {
	return cmp.Less(a.dist, b.dist)
}

func Dijkstra(g [][]Edge, a int) []int {
	n := len(g)
	dist := slices.Repeat([]int{math.MaxInt}, n)

	dist[a] = 0
	q := []Node{{v: a, dist: 0}}

	for len(q) > 0 {
		node := q[0]
		q = heaps.PopFunc(q, less)

		if node.dist > dist[node.v] {
			continue
		}

		for _, e := range g[node.v] {
			if dist[e.v] > dist[node.v]+e.w {
				dist[e.v] = dist[node.v] + e.w
				q = heaps.PushFunc(q, Node{v: e.v, dist: dist[e.v]}, less)
			}
		}
	}
	return dist
}

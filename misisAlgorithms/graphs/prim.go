package graphs

import "math"

// Prim строит минимальное остовное дерево для взвешенного неориентированного графа
// Алгоритм начинает с произвольной вершины и на каждом шаге добавляет ребро минимального веса
// Применение: проектирование сетей, кластеризация, приближенные алгоритмы для задачи коммивояжера
func (g *Graph) Prim() int {
	visited := make(map[int]bool)
	dist := make([]int, g.Vertices)
	for i := range dist {
		dist[i] = math.MaxInt32
	}
	dist[0] = 0
	totalWeight := 0

	for i := 0; i < g.Vertices; i++ {
		u := -1
		for j := 0; j < g.Vertices; j++ {
			if !visited[j] && (u == -1 || dist[j] < dist[u]) {
				u = j
			}
		}

		visited[u] = true
		totalWeight += dist[u]

		for _, edge := range g.Edges[u] {
			if !visited[edge.To] && edge.Cost < dist[edge.To] {
				dist[edge.To] = edge.Cost
			}
		}
	}
	return totalWeight
}

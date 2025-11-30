package graphs

import "math"

// BellmanFord находит кратчайшие пути в графах с отрицательными весами и обнаруживает отрицательные циклы
// Алгоритм релаксирует все ребра V-1 раз, затем проверяет на отрицательные циклы
// Применение: финансовые арбитражные операции, сетевые протоколы, анализ денежных потоков
func (g *Graph) BellmanFord(start int) ([]int, bool) {
	dist := make([]int, g.Vertices)
	for i := range dist {
		dist[i] = math.MaxInt32
	}
	dist[start] = 0

	for i := 0; i < g.Vertices-1; i++ {
		for u, edges := range g.Edges {
			for _, edge := range edges {
				if dist[u] != math.MaxInt32 && dist[u]+edge.Cost < dist[edge.To] {
					dist[edge.To] = dist[u] + edge.Cost
				}
			}
		}
	}

	for u, edges := range g.Edges {
		for _, edge := range edges {
			if dist[u] != math.MaxInt32 && dist[u]+edge.Cost < dist[edge.To] {
				return dist, false
			}
		}
	}
	return dist, true
}

package graphs

import (
	"container/heap"
	"math"
	"misisAlgorithms/datastructures"
)

// Dijkstra находит кратчайшие пути от стартовой вершины до всех остальных в графе с неотрицательными весами
// Алгоритм жадный: на каждом шаге выбирает ближайшую непосещенную вершину
// Применение: GPS навигация, сетевые протоколы, планирование маршрутов
func (g *Graph) Dijkstra(start int) []int {
	dist := make([]int, g.Vertices)
	for i := range dist {
		dist[i] = math.MaxInt32
	}
	dist[start] = 0

	pq := make(datastructures.PriorityQueue, 0)
	heap.Push(&pq, &datastructures.Item{Value: start, Priority: 0})

	for pq.Len() > 0 {
		item := heap.Pop(&pq).(*datastructures.Item)
		u := item.Value

		if dist[u] < item.Priority {
			continue
		}

		for _, edge := range g.Edges[u] {
			v := edge.To
			newDist := dist[u] + edge.Cost
			if newDist < dist[v] {
				dist[v] = newDist
				heap.Push(&pq, &datastructures.Item{Value: v, Priority: newDist})
			}
		}
	}
	return dist
}

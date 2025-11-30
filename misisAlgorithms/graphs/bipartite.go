package graphs

import "misisAlgorithms/datastructures"

// IsBipartite проверяет, является ли граф двудольным
// Граф двудольный, если его вершины можно раскрасить в два цвета так,
// что смежные вершины имеют разные цвета
// Применение: распределение задач, системы рекомендаций, назначение ресурсов
func (g *Graph) IsBipartite() bool {
	color := make(map[int]int) // 0 - не посещена, 1 и 2 - цвета

	for i := 0; i < g.Vertices; i++ {
		if color[i] == 0 {
			if !g.bfsCheckBipartite(i, color) {
				return false
			}
		}
	}
	return true
}

func (g *Graph) bfsCheckBipartite(start int, color map[int]int) bool {
	queue := datastructures.NewQueue()
	queue.Enqueue(start)
	color[start] = 1

	for !queue.IsEmpty() {
		v := queue.Dequeue()

		for _, edge := range g.Edges[v] {
			switch color[edge.To] {
			case 0:
				color[edge.To] = 3 - color[v] // 1->2, 2->1
				queue.Enqueue(edge.To)
			case color[v]:
				return false
			}
		}
	}
	return true
}

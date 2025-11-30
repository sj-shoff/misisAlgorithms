package graphs

import "misisAlgorithms/datastructures"

// BFS выполняет обход графа в ширину (Breadth First Search)
// Алгоритм посещает вершины в порядке увеличения расстояния от стартовой вершины
// Применение: поиск кратчайшего пути в невзвешенном графе, проверка двудольности
func (g *Graph) BFS(start int, visit func(int)) {
	visited := make(map[int]bool)
	queue := datastructures.NewQueue()
	queue.Enqueue(start)
	visited[start] = true

	for !queue.IsEmpty() {
		v := queue.Dequeue()
		visit(v)

		for _, edge := range g.Edges[v] {
			if !visited[edge.To] {
				visited[edge.To] = true
				queue.Enqueue(edge.To)
			}
		}
	}
}

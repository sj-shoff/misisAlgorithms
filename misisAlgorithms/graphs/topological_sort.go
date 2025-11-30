package graphs

import "misisAlgorithms/datastructures"

// TopologicalSort выполняет топологическую сортировку ориентированного ациклического графа (DAG)
// Алгоритм упорядочивает вершины так, что все ребра идут слева направо
// Применение: планирование задач с зависимостями, порядок компиляции, установка пакетов
func (g *Graph) TopologicalSort() []int {
	visited := make(map[int]bool)
	stack := datastructures.NewStack()

	var dfs func(int)
	dfs = func(v int) {
		visited[v] = true

		for _, edge := range g.Edges[v] {
			if !visited[edge.To] {
				dfs(edge.To)
			}
		}
		stack.Push(v)
	}

	for i := 0; i < g.Vertices; i++ {
		if !visited[i] {
			dfs(i)
		}
	}

	result := make([]int, 0)
	for !stack.IsEmpty() {
		result = append(result, stack.Pop())
	}
	return result
}

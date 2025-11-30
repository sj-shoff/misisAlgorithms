package graphs

import "misisAlgorithms/datastructures"

// DFS выполняет обход графа в глубину (Depth First Search)
// Алгоритм рекурсивно углубляется по одному пути, пока не дойдет до конца, затем возвращается
// Применение: поиск пути в лабиринте, проверка связности, топологическая сортировка
func (g *Graph) DFS(start int, visit func(int)) {
	visited := make(map[int]bool)
	var dfs func(int)

	dfs = func(v int) {
		visited[v] = true
		visit(v)

		for _, edge := range g.Edges[v] {
			if !visited[edge.To] {
				dfs(edge.To)
			}
		}
	}

	dfs(start)
}

// DFSIterative выполняет нерекурсивный обход в глубину
// Использует стек для эмуляции рекурсии
func (g *Graph) DFSIterative(start int, visit func(int)) {
	visited := make(map[int]bool)
	stack := datastructures.NewStack()
	stack.Push(start)
	visited[start] = true

	for !stack.IsEmpty() {
		v := stack.Pop()
		visit(v)

		for _, edge := range g.Edges[v] {
			if !visited[edge.To] {
				visited[edge.To] = true
				stack.Push(edge.To)
			}
		}
	}
}

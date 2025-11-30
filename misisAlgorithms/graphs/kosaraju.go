package graphs

import "misisAlgorithms/datastructures"

// Kosaraju находит количество компонент сильной связности в ориентированном графе
// Компонента сильной связности - максимальное множество вершин, где каждая вершина достижима из любой другой
// Применение: анализ зависимостей, компиляция, соцсети
func (g *Graph) Kosaraju() int {
	// Первый проход: строим порядок выхода
	visited := make(map[int]bool)
	stack := datastructures.NewStack()

	var dfs1 func(int)
	dfs1 = func(v int) {
		visited[v] = true
		for _, edge := range g.Edges[v] {
			if !visited[edge.To] {
				dfs1(edge.To)
			}
		}
		stack.Push(v)
	}

	for i := 0; i < g.Vertices; i++ {
		if !visited[i] {
			dfs1(i)
		}
	}

	// Второй проход: по транспонированному графу
	transposed := g.createTransposedGraph()
	visited = make(map[int]bool)
	count := 0

	var dfs2 func(int)
	dfs2 = func(v int) {
		visited[v] = true
		for _, edge := range transposed.Edges[v] {
			if !visited[edge.To] {
				dfs2(edge.To)
			}
		}
	}

	for !stack.IsEmpty() {
		v := stack.Pop()
		if !visited[v] {
			dfs2(v)
			count++
		}
	}
	return count
}

func (g *Graph) createTransposedGraph() *Graph {
	transposed := NewGraph(g.Vertices)
	for from, edges := range g.Edges {
		for _, edge := range edges {
			transposed.AddEdge(edge.To, from, edge.Cost)
		}
	}
	return transposed
}

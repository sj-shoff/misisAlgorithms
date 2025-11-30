package graphs

import "misisAlgorithms/utils"

// FindBridges находит все мосты в неориентированном графе
// Мост - это ребро, удаление которого увеличивает количество компонент связности
// Применение: анализ уязвимостей сетей, проектирование надежных сетей
func (g *Graph) FindBridges() []Edge {
	timer := 0
	tin := make(map[int]int) // время входа в вершину
	low := make(map[int]int) // минимальное время достижимое из поддерева
	visited := make(map[int]bool)
	bridges := []Edge{}

	var dfs func(int, int)
	dfs = func(v, parent int) {
		visited[v] = true
		timer++
		tin[v] = timer
		low[v] = timer

		for _, edge := range g.Edges[v] {
			to := edge.To
			if to == parent {
				continue
			}
			if visited[to] {
				low[v] = utils.Min(low[v], tin[to])
			} else {
				dfs(to, v)
				low[v] = utils.Min(low[v], low[to])
				if low[to] > tin[v] {
					bridges = append(bridges, edge)
				}
			}
		}
	}

	for i := 0; i < g.Vertices; i++ {
		if !visited[i] {
			dfs(i, -1)
		}
	}
	return bridges
}

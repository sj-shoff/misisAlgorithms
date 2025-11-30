package graphs

import "misisAlgorithms/utils"

// FindArticulationPoints находит все точки сочленения в неориентированном графе
// Точка сочленения - это вершина, удаление которой увеличивает количество компонент связности
// Применение: критические узлы в сетях, анализ влияния в соцсетях
func (g *Graph) FindArticulationPoints() []int {
	timer := 0
	tin := make(map[int]int)
	low := make(map[int]int)
	visited := make(map[int]bool)
	articulationPoints := []int{}

	var dfs func(int, int)
	dfs = func(v, parent int) {
		visited[v] = true
		timer++
		tin[v] = timer
		low[v] = timer
		children := 0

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
				if low[to] >= tin[v] && parent != -1 {
					articulationPoints = append(articulationPoints, v)
				}
				children++
			}
		}

		if parent == -1 && children > 1 {
			articulationPoints = append(articulationPoints, v)
		}
	}

	for i := 0; i < g.Vertices; i++ {
		if !visited[i] {
			dfs(i, -1)
		}
	}
	return articulationPoints
}

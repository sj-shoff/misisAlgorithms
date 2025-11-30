package graphs

import (
	"misisAlgorithms/datastructures"
	"sort"
)

// Kruskal строит минимальное остовное дерево с использованием системы непересекающихся множеств
// Алгоритм сортирует все ребра по весу и добавляет их, если они не создают цикл
// Применение: проектирование сетей, эффективен для разреженных графов
func (g *Graph) Kruskal() int {
	var edges []Edge
	for u, list := range g.Edges {
		for _, edge := range list {
			if u < edge.To {
				edges = append(edges, edge)
			}
		}
	}

	sort.Slice(edges, func(i, j int) bool {
		return edges[i].Cost < edges[j].Cost
	})

	dsu := datastructures.NewDSU(g.Vertices)
	totalWeight := 0
	edgesUsed := 0

	for _, edge := range edges {
		if edgesUsed == g.Vertices-1 {
			break
		}

		if dsu.Find(edge.From) != dsu.Find(edge.To) {
			dsu.Union(edge.From, edge.To)
			totalWeight += edge.Cost
			edgesUsed++
		}
	}
	return totalWeight
}

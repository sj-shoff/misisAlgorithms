package graphs

import (
	"math"
	"misisAlgorithms/datastructures"
)

// FordFulkerson находит максимальный поток в транспортной сети
// Алгоритм ищет увеличивающие пути в остаточной сети и увеличивает поток по ним
// Применение: транспортные сети, сетевые потоки, паросочетания
func (g *Graph) FordFulkerson(source, sink int) int {
	residual := g.createResidualGraph()
	maxFlow := 0

	for {
		pathFlow, parent := g.findAugmentingPath(residual, source, sink)
		if pathFlow == 0 {
			break
		}

		maxFlow += pathFlow
		g.updateResidualGraph(residual, parent, source, sink, pathFlow)
	}

	return maxFlow
}

func (g *Graph) createResidualGraph() *Graph {
	residual := NewGraph(g.Vertices)
	for u, edges := range g.Edges {
		for _, edge := range edges {
			residual.AddEdge(u, edge.To, edge.Cost)
			residual.AddEdge(edge.To, u, 0)
		}
	}
	return residual
}

func (g *Graph) findAugmentingPath(residual *Graph, source, sink int) (int, map[int]int) {
	parent := make(map[int]int)
	for i := 0; i < g.Vertices; i++ {
		parent[i] = -1
	}

	queue := datastructures.NewQueue()
	queue.Enqueue(source)
	parent[source] = -2

	found := false
	for !queue.IsEmpty() && !found {
		u := queue.Dequeue()
		for _, edge := range residual.Edges[u] {
			if parent[edge.To] == -1 && edge.Cost > 0 {
				parent[edge.To] = u
				if edge.To == sink {
					found = true
					break
				}
				queue.Enqueue(edge.To)
			}
		}
	}

	if !found {
		return 0, parent
	}

	pathFlow := math.MaxInt32
	v := sink
	for v != source {
		u := parent[v]
		for _, edge := range residual.Edges[u] {
			if edge.To == v {
				pathFlow = min(pathFlow, edge.Cost)
				break
			}
		}
		v = u
	}

	return pathFlow, parent
}

func (g *Graph) updateResidualGraph(residual *Graph, parent map[int]int, source, sink, pathFlow int) {
	v := sink
	for v != source {
		u := parent[v]

		for i := range residual.Edges[u] {
			if residual.Edges[u][i].To == v {
				residual.Edges[u][i].Cost -= pathFlow
				break
			}
		}

		for i := range residual.Edges[v] {
			if residual.Edges[v][i].To == u {
				residual.Edges[v][i].Cost += pathFlow
				break
			}
		}

		v = u
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

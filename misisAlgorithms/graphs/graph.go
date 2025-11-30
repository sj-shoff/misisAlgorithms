package graphs

// Graph представляет граф в виде списка смежности
// Используется для моделирования связей между объектами: социальные сети, дороги, компьютерные сети
type Graph struct {
	Vertices int
	Edges    map[int][]Edge
}

// Edge представляет ребро с весом
type Edge struct {
	From int
	To   int
	Cost int
}

// NewGraph создает новый граф с заданным количеством вершин
func NewGraph(vertices int) *Graph {
	return &Graph{
		Vertices: vertices,
		Edges:    make(map[int][]Edge),
	}
}

// AddEdge добавляет направленное ребро из from в to с весом cost
func (g *Graph) AddEdge(from, to, cost int) {
	g.Edges[from] = append(g.Edges[from], Edge{From: from, To: to, Cost: cost})
}

// AddEdgeUndirected добавляет ненаправленное ребро
func (g *Graph) AddEdgeUndirected(u, v, cost int) {
	g.AddEdge(u, v, cost)
	g.AddEdge(v, u, cost)
}

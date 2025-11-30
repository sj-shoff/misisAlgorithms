package datastructures

// DSU представляет систему непересекающихся множеств (Disjoint Set Union)
// Используется для: алгоритма Крускала, поиска компонент связности, динамической связности
type DSU struct {
	parent []int
	rank   []int
}

// NewDSU создает новую DSU с n элементами
func NewDSU(n int) *DSU {
	parent := make([]int, n)
	rank := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	return &DSU{parent, rank}
}

// Find находит корень множества для элемента x с использованием сжатия пути
func (d *DSU) Find(x int) int {
	if d.parent[x] != x {
		d.parent[x] = d.Find(d.parent[x])
	}
	return d.parent[x]
}

// Union объединяет множества, содержащие x и y, с использованием объединения по рангу
func (d *DSU) Union(x, y int) {
	xRoot := d.Find(x)
	yRoot := d.Find(y)

	if xRoot == yRoot {
		return
	}

	if d.rank[xRoot] < d.rank[yRoot] {
		d.parent[xRoot] = yRoot
	} else if d.rank[xRoot] > d.rank[yRoot] {
		d.parent[yRoot] = xRoot
	} else {
		d.parent[yRoot] = xRoot
		d.rank[xRoot]++
	}
}

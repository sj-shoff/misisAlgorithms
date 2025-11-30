package main

import (
	"fmt"
	"misisAlgorithms/graphs"
	"misisAlgorithms/sorting"
	"misisAlgorithms/utils"
)

func main() {
	fmt.Println("Testing Graph Algorithms")

	// 1. DFS и BFS
	fmt.Println("\n1. DFS and BFS:")
	g1 := graphs.NewGraph(5)
	g1.AddEdgeUndirected(0, 1, 1)
	g1.AddEdgeUndirected(0, 2, 1)
	g1.AddEdgeUndirected(1, 3, 1)
	g1.AddEdgeUndirected(2, 4, 1)

	fmt.Print("DFS: ")
	g1.DFS(0, func(v int) { fmt.Printf("%d ", v) })

	fmt.Print("\nBFS: ")
	g1.BFS(0, func(v int) { fmt.Printf("%d ", v) })

	// 2. Двудольность
	fmt.Println("\n\n2. Bipartite Check:")
	g2 := graphs.NewGraph(4)
	g2.AddEdgeUndirected(0, 1, 1)
	g2.AddEdgeUndirected(1, 2, 1)
	g2.AddEdgeUndirected(2, 3, 1)
	fmt.Printf("Is bipartite: %v\n", g2.IsBipartite())

	// 3. Топологическая сортировка
	fmt.Println("\n3. Topological Sort:")
	g3 := graphs.NewGraph(6)
	g3.AddEdge(5, 2, 1)
	g3.AddEdge(5, 0, 1)
	g3.AddEdge(4, 0, 1)
	g3.AddEdge(4, 1, 1)
	g3.AddEdge(2, 3, 1)
	g3.AddEdge(3, 1, 1)
	fmt.Printf("Topological order: %v\n", g3.TopologicalSort())

	// 4. Мосты
	fmt.Println("\n4. Bridges:")
	g4 := graphs.NewGraph(5)
	g4.AddEdgeUndirected(0, 1, 1)
	g4.AddEdgeUndirected(1, 2, 1)
	g4.AddEdgeUndirected(2, 0, 1)
	g4.AddEdgeUndirected(1, 3, 1)
	g4.AddEdgeUndirected(3, 4, 1)
	bridges := g4.FindBridges()
	fmt.Printf("Bridges: %v\n", bridges)

	// 5. Точки сочленения
	fmt.Println("\n5. Articulation Points:")
	articulationPoints := g4.FindArticulationPoints()
	fmt.Printf("Articulation points: %v\n", articulationPoints)

	// 6. Компоненты сильной связности
	fmt.Println("\n6. Strongly Connected Components:")
	g5 := graphs.NewGraph(5)
	g5.AddEdge(0, 1, 1)
	g5.AddEdge(1, 2, 1)
	g5.AddEdge(2, 0, 1)
	g5.AddEdge(1, 3, 1)
	g5.AddEdge(3, 4, 1)
	sccCount := g5.Kosaraju()
	fmt.Printf("SCC count: %d\n", sccCount)

	// 7. Дейкстра
	fmt.Println("\n7. Dijkstra:")
	g6 := graphs.NewGraph(4)
	g6.AddEdge(0, 1, 4)
	g6.AddEdge(0, 2, 1)
	g6.AddEdge(2, 1, 2)
	g6.AddEdge(2, 3, 5)
	g6.AddEdge(1, 3, 1)
	dist := g6.Dijkstra(0)
	fmt.Printf("Distances: %v\n", dist)

	// 8. A*
	fmt.Println("\n8. A*:")
	g7 := graphs.NewGraph(5)
	g7.AddEdgeUndirected(0, 1, 1)
	g7.AddEdgeUndirected(0, 2, 4)
	g7.AddEdgeUndirected(1, 2, 2)
	g7.AddEdgeUndirected(1, 3, 5)
	g7.AddEdgeUndirected(2, 3, 1)
	g7.AddEdgeUndirected(3, 4, 3)

	heuristic := func(a, b int) int {
		positions := map[int]struct{ x, y int }{
			0: {0, 0}, 1: {1, 0}, 2: {0, 1}, 3: {1, 1}, 4: {2, 2},
		}
		posA := positions[a]
		posB := positions[b]
		return utils.Abs(posA.x-posB.x) + utils.Abs(posA.y-posB.y)
	}

	path, cost := g7.AStar(0, 4, heuristic)
	fmt.Printf("A* path: %v, cost: %d\n", path, cost)

	// 9. Беллман-Форд
	fmt.Println("\n9. Bellman-Ford:")
	g8 := graphs.NewGraph(5)
	g8.AddEdge(0, 1, 4)
	g8.AddEdge(0, 2, 2)
	g8.AddEdge(1, 2, 3)
	g8.AddEdge(1, 3, 2)
	g8.AddEdge(1, 4, 3)
	g8.AddEdge(2, 1, 1)
	g8.AddEdge(2, 3, 4)
	g8.AddEdge(2, 4, 5)
	g8.AddEdge(4, 3, 1)

	distBF, noNegativeCycle := g8.BellmanFord(0)
	fmt.Printf("Bellman-Ford distances: %v, no negative cycle: %v\n", distBF, noNegativeCycle)

	// 10. Прим и Крускал
	fmt.Println("\n10. Minimum Spanning Tree:")
	g9 := graphs.NewGraph(4)
	g9.AddEdgeUndirected(0, 1, 10)
	g9.AddEdgeUndirected(0, 2, 6)
	g9.AddEdgeUndirected(0, 3, 5)
	g9.AddEdgeUndirected(1, 3, 15)
	g9.AddEdgeUndirected(2, 3, 4)

	primWeight := g9.Prim()
	kruskalWeight := g9.Kruskal()
	fmt.Printf("Prim: %d, Kruskal: %d\n", primWeight, kruskalWeight)

	// 11. Максимальный поток
	fmt.Println("\n11. Maximum Flow:")
	g10 := graphs.NewGraph(6)
	g10.AddEdge(0, 1, 16)
	g10.AddEdge(0, 2, 13)
	g10.AddEdge(1, 2, 10)
	g10.AddEdge(1, 3, 12)
	g10.AddEdge(2, 1, 4)
	g10.AddEdge(2, 4, 14)
	g10.AddEdge(3, 2, 9)
	g10.AddEdge(3, 5, 20)
	g10.AddEdge(4, 3, 7)
	g10.AddEdge(4, 5, 4)

	maxFlow := g10.FordFulkerson(0, 5)
	fmt.Printf("Max flow: %d\n", maxFlow)

	// 12. Алгоритмы сортировки
	fmt.Println("\n12. Sorting Algorithms:")
	testArray := []int{3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5}
	fmt.Printf("Original: %v\n", testArray)

	// Counting Sort
	countingSorted := sorting.CountingSort(append([]int{}, testArray...))
	fmt.Printf("Counting Sort: %v\n", countingSorted)

	// Shell Sort (in-place)
	shellArray := append([]int{}, testArray...)
	sorting.ShellSort(shellArray)
	fmt.Printf("Shell Sort: %v\n", shellArray)

	// Comb Sort (in-place)
	combArray := append([]int{}, testArray...)
	sorting.CombSort(combArray)
	fmt.Printf("Comb Sort: %v\n", combArray)

	// Heap Sort
	heapSorted := sorting.HeapSort(append([]int{}, testArray...))
	fmt.Printf("Heap Sort: %v\n", heapSorted)

	// Quick Sort
	quickSorted := sorting.QuickSort(append([]int{}, testArray...))
	fmt.Printf("Quick Sort: %v\n", quickSorted)

	// Merge Sort
	mergeSorted := sorting.MergeSort(append([]int{}, testArray...))
	fmt.Printf("Merge Sort: %v\n", mergeSorted)

	// Radix Sort отдельно
	radixArray := []int{170, 45, 75, 90, 2, 802, 24, 66}
	radixSorted := sorting.RadixSort(append([]int{}, radixArray...))
	fmt.Printf("Radix Sort: %v\n", radixSorted)

	fmt.Println("\nAll tests completed!")
}

package graphs

import (
	"container/heap"
	"math"
	"misisAlgorithms/datastructures"
)

// AStar находит кратчайший путь с использованием эвристической функции
// Комбинирует фактическую стоимость g(n) и эвристическую оценку h(n) до цели
// Применение: игры (поиск пути), робототехника, навигационные системы
func (g *Graph) AStar(start, goal int, heuristic func(int, int) int) ([]int, int) {
	openSet := make(datastructures.PriorityQueue, 0)
	heap.Push(&openSet, &datastructures.Item{Value: start, Priority: heuristic(start, goal)})

	cameFrom := make(map[int]int)
	gScore := make(map[int]int)
	gScore[start] = 0

	fScore := make(map[int]int)
	fScore[start] = heuristic(start, goal)

	for openSet.Len() > 0 {
		current := heap.Pop(&openSet).(*datastructures.Item).Value

		if current == goal {
			return g.reconstructPath(cameFrom, current), gScore[goal]
		}

		for _, edge := range g.Edges[current] {
			neighbor := edge.To
			tentativeGScore := gScore[current] + edge.Cost

			if currentGScore, exists := gScore[neighbor]; !exists || tentativeGScore < currentGScore {
				cameFrom[neighbor] = current
				gScore[neighbor] = tentativeGScore
				fScore[neighbor] = gScore[neighbor] + heuristic(neighbor, goal)
				heap.Push(&openSet, &datastructures.Item{Value: neighbor, Priority: fScore[neighbor]})
			}
		}
	}
	return nil, math.MaxInt32
}

func (g *Graph) reconstructPath(cameFrom map[int]int, current int) []int {
	path := []int{current}
	for {
		if prev, exists := cameFrom[current]; exists {
			current = prev
			path = append([]int{current}, path...)
		} else {
			break
		}
	}
	return path
}

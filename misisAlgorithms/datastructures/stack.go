package datastructures

// Stack представляет структуру данных стек (LIFO - Last In First Out)
// Используется для: отмены операций, вызова функций, обхода в глубину
type Stack struct {
	items []int
}

// NewStack создает новый стек
func NewStack() *Stack {
	return &Stack{items: []int{}}
}

// Push добавляет элемент на вершину стека
func (s *Stack) Push(item int) {
	s.items = append(s.items, item)
}

// Pop удаляет и возвращает элемент с вершины стека
func (s *Stack) Pop() int {
	if len(s.items) == 0 {
		return -1
	}
	item := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return item
}

// IsEmpty проверяет, пуст ли стек
func (s *Stack) IsEmpty() bool {
	return len(s.items) == 0
}

// Peek возвращает элемент с вершины стека без удаления
func (s *Stack) Peek() int {
	if len(s.items) == 0 {
		return -1
	}
	return s.items[len(s.items)-1]
}

package datastructures

// Queue представляет структуру данных очередь (FIFO - First In First Out)
// Используется для: очереди печати, обработки запросов, поиска в ширину
type Queue struct {
	items []int
}

// NewQueue создает новую очередь
func NewQueue() *Queue {
	return &Queue{items: []int{}}
}

// Enqueue добавляет элемент в конец очереди
func (q *Queue) Enqueue(item int) {
	q.items = append(q.items, item)
}

// Dequeue удаляет и возвращает элемент из начала очереди
func (q *Queue) Dequeue() int {
	if len(q.items) == 0 {
		return -1
	}
	item := q.items[0]
	q.items = q.items[1:]
	return item
}

// IsEmpty проверяет, пуста ли очередь
func (q *Queue) IsEmpty() bool {
	return len(q.items) == 0
}

// Front возвращает элемент из начала очереди без удаления
func (q *Queue) Front() int {
	if len(q.items) == 0 {
		return -1
	}
	return q.items[0]
}

package sorting

// HeapSort выполняет сортировку с использованием двоичной кучи
// Строит max-кучу, затем repeatedly извлекает максимальный элемент
// Применение: когда нужна гарантированная производительность O(n log n), в реальном времени
func HeapSort(arr []int) []int {
	result := make([]int, len(arr))
	copy(result, arr)

	n := len(result)

	for i := n/2 - 1; i >= 0; i-- {
		heapify(result, n, i)
	}

	for i := n - 1; i > 0; i-- {
		result[0], result[i] = result[i], result[0]
		heapify(result, i, 0)
	}

	return result
}

func heapify(arr []int, n, i int) {
	largest := i
	left := 2*i + 1
	right := 2*i + 2

	if left < n && arr[left] > arr[largest] {
		largest = left
	}

	if right < n && arr[right] > arr[largest] {
		largest = right
	}

	if largest != i {
		arr[i], arr[largest] = arr[largest], arr[i]
		heapify(arr, n, largest)
	}
}

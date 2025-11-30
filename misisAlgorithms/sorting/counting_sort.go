package sorting

// CountingSort сортирует массив целых чисел из ограниченного диапазона
// Алгоритм не сравнивает элементы, а считает количество вхождений каждого значения
// Применение: сортировка небольших целых чисел, часть поразрядной сортировки
func CountingSort(arr []int) []int {
	if len(arr) == 0 {
		return arr
	}

	minVal, maxVal := arr[0], arr[0]
	for _, num := range arr {
		if num < minVal {
			minVal = num
		}
		if num > maxVal {
			maxVal = num
		}
	}

	k := maxVal - minVal + 1
	count := make([]int, k)

	for _, num := range arr {
		count[num-minVal]++
	}

	for i := 1; i < k; i++ {
		count[i] += count[i-1]
	}

	result := make([]int, len(arr))
	for i := len(arr) - 1; i >= 0; i-- {
		num := arr[i]
		pos := count[num-minVal] - 1
		result[pos] = num
		count[num-minVal]--
	}

	return result
}

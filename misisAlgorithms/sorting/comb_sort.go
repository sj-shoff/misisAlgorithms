package sorting

// CombSort улучшает пузырьковую сортировку
// Сравнивает элементы на большом расстоянии, постепенно уменьшая его
// Применение: простая улучшенная сортировка, альтернатива быстрой сортировке
func CombSort(arr []int) {
	n := len(arr)
	gap := n
	shrink := 1.3
	swapped := true

	for gap > 1 || swapped {
		gap = int(float64(gap) / shrink)
		if gap < 1 {
			gap = 1
		}

		swapped = false

		for i := 0; i+gap < n; i++ {
			if arr[i] > arr[i+gap] {
				arr[i], arr[i+gap] = arr[i+gap], arr[i]
				swapped = true
			}
		}
	}
}

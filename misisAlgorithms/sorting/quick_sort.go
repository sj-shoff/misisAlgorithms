package sorting

// QuickSort выполняет эффективную сортировку по принципу "разделяй и властвуй"
// Разделяет массив на части относительно опорного элемента
// Применение: стандартная сортировка в большинстве языков, для больших массивов
func QuickSort(arr []int) []int {
	if len(arr) < 2 {
		return arr
	}

	result := make([]int, len(arr))
	copy(result, arr)

	var sort func([]int)
	sort = func(arr []int) {
		if len(arr) < 2 {
			return
		}

		left, right := 0, len(arr)-1
		pivot := arr[0]

		for i := 1; i <= right; {
			if arr[i] < pivot {
				arr[i], arr[left] = arr[left], arr[i]
				left++
				i++
			} else {
				arr[i], arr[right] = arr[right], arr[i]
				right--
			}
		}

		sort(arr[:left])
		sort(arr[left+1:])
	}

	sort(result)
	return result
}

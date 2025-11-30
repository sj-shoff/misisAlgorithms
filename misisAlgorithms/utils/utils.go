package utils

// Min возвращает минимум двух чисел
func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Max возвращает максимум двух чисел
func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Abs возвращает абсолютное значение
func Abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

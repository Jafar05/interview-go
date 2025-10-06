package tasks

import (
	"fmt"
	"sort"
)

func MergeIntervals(intervals [][]int) [][]int {
	if len(intervals) <= 1 {
		return intervals
	}

	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	result := [][]int{}
	current := intervals[0]

	for i := 1; i < len(intervals); i++ {
		next := intervals[i]

		if current[1] >= next[0] {
			if next[1] > current[1] {
				current[1] = next[1]
			}
		} else {
			result = append(result, current)
			current = next
		}
	}

	// Добавляем последний обработанный интервал
	result = append(result, current)

	return result
}

func main() {
	test1 := [][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}
	fmt.Println("Input:", test1)
	fmt.Println("Output:", MergeIntervals(test1))
	fmt.Println("Expected: [[1 6] [8 10] [15 18]]")
	fmt.Println()

	test2 := [][]int{{1, 4}, {4, 5}}
	fmt.Println("Input:", test2)
	fmt.Println("Output:", MergeIntervals(test2))
	fmt.Println("Expected: [[1 5]]")
	fmt.Println()

	// Дополнительные тесты
	test3 := [][]int{{1, 4}, {0, 4}} // проверка сортировки
	fmt.Println("Input:", test3)
	fmt.Println("Output:", MergeIntervals(test3))
	fmt.Println("Expected: [[0 4]]")
	fmt.Println()

	test4 := [][]int{{1, 4}, {2, 3}} // один интервал полностью внутри другого
	fmt.Println("Input:", test4)
	fmt.Println("Output:", MergeIntervals(test4))
	fmt.Println("Expected: [[1 4]]")
}

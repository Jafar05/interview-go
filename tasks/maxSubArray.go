package tasks

import "fmt"

func main() {
	fmt.Println("Test 1:", MaxSubArray([]int{-2, 1, -3, 4, -1, 2, 1, -5, 4})) // 6
	fmt.Println("Test 2:", MaxSubArray([]int{1}))                             // 1
	fmt.Println("Test 3:", MaxSubArray([]int{5, 4, -1, 7, 8}))                // 23

	// Дополнительные тесты
	fmt.Println("Test 4:", MaxSubArray([]int{-1}))     // -1
	fmt.Println("Test 5:", MaxSubArray([]int{-2, -1})) // -1
}

func MaxSubArray(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	currentNum := nums[0]
	maxNum := nums[0]

	for i := 1; i < len(nums); i++ {
		currentNum = max(nums[i], currentNum+nums[i])

		maxNum = max(maxNum, currentNum)
	}

	return maxNum
}

func max(a, b int) int {
	if a > b {
		return a
	}

	return b
}

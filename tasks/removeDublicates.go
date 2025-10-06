package tasks

import "fmt"

func main() {
	fmt.Println(RemoveDuplicates([]int{1, 1, 2}))
	fmt.Println(RemoveDuplicates([]int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}))
	fmt.Println(RemoveDuplicates([]int{}))

}

func RemoveDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	prev := 0

	for i := 1; i < len(nums); i++ {
		if nums[i] != nums[prev] {
			prev++
			nums[prev] = nums[i]
		}
	}
	return prev + 1
}

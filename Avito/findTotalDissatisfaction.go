package Avito

import (
	"fmt"
	"sort"
)

func abs(x uint, y uint) uint {
	if x < y {
		return y - x
	}
	return x - y
}
func findTotalDissatisfaction(goods []uint, buyerNeeds []uint) uint {
	var totalDissatisfaction uint
	sort.Slice(goods, func(i, j int) bool { return goods[i] < goods[j] })
	sort.Slice(buyerNeeds, func(i, j int) bool { return buyerNeeds[i] < buyerNeeds[j] })
	var i int
	for _, buyerNeed := range buyerNeeds {
		for i < len(goods)-1 && abs(goods[i+1], buyerNeed) <= abs(goods[i], buyerNeed) {
			i += 1
		}
		totalDissatisfaction += abs(goods[i], buyerNeed)
	}
	return totalDissatisfaction
}

func main() {
	fmt.Println("sample1", findTotalDissatisfaction([]uint{8, 3, 5}, []uint{5, 6}) == 1)
	fmt.Println("sample2", findTotalDissatisfaction([]uint{5}, []uint{3, 5, 10, 105}) == 107)
	fmt.Println("sample3", findTotalDissatisfaction([]uint{25, 10, 20}, []uint{10, 10, 20}) == 0)
	fmt.Println("sample4", findTotalDissatisfaction([]uint{5, 2, 1}, []uint{1}) == 0)
	fmt.Println("sample5", findTotalDissatisfaction([]uint{50, 60}, []uint{45, 45, 45}) == 15)
	fmt.Println("sample6", findTotalDissatisfaction([]uint{5, 7, 5, 6}, []uint{5, 10, 4}) == 4)
}

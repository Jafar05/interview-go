package tasks

import "fmt"

func main() {
	fmt.Println(LengthOfLongestSubstring("abcabcbb")) // 3 ("abc")
	fmt.Println(LengthOfLongestSubstring("bbbbb"))    // 1 ("b")
	fmt.Println(LengthOfLongestSubstring("pwwkew"))   // 3 ("wke")
	fmt.Println(LengthOfLongestSubstring(""))         // 0
	fmt.Println(LengthOfLongestSubstring("au"))       // 2 ("au")
}

func LengthOfLongestSubstring(s string) int {
	lastIdx := make(map[rune]int)
	left, maxLen := 0, 0

	for right, char := range s {
		if prev, ok := lastIdx[char]; ok && prev >= left {
			left = prev + 1
		}
		lastIdx[char] = right
		if right-left+1 > maxLen {
			maxLen = right - left + 1
		}
	}
	return maxLen
}

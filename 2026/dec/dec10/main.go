// 4120. Count Dominant Elements
package main

import (
	"fmt"
	"math"
)

func countDominantElements(nums []int) int {
	ans := 0

	for i := 1; i < len(nums)-1; i++ {
		if float64(nums[i]) >= math.Ceil(float64(nums[i-1]+nums[i+1])/float64(2)) {
			ans++
		}
	}
	if len(nums) == 1 {
		ans++
		return ans
	}
	if nums[0] >= nums[1] {
		ans++
	}
	if nums[len(nums)-1] >= nums[len(nums)-2] {
		ans++
	}
	return ans
}

func main() {
	fmt.Println(countDominantElements([]int{1, 10, 2}))
	fmt.Println(countDominantElements([]int{6, 4, 2}))
	fmt.Println(countDominantElements([]int{7}))
	fmt.Println(countDominantElements([]int{96, 75, 55}))
	fmt.Println(math.Ceil(96 + 55))
	fmt.Println(math.Ceil(float64(96+55) / float64(2)))
	fmt.Println(string(rune('a' + 1)))
}

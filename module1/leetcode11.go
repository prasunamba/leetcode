package module1

import (
	"fmt"
	"main/utils"
)

func abs(a, b int) int {
	if a > b {
		return a - b
	} else {
		return b - a
	}
}

func maxArea(height []int) int {
	max := 0
	for i, j := 0, len(height)-1; i < j; {
		temp := abs(i, j) * utils.Maxm(height[i], height[j])

		if height[i] > height[j] {
			j--
		} else {
			i++
		}
		if temp > max {
			max = temp
		}
		fmt.Println("", temp)
	}
	return max
}

func main() {
	fmt.Println("max", maxArea([]int{1, 8, 6, 2, 5, 4, 8, 3, 7}))
}

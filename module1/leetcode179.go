package module1

import (
	"fmt"
	"strconv"
)

func makenum(nums []int) bool {
	num := ""
	numr := ""
	for _, value := range nums {
		temp := strconv.Itoa(value)
		num += temp
	}

	for i := len(nums) - 1; i >= 0; i-- {
		temp := strconv.Itoa(nums[i])
		numr += temp
	}
	fmt.Println("->", num, numr)
	return num > numr
}

func LargestNumber(nums []int) string {
	result := ""
	fmt.Println("nums", nums)
	for k := 0; k < len(nums); k++ {
		for i, j := len(nums)-2, len(nums)-1; i >= 0; i, j = i-1, j-1 {
			if !makenum([]int{nums[i], nums[j]}) {
				nums[i], nums[j] = nums[j], nums[i]
			}
		}
	}
	for _, value := range nums {
		temp := strconv.Itoa(value)
		result += temp
	}
	if result[0] == '0' {
		return "0"
	}
	return result
}

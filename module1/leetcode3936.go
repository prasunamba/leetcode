package module1

import "fmt"

func MinimumSwaps(nums []int) int {
	zero := 0
	for _, value := range nums {
		if value == 0 {
			zero++
		}
	}
	if zero == 0 {
		return 0
	}
	nonzero := 0
	for j := len(nums) - zero; j < len(nums); j++ {
		if nums[j] != 0 {
			nonzero++
		}
	}

	fmt.Println("hel", zero, nonzero)
	return nonzero
}

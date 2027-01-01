package module1

func SortedSquares(nums []int) []int {
	n := len(nums)
	result := make([]int, n)

	i, j := 0, n-1

	for k := n - 1; k >= 0; k-- {
		a, b := nums[i]*nums[i], nums[j]*nums[j]
		if a > b {
			result[k] = a
			i++
		} else {
			result[k] = b
			j--
		}
	}

	return result
}

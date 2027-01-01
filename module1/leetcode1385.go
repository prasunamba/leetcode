package module1

func FindTheDistanceValue(arr1 []int, arr2 []int, d int) int {
	result := 0
	for _, value := range arr1 {
		count := 0
		for _, val := range arr2 {
			if abs(value, val) > d {
				count++
			}
		}
		if count == len(arr2) {
			result++
		}
	}
	return result
}

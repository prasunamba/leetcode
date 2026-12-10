package module1

import "fmt"

func ArrayChange(nums []int, operations [][]int) []int {

	indexMap := make(map[int]int)

	for i, num := range nums {
		indexMap[num] = i
	}

	for _, op := range operations {
		oldValue := op[0]
		newValue := op[1]

		index := indexMap[oldValue]

		nums[index] = newValue

		delete(indexMap, oldValue)
		indexMap[newValue] = index
	}

	return nums
}

func ArrayChange1(nums []int, operations [][]int) []int {
	// timelimit exceeed
	for _, value := range operations {
		for i := range nums {

			if value[0] == nums[i] {
				nums[i] = value[1]
				break
			}

		}
		fmt.Println("", nums)
	}
	return nil
}

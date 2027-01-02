package module1

import (
	"fmt"
	"sort"
)

// ----------------------------------------------------------

// time limit exceeed error for repeatedly searching for the max freq key in the map

func returnmaxfreq(hash map[int]int) (int, int) {
	max := 0
	maxkey := 0
	for key, value := range hash {
		if value > max {
			max = value
			maxkey = key
		}
	}
	return max, maxkey
}
func MinSetSize(arr []int) int {
	hash := make(map[int]int)
	for _, value := range arr {
		hash[value]++
	}
	fmt.Println("", hash)
	n := len(arr)
	arrlen := len(arr)
	count := 0
	for arrlen > n/2 {
		max, maxkey := returnmaxfreq(hash)
		arrlen -= max
		delete(hash, maxkey)
		fmt.Println("", hash, arr)
		count++
	}

	return count
}

// ------------------------------------------

func MinSetSize2(arr []int) int {
	freq := make(map[int]int)

	for _, value := range arr {
		freq[value]++
	}

	// Collect frequencies
	counts := make([]int, 0, len(freq))
	for _, count := range freq {
		counts = append(counts, count)
	}

	// Sort frequencies in descending order
	sort.Sort(sort.Reverse(sort.IntSlice(counts)))

	remaining := len(arr)
	result := 0

	for _, count := range counts {
		remaining -= count
		result++

		if remaining <= len(arr)/2 {
			break
		}
	}

	return result
}

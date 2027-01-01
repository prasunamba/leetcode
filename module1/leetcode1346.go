package module1

func CheckIfExist(arr []int) bool {
	//time complexity O(n2)
	for i := 0; i < len(arr); i++ {
		for j := 0; j < len(arr); j++ {
			if (arr[j] == 2*arr[i] || 2*arr[j] == arr[i]) && i != j {
				return true
			}
		}
	}
	return false
}

func CheckIfExist2(arr []int) bool {
	//time complexity O(n2)
	for i := 0; i < len(arr); i++ {
		for j := i + 1; j < len(arr); j++ {
			if arr[j] == 2*arr[i] || 2*arr[j] == arr[i] {
				return true
			}
		}
	}
	return false
}

func CheckIfExist3(arr []int) bool {
	//time complexity O(n)
	seen := make(map[int]bool)

	for _, num := range arr {
		if seen[2*num] || (num%2 == 0 && seen[num/2]) {
			return true
		}

		seen[num] = true
	}

	return false
}

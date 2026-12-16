package main

import (
	"fmt"
)

// func main() {
// 	nums := make([]int, 5, 5)
// 	nums[0] = 10
// 	nums[1] = 11
// 	nums[2] = 22
// 	// nums[9] = 99
// 	nums = append(nums, 99, 55)
// 	fmt.Println("", len(nums), cap(nums), nums)
// 	nums2 := [3]int{1, 2, 3}
// 	nums3 := [3]int{1, 2, 3}

// 	if nums3 == nums2 {
// 		fmt.Println("equal")
// 	} else {
// 		fmt.Println("not")
// 	}
// 	/* a := []int{10, 20, 30}

// 	b := a

// 	b[0] = 100

// 	fmt.Println(a)
// 	fmt.Println(b) */

// 	a := []int{1, 2, 3}

// 	b := a

// 	b = append(b, 4)

// 	b[0] = 100

// 	fmt.Println(a)
// 	fmt.Println(b)
// }

/* type person struct {
	name string
	age  int
} */

/* func main() {

	 newmap := make(map[int]int)
	newmap[1] = 11

	nmap := map[string]int{
		"lolo": 12,
		"lplp": 13,
	}
	fmt.Println("", nmap)

	nums := [5]int{1, 2, 3}
	nslice := nums[2:4]
	fmt.Println("", len(nslice), cap(nslice))
	i := 0
	for range 10 {
		fmt.Println("one", i)
		i++
	}

	ss := []int{1, 2, 3, 2, 5}

	fmt.Println("",
		slices.Contains(ss, 2),
		slices.Index(ss, 2), ss)

	var ii interface{} = "hello"
	s := ii.(string) // assert type
	fmt.Println(s)
} */

func main() {
	fmt.Println("fe")
}

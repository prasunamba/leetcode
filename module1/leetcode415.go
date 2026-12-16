package module1

import (
	"fmt"
	"strconv"
)

func AddStrings(num1 string, num2 string) string {

	i := len(num1) - 1
	j := len(num2) - 1

	carry := 0
	result := ""

	for i >= 0 || j >= 0 || carry > 0 {

		sum := carry

		if i >= 0 {
			sum += int(num1[i] - '0')
			i--
		}

		if j >= 0 {
			sum += int(num2[j] - '0')
			j--
		}

		digit := sum % 10
		carry = sum / 10

		result = strconv.Itoa(digit) + result
	}

	return result
}

func AddStrings1(num1 string, num2 string) string {
	// suitable  for small integers
	num, _ := strconv.Atoi(num1)
	numm, _ := strconv.Atoi(num2)
	fmt.Println("", num, numm)
	result := num + numm
	res := strconv.Itoa(result)
	return res
}

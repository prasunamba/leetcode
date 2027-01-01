package module1

import "fmt"

func ReversePrefix(word string, ch byte) string {
	index := -1
	for in, value := range word {
		if byte(value) == ch {
			index = in
			break
		}
	}
	wordrune := []rune(word)
	prefix, sufix := wordrune[:index+1], wordrune[index+1:]
	fmt.Println("", prefix, sufix)
	for i, j := 0, len(prefix)-1; i < j; i, j = i+1, j-1 {
		prefix[i], prefix[j] = prefix[j], prefix[i]
	}

	fmt.Println("", prefix, string(prefix)+string(sufix))
	return string(prefix) + string(sufix)
}

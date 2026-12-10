package module1

func checkpalindrome(s string) bool {
	srune := []rune(s)
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		if srune[i] != srune[j] {
			return false
		}
	}
	return true
}
func LongestPalindrome(s string) string {
	maxlen := 0
	maxpalindrome := ""
	for i := 0; i < len(s); i++ {
		for j := i + 1; j <= len(s)-1; j++ {
			if checkpalindrome(s[i:j]) && len(s[i:j]) > maxlen {
				maxlen = len(s[i:j])
				maxpalindrome = s[i:j]
			}
		}
	}
	return maxpalindrome
}

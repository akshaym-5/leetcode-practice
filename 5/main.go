package main

/*
Given a string s, return the longest palindromic substring in s.

Example 1:

Input: s = "babad"
Output: "bab"
Explanation: "aba" is also a valid answer.
Example 2:

Input: s = "cbbd"
Output: "bb"
*/
func main() {
	res := longestPalindrome("babad")
	println("Result:", res)
}

func longestPalindrome(s string) string {
	if len(s) < 2 {
		return s
	}

	longest := s[:1]
	for i := 0; i < len(s); i++ {
		for j := i + 1; j <= len(s); j++ {
			substring := s[i:j]
			if isPalindrome(substring) {
				if len(substring) > len(longest) {
					longest = substring
				}
			}
		}
	}
	return longest
}

func isPalindrome(s string) bool {
	l, r := 0, len(s)-1
	for l <= r {
		if s[l] != s[r] {
			return false
		}
		l++
		r--
	}

	return true
}

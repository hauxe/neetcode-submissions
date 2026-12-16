func lengthOfLongestSubstring(s string) int {
	m := make(map[byte]int)
	maxLength := 0
	for begin, end := 0, 0; end < len(s); end++ {
		if idx, exist := m[s[end]]; exist && idx >= begin {
			begin = idx + 1
		}
		maxLength = max(maxLength, end-begin+1)
		m[s[end]] = end
	}
	return maxLength
}
func characterReplacement(s string, k int) int {
	m := make(map[byte]int)
	maxLength, maxCount := 0, 0
	for left, right := 0, 0; right < len(s); right++ {
		m[s[right]]++
		maxCount = max(maxCount, m[s[right]])
		candidate := right - left + 1 - maxCount
		if candidate > k {
			// we need to move left + 1, as right move +1
			m[s[left]]--
			left++
		}
		maxLength = max(maxLength, right-left+1)
	}
	return maxLength
}
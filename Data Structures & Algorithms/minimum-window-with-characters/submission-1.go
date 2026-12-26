func minWindow(s string, t string) string {
	m1 := make(map[byte]int)
	m2 := make(map[byte]int)
	for i := range t {
		m2[t[i]]++
	}
	left, right := 0, 0
	count := 0
	minLeft, minRight := 0, -1
	for ; right < len(s); right++ {
		if _, exist := m2[s[right]]; exist {
			m1[s[right]]++
			if m1[s[right]] == m2[s[right]] {
				count++
			}
		}
		for count == len(m2) {
			if _, exist := m2[s[left]]; exist {
				m1[s[left]]--
				if m1[s[left]] < m2[s[left]] {
					count--
					if minRight-minLeft < 0 || minRight-minLeft > right-left {
						minLeft, minRight = left, right
					}
				}
			}
			left++
		}
	}
	return s[minLeft : minRight+1]
}
func checkInclusion(s1 string, s2 string) bool {
	m1 := make(map[byte]int)
	for i := range s1 {
		m1[s1[i]]++
	}
	m2 := make(map[byte]int)
	count := 0
	for left, right := 0, 0; right < len(s2); right++ {
		if _, exist := m1[s2[right]]; exist {
			m2[s2[right]]++
			if m2[s2[right]] == m1[s2[right]] {
				count++
			}
		}
		for count == len(m1) && right-left+1 >= len(s1) {
			if right-left+1 == len(s1) {
				return true
			}
			if _, exist := m1[s2[left]]; exist {
				m2[s2[left]]--
				if m2[s2[left]] < m1[s2[left]] {
					count--
				}
			}
			left++
		}

	}
	return false
}
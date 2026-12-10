func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
	// make nums1 the shorter one
	if len(nums1) > len(nums2) {
		nums1, nums2 = nums2, nums1
	}
	m, n := len(nums1), len(nums2)
	half := (m + n + 1) / 2 // size of the left partition

	lo, hi := 0, m
	for lo <= hi {
		i := (lo + hi) / 2 // elements taken from nums1
		j := half - i      // elements taken from nums2

		l1, r1 := math.MinInt, math.MaxInt
		l2, r2 := math.MinInt, math.MaxInt
		if i > 0 {
			l1 = nums1[i-1]
		}
		if i < m {
			r1 = nums1[i]
		}
		if j > 0 {
			l2 = nums2[j-1]
		}
		if j < n {
			r2 = nums2[j]
		}

		switch {
		case l1 > r2:
			hi = i - 1
		case l2 > r1:
			lo = i + 1
		default:
			maxLeft := max(l1, l2)
			if (m+n)%2 == 1 {
				return float64(maxLeft)
			}
			minRight := min(r1, r2)
			return float64(maxLeft+minRight) / 2
		}
	}
	return 0.0
}
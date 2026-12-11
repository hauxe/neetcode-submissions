func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
	if len(nums1) > len(nums2) {
		// swap for nums1 is smaller array
		nums1, nums2 = nums2, nums1
	}
	m, n := len(nums1), len(nums2)
	half := (m + n + 1) / 2
	begin, end := 0, m
	for begin <= end {
		mid1 := (begin + end) / 2
		mid2 := half - mid1
		left1, right1 := math.MinInt, math.MaxInt
		left2, right2 := math.MinInt, math.MaxInt
		if mid1 > 0 {
			left1 = nums1[mid1-1]
		}
		if mid1 < m {
			right1 = nums1[mid1]
		}
		if mid2 > 0 {
			left2 = nums2[mid2-1]
		}
		if mid2 < n {
			right2 = nums2[mid2]
		}
		switch {
		case left1 > right2:
			end = mid1 - 1
		case left2 > right1:
			begin = mid1 + 1
		default:
			// locked
			maxLeft := max(left1, left2)
			if (m+n)%2 == 1 {
				return float64(maxLeft)
			}
			minRight := min(right1, right2)
			return float64(maxLeft+minRight) / 2
		}
	}
	return 0.0
}
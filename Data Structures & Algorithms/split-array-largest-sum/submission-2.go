func splitArray(nums []int, k int) int {
	sumVal, maxVal := 0, 0
	minLargestSum := math.MaxInt
	for i := range nums {
		sumVal += nums[i]
		maxVal = max(maxVal, nums[i])
	}
	begin, end := maxVal, sumVal
	for begin <= end {
		middle := (begin + end) / 2
		count := 0
		limit := middle
		for i := range nums {
			limit -= nums[i]
			switch {
			case limit < 0:
				limit = middle - nums[i]
				count++
			case limit == 0:
				limit = middle
				count++
			}
		}
		if limit < middle {
			count++
		}
		switch {
		case count > k:
			begin = middle + 1
		default:
			minLargestSum = min(minLargestSum, middle)
			end = middle - 1
		}
	}
	return minLargestSum
}
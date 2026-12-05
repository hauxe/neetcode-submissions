func findMin(nums []int) int {
	begin, end := 0, len(nums)-1
	minVal := math.MaxInt
	for begin <= end {
		middle := (begin + end) / 2
		minVal = min(minVal, nums[middle])
		switch {
		case nums[middle] > nums[end]:
			begin = middle + 1
		default:
			end = middle - 1
		}
	}
	return minVal
}
func minSubArrayLen(target int, nums []int) int {
	minLength := math.MaxInt
	sum := 0
	for left, right := 0, 0; right < len(nums); right++ {
		sum += nums[right]
		for sum >= target {
			minLength = min(minLength, right-left+1)
			sum -= nums[left]
			left++
		}
	}
	if minLength == math.MaxInt {
		return 0
	}
	return minLength
}
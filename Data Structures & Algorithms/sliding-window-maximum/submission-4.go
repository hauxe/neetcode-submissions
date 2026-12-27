func maxSlidingWindow(nums []int, k int) []int {
	if k < 2 {
		return nums
	}
	queue := []int{0}
	result := []int{}

	for i := 1; i < len(nums); i++ {
		if i >= k && i-queue[0]+1 > k {
			queue = queue[1:]
		}
		for ; len(queue) > 0 && nums[queue[len(queue)-1]] <= nums[i]; queue = queue[:len(queue)-1] {
		}
		queue = append(queue, i)
		if i >= k-1 {
			result = append(result, nums[queue[0]])
		}
	}
	return result
}
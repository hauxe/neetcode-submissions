func maxSlidingWindow(nums []int, k int) []int {
	result := []int{}
	queue := []int{} // index only
	for i := range nums {
		if i >= k && len(queue) > 0 && i-queue[0]+1 > k {
			queue = queue[1:]
		}
		for ; len(queue) > 0 && nums[i] > nums[queue[len(queue)-1]]; queue = queue[:len(queue)-1] {
		}
		queue = append(queue, i)
		if i >= k-1 {
			result = append(result, nums[queue[0]])
		}
	}
	return result
}
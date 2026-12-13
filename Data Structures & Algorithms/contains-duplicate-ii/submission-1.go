func containsNearbyDuplicate(nums []int, k int) bool {
	window := make(map[int]struct{}, k)
	for i, n := range nums {
		if _, exist := window[n]; exist {
			return true
		}
		window[n] = struct{}{}
		if i >= k {
			delete(window, nums[i-k])
		}
	}
	return false
}
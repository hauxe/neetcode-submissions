func containsNearbyDuplicate(nums []int, k int) bool {
	for i := range nums {
		for j := 1; j <= k && j+i < len(nums); j++ {
			if nums[i] == nums[i+j] {
				return true
			}
		}
	}
	return false
}
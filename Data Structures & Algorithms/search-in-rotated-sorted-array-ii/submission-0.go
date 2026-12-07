func search(nums []int, target int) bool {
	n := len(nums)
	begin, end := 0, n-1
	for begin <= end {
		fmt.Println(begin, end)
		middle := (begin + end) / 2
		if nums[middle] == target || nums[begin] == target || nums[end] == target {
			return true
		}
		switch {
		case nums[middle] < nums[end]:
			switch {
			case nums[middle] < target && target < nums[end]:
				begin = middle + 1
			default:
				end = middle - 1
			}

		case nums[middle] > nums[end]:
			switch {
			case nums[begin] < target && target < nums[middle]:
				end = middle - 1
			default:
				begin = middle + 1
			}
		default:
			switch {
			case middle-1 >= 0 && nums[middle] == nums[middle-1]:
				begin = middle + 1
			case middle+1 < n && nums[middle] == nums[middle+1]:
				end = middle - 1
			default:
				return false
			}
		}
	}
	return false
}
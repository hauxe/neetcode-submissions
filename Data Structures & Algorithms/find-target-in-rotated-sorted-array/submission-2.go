func search(nums []int, target int) int {
	index := -1
	begin, end := 0, len(nums)-1
	for begin <= end {
		middle := (begin + end) / 2
		switch {
		case nums[middle] < nums[end]:
			switch {
			case nums[end] < target:
				end = middle - 1
			case nums[end] > target:
				switch {
				case nums[middle] < target:
					begin = middle + 1
				case nums[middle] > target:
					end = middle - 1
				default:
					return middle
				}
			default:
				return end
			}
		default:
			switch {
			case nums[begin] < target:
				switch {
				case nums[middle] < target:
					begin = middle + 1
				case nums[middle] > target:
					end = middle - 1
				default:
					return middle
				}
			case nums[begin] > target:
				begin = middle + 1
			default:
				return begin
			}
		}
	}

	return index
}
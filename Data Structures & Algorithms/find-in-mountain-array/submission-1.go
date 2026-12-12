func findInMountainArray(target int, mountainArr *MountainArray) int {
	idx := doFindInMountainArray(target, mountainArr, 0, mountainArr.length()-1)
	if idx == -1 {
		return idx
	}
	tryIdx := doFindInMountainArray(target, mountainArr, 0, idx)
	if tryIdx == -1 {
		return idx
	}
	return min(tryIdx, idx)
}
func doFindInMountainArray(target int, mountainArr *MountainArray, begin int, end int) int {
	for begin <= end {
		middle := (begin + end) / 2
		middleVal := mountainArr.get(middle)
		if middleVal == target {
			return middle
		}
		prev := middle - 1
		prevVal := math.MinInt
		if prev >= begin {
			prevVal = mountainArr.get(prev)
		}
		next := middle + 1
		nextVal := math.MinInt
		if next <= end {
			nextVal = mountainArr.get(next)
		}
		switch {
		case (next > end && prevVal > middleVal) || (prev < begin && middleVal > nextVal) || (prevVal > middleVal && middleVal > nextVal):
			// down
			switch {
			case middleVal > target:
				begin = middle + 1
			case middleVal < target:
				end = middle - 1
			}
		case (next > end && prevVal < middleVal) || (prev < begin && middleVal < nextVal) || (prevVal < middleVal && middleVal < nextVal):
			// up
			switch {
			case middleVal > target:
				end = middle - 1
			case middleVal < target:
				begin = middle + 1
			}
		default:
			idx1 := doFindInMountainArray(target, mountainArr, 0, middle-1)
			if idx1 > -1 {
				return idx1
			}
			return doFindInMountainArray(target, mountainArr, middle+1, end)

		}
	}
	return -1
}
func findClosestElements(arr []int, k int, x int) []int {
	left, right := 0, len(arr)-1
	for right-left+1 > k {
		switch {
		case x-arr[left] > arr[right]-x:
			// no matter the negative the movement still correct
			left++
		default:
			// in case of equal, we prioritize the left so right need to move
			right--
		}
	}
	return arr[left : right+1]
}
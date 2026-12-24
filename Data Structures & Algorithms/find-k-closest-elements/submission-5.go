func findClosestElements(arr []int, k int, x int) []int {
	left, right := 0, len(arr)-k-1
	for left <= right {
		mid := (left + right) / 2
		switch {
		case x-arr[mid] > arr[mid+k]-x:
			left = mid + 1
		default:
		right = mid - 1
			
		}
	}
	return arr[left : left+k]
}
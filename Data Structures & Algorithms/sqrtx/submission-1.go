func mySqrt(x int) int {
	if x == 0 {
		return 0
	}
	if x <= 2 {
		return 1
	}
	begin, end := 1, x/2
	middle := 1
	for begin <= end {
		middle = (begin + end) / 2
		pow := middle * middle
		switch {
		case pow < x:
			begin = middle + 1
		case pow > x:
			end = middle - 1
		default:
			return middle
		}
	}
	if middle*middle > x {
		return middle - 1
	}
	return middle
}
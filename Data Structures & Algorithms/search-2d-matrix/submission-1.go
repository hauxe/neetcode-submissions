func searchMatrix(matrix [][]int, target int) bool {
	if len(matrix) == 0 || len(matrix[0]) == 0 {
		return false
	}
	m, n := len(matrix), len(matrix[0])
	begin, end := 0, m*n-1
	for begin <= end {
		middle := (begin + end) / 2
		i, j := middle/n, middle%n
		switch {
		case matrix[i][j] < target:
			begin = middle + 1
		case matrix[i][j] > target:
			end = middle - 1
		default:
			return true
		}
	}
	return false
}
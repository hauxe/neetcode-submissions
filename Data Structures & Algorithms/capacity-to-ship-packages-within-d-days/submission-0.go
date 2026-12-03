func shipWithinDays(weights []int, days int) int {
	maxValue, total := 0, 0
	for i := range weights {
		maxValue = max(maxValue, weights[i])
		total += weights[i]
	}
	minW := math.MaxInt
	minVal, maxVal := maxValue, total
	for minVal <= maxVal {
		middle := (minVal + maxVal) / 2
		candidate := 0
		ship := middle
		for i := range weights {
			if ship < weights[i] {
				candidate++
				ship = middle
			}
			ship -= weights[i]
		}
		if ship < middle {
			candidate++
		}
		switch {
		case candidate <= days:
			minW = min(minW, middle)
			maxVal = middle - 1
		default:
			minVal = middle + 1
		}
	}
	return minW
}
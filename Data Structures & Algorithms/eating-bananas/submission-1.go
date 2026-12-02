func minEatingSpeed(piles []int, h int) int {
	minValue, maxValue := 0, 0
	total := 0
	for i := range piles {
		maxValue = max(maxValue, piles[i])
		total += piles[i]
	}
	minValue = total / h
	if total%h > 0 {
		minValue++
	}
	minK := math.MaxInt
	for minValue <= maxValue {
		middle := (minValue + maxValue) / 2
		candidateHour := 0
		for i := range piles {
			candidateHour += piles[i] / middle
			if piles[i]%middle > 0 {
				candidateHour++
			}
		}
		switch {
		case candidateHour <= h:
			maxValue = middle - 1
			minK = min(minK, middle)
		case candidateHour > h:
			minValue = middle + 1
		}
	}
	return minK
}
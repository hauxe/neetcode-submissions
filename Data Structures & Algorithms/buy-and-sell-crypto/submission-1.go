func maxProfit(prices []int) int {
	buy, sell := 0, 1
	maxP := 0
	for ; sell < len(prices); sell++ {
		maxP = max(maxP, prices[sell]-prices[buy])
		if prices[sell] < prices[buy] {
			buy = sell
		}
	}
	return maxP
}
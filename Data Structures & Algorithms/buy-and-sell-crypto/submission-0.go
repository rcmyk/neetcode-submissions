func maxProfit(prices []int) int {
	if len(prices) == 0 {
		return 0
	}
	prevLow := prices[0]
	result := 0
	for i := 1; i < len(prices); i++ {
		result = max(result, prices[i] - prevLow)
		prevLow = min(prevLow, prices[i])
	}
	return result
}

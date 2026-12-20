func permute(nums []int) [][]int {
	result := make([][]int, 0, fact(len(nums)))
	var bt func(start int)
	bt = func(start int) {
		if start == len(nums) {
			result = append(result, slices.Clone(nums))
			return
		}

		for i := start; i < len(nums); i++ {
			nums[start], nums[i] = nums[i], nums[start]
			bt(start + 1)	
			nums[start], nums[i] = nums[i], nums[start]
		}
	}
	bt(0)
	return result
}

func fact(n int) int {
	res := 1
	i := 1
	for ;i <= n; i++ {
		res *= i
	}
	return res
}

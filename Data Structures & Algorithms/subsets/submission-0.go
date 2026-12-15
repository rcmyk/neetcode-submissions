func subsets(nums []int) [][]int {
	result := [][]int{}
	n := uint64(1) << len(nums)
	for i := range n {
		res := []int{}	
		for j := range len(nums) {
			if i & (1 << j)	!= 0 {
				res = append(res, nums[j])
			}
		}
		result = append(result, res)
	}
	return result
}


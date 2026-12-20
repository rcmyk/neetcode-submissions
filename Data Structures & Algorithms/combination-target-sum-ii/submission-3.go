func combinationSum2(nums []int, target int) [][]int {
	sort.Ints(nums)
	var backtrack func(index, remaining int)
	result := [][]int{}
	path := []int{}
	backtrack = func(index, remaining int) {
		if remaining == 0 {
			cpy := slices.Clone(path)
			result = append(result, cpy)
			return
		}
		for i := index; i < len(nums); i++ {
			if i > index && nums[i] == nums[i-1] {
				continue
			}
			if nums[i] > remaining {
				break
			}
			if nums[i] <= remaining {
				path = append(path, nums[i])
				backtrack(i+1, remaining-nums[i])
				path = path[:len(path)-1]
			}
		}
	}
	backtrack(0, target)

	return result
}

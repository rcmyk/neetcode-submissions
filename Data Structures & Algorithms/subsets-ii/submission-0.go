func subsetsWithDup(nums []int) [][]int {
	sort.Ints(nums)

	result := make([][]int, 0, 1<<len(nums))
	path := make([]int, 0, len(nums))

	var backtrack func(start int)
	backtrack = func(start int) {
		// Copy path so future mutations don't overwrite saved subsets
		subset := make([]int, len(path))
		copy(subset, path)
		result = append(result, subset)

		for i := start; i < len(nums); i++ {
			if i > start && nums[i] == nums[i-1] {
				continue
			}
			path = append(path, nums[i]) // choose
			backtrack(i + 1)             // explore
			path = path[:len(path)-1]    // unchoose
		}
	}

	backtrack(0)
	return result
}

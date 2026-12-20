import (
	"slices"
)

func combinationSum(nums []int, target int) [][]int {
	var backtrack func(index int)
	result := [][]int{}
	path := []int{}
	backtrack = func(index int) {
		sum := Sum(path)
		if sum == target {
			result = append(result, slices.Clone(path))
		}
		for i := index; i < len(nums); i++ {
			if sum + nums[i] <= target {
				path = append(path, nums[i])
				backtrack(i)
				path = path[:len(path)-1]
			}
		}
	}
	backtrack(0)

	return result
}

func Sum(a []int) (total int) {
	for _, v := range a {
		total += v
	}
	return total
}
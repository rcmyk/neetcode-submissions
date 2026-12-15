func subsets(nums []int) [][]int {
	n := uint64(1) << len(nums)
	result := make([][]int, n)

	totalElements := n * (n>>1)
	backing := make([]int, totalElements)
	offset := 0

	for i := range n {
		count := bits.OnesCount64(i)
		res := backing[offset : offset + count : offset + count]
		offset += count

		idx := 0
		for x := i; x != 0; x &= x - 1 {
			j := bits.TrailingZeros64(x)
			res[idx] = nums[j]
			idx++
		}
		result[i] = res
	}
	return result
}


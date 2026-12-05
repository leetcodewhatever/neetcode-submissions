func permute(nums []int) [][]int {
	result := [][]int{}
	used := make([]bool, len(nums))

	var dfs func(permutation []int)
	dfs = func(permutation []int) {
		if len(permutation) == len(nums) {
			snapshot := make([]int, len(permutation))
			copy(snapshot, permutation)
			result = append(result, snapshot)
			return
		}

		for i := 0; i < len(nums); i++ {
			if used[i] {
				continue
			}

			used[i] = true
			permutation = append(permutation, nums[i])

			dfs(permutation)

			// backtrack
			permutation = permutation[:len(permutation)-1]
			used[i] = false
		}
	}

	dfs([]int{})
	return result
}

func combinationSum(nums []int, target int) [][]int {
    result := [][]int{}

	var dfs func(current []int, i, total int)
	dfs = func(current []int, i, total int){
		
		if total == target {
		   snapshot := make([]int, len(current))
		   copy(snapshot, current)
		   result = append(result, snapshot)
		   return
		}

		if i >= len(nums) || total > target {
			return
		}

        // use the same index, since reusing is allowed.
		current = append(current, nums[i])
		dfs(current, i, total + nums[i])
        
		// exclude nums[i] and move to the next number.
		current = current[:len(current)-1]
		dfs(current, i+1, total)

	}
	dfs([]int{}, 0, 0)
	return result
}

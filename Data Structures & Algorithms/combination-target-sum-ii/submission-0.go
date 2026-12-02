func combinationSum2(candidates []int, target int) [][]int {
	sort.Ints(candidates)

    result := [][]int{}
	var dfs func(current []int, start, total int)
	dfs = func(current []int, start, total int) {
        if total == target {
			snapshot := make([]int, len(current))
			copy(snapshot, current)
			result = append(result, snapshot)
			return
		}

        for i := start; i < len(candidates); i++ {
			// skip duplicates
			// only one branch with one
			if i > start && candidates[i] == candidates[i-1] {
				continue
			}
            
			// prune
			// do not explore branches that exeed target
			if total + candidates[i] > target {
				break
			}

			current = append(current, candidates[i])
			dfs(current, i + 1, total+candidates[i])


			// backtrack
			current = current[:len(current)-1]
		}

		
	}
	dfs([]int{}, 0, 0)
	return result
}

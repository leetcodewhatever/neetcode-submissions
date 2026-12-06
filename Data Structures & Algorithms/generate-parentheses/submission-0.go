func generateParenthesis(n int) []string {
    result := []string{}
	var dfs func(path []byte,  left, right int)
	dfs = func(path []byte, left, right int) {
		if len(path) == 2*n {
			result = append(result, string(path))
			return
		}

		if left < n {
           path = append(path, '(')
		   dfs(path, left + 1, right)
		   // backtrack
		   path = path[:len(path)-1]
		}

		if right < left {
			path = append(path, ')')
			dfs(path, left, right + 1)
			// backtrack
			path = path[:len(path)-1]
		}
	}

	dfs([]byte{}, 0, 0)
	return result

}

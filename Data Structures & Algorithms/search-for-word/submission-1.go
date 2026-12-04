func exist(board [][]byte, word string) bool {
	// 用forloop 掃格子，掃到首字母時可以開啟一個recursive：On*1 or 1*On
	// 每次檢查上下左右的格子中有沒有題目要的下一個單字
	// 外層紀錄已經用過的格子，遇到則跳過
	// 終止條件為用過的格子長度同word
    var dfs func(wordIndex int, pointer [2]int) bool

    dfs = func(wordIndex int, pointer [2]int) bool {
        row, col := pointer[0], pointer[1]

        // Check boundary
        if row < 0 || row >= len(board) ||
            col < 0 || col >= len(board[row]) {
            return false
        }

        // Check character
        val := board[row][col]
        if val != word[wordIndex] {
            return false
        }

        // Base case
        if wordIndex == len(word)-1 {
            return true
        }

        // Mark as visited
        board[row][col] = '#'

        // Explore four directions with short-circuit evaluation
        found := dfs(wordIndex+1, [2]int{row-1, col}) ||
            dfs(wordIndex+1, [2]int{row+1, col}) ||
            dfs(wordIndex+1, [2]int{row, col-1}) ||
            dfs(wordIndex+1, [2]int{row, col+1})

        // Restore original state
        board[row][col] = val

        return found
    }

    for i, line := range board {
        for j := range line {
            if dfs(0, [2]int{i, j}) {
                return true
            }
        }
    }

    return false}

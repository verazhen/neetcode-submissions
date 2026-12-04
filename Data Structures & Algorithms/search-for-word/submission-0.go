func exist(board [][]byte, word string) bool {
	// 用forloop 掃格子，掃到首字母時可以開啟一個recursive：On*1 or 1*On
	// 每次檢查上下左右的格子中有沒有題目要的下一個單字
	// 外層紀錄已經用過的格子，遇到則跳過
	// 終止條件為用過的格子長度同word
	wordIndex := 0
	indexMap := map[[2]int]bool{}

	var dfs func(pointer [2]int)bool
	dfs = func(pointer [2]int) bool {
		//check valid
		if pointer[0] < 0 || pointer[0] >= len(board) || pointer[1] < 0 || pointer[1] >= len(board[pointer[0]]){
			return false
		}

		if indexMap[pointer] {
			return false
		}

		if board[pointer[0]][pointer[1]] != word[wordIndex]{
			return false
		}

		wordIndex++
		indexMap[pointer] = true

		if wordIndex == len(word){
			return true
		}


		if ok := dfs([2]int{pointer[0]-1,pointer[1]});ok{
			return true
		}
		if ok := dfs([2]int{pointer[0]+1,pointer[1]});ok{
			return true
		}
		if ok := dfs([2]int{pointer[0],pointer[1]-1});ok{
			return true
		}
		if ok := dfs([2]int{pointer[0],pointer[1]+1});ok{
			return true
		}

		wordIndex--
		indexMap[pointer] = false
		return false
	}

	for i, line := range board{
		for j := range line{
			//start dfs
			wordIndex = 0
			indexMap = map[[2]int]bool{}
			if ok:=dfs([2]int{i,j});ok{
				return true
			}
		}
	}
	return false
}

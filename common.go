package main

// Direction vectors for diagonal moves
var (
	UP_LEFT_DIR    = []int{-1, -1}
	UP_RIGHT_DIR   = []int{-1, 1}
	DOWN_LEFT_DIR  = []int{1, -1}
	DOWN_RIGHT_DIR = []int{1, 1}
)

// Direction groups for convenience
var (
	UP_DIRECTIONS   = [][]int{UP_LEFT_DIR, UP_RIGHT_DIR}
	DOWN_DIRECTIONS = [][]int{DOWN_LEFT_DIR, DOWN_RIGHT_DIR}
	ALL_DIRECTIONS  = [][]int{UP_LEFT_DIR, UP_RIGHT_DIR, DOWN_LEFT_DIR, DOWN_RIGHT_DIR}
)

// getOppositeDirection returns the opposite direction vector
func getOppositeDirection(direction []int) []int {
	return []int{-direction[0], -direction[1]}
}

// removeDirection removes a specific direction from a list of directions
func removeDirection(directions [][]int, directionToRemove []int) [][]int {
	result := make([][]int, 0, len(directions))
	for _, dir := range directions {
		if !(dir[0] == directionToRemove[0] && dir[1] == directionToRemove[1]) {
			result = append(result, dir)
		}
	}
	return result
}

func isPromotionRow(row int, color string) bool {
	return (color == "W" && row == 0) || (color == "B" && row == 7)
}

// isValidMove checks if a move to the given position is valid (within bounds and empty)
func isValidMove(board Board, row int, col int) bool {
	return row >= 0 && row < 8 && col >= 0 && col < 8 && board[row][col] == ""
}

// isValidCapture checks if a capture is valid (within bounds, landing square empty, capture square has enemy piece)
func isValidCapture(board Board, captureRow, captureCol, landingRow, landingCol int, color string) bool {
	return isValidMove(board, landingRow, landingCol) &&
		board[captureRow][captureCol] != "" &&
		board[captureRow][captureCol][0:1] != color
}

// isValidCaptureWithTracking checks if a capture is valid and the piece hasn't been captured yet
func isValidCaptureWithTracking(board Board, captureRow, captureCol, landingRow, landingCol int, color string, capturedPositions []PiecePosition) bool {
	// Check basic capture validity
	if !isValidCapture(board, captureRow, captureCol, landingRow, landingCol, color) {
		return false
	}

	// Check if this position has already been captured in this sequence
	for _, pos := range capturedPositions {
		if pos.Row == captureRow && pos.Col == captureCol {
			return false
		}
	}

	return true
}

// ApplyMove applies a move to a board and returns a new board with the move executed
func ApplyMove(board Board, move Move) Board {
	// Create a deep copy of the board
	newBoard := make(Board, len(board))
	for i := range board {
		newBoard[i] = make([]string, len(board[i]))
		copy(newBoard[i], board[i])
	}

	// Remove the starting piece from its original position
	if len(move.Positions) > 0 {
		startPos := move.Positions[0]
		newBoard[startPos.Row][startPos.Col] = ""
	}

	// Remove all captured pieces
	for _, capture := range move.Captures {
		newBoard[capture.Row][capture.Col] = ""
	}

	// Place the piece at its final position
	if len(move.Positions) > 0 {
		finalPos := move.Positions[len(move.Positions)-1]
		newBoard[finalPos.Row][finalPos.Col] = finalPos.Piece
	}

	return newBoard
}

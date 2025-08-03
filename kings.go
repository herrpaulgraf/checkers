package main

// getPossibleMovesForKing returns all possible moves for a king piece (
func getPossibleMovesForKing(board Board, piece PiecePosition, color string) []Move {
	var simpleMoves = getSimpleMovesForKing(board, piece)
	var capturingMoves = buildAllCapturingMovesForKing(copyBoardWithoutMovingPiece(board, piece), piece, color, []PiecePosition{}, [][]int{})

	if len(capturingMoves) > 0 {
		return capturingMoves
	}

	return simpleMoves
}

// getMaxEmptySquaresInDirection finds the maximum number of empty squares in a given direction from a king position
func getMaxEmptySquaresInDirection(board Board, startRow, startCol int, direction []int) int {
	count := 0
	currentRow := startRow + direction[0]
	currentCol := startCol + direction[1]

	for currentRow >= 0 && currentRow < 8 && currentCol >= 0 && currentCol < 8 {
		if board[currentRow][currentCol] != "" {
			// Hit a piece, stop counting
			break
		}
		count++
		currentRow += direction[0]
		currentCol += direction[1]
	}

	return count
}

func getSimpleMovesForKing(board Board, piece PiecePosition) []Move {
	var moves []Move
	for _, dir := range ALL_DIRECTIONS {
		maxSquares := getMaxEmptySquaresInDirection(board, piece.Row, piece.Col, dir)

		// Generate moves for each empty square in this direction
		for i := 1; i <= maxSquares; i++ {
			newRow := piece.Row + (dir[0] * i)
			newCol := piece.Col + (dir[1] * i)

			newPosition := PiecePosition{Row: newRow, Col: newCol, Piece: piece.Piece}
			move := NewMove([]PiecePosition{piece, newPosition}, []PiecePosition{})
			moves = append(moves, *move)
		}
	}
	return moves
}

func hasNonEmptyValues(m map[int][]Move) bool {
	for _, v := range m {
		if len(v) > 0 {
			return true
		}
	}
	return false
}

// buildAllCapturingMovesForKing finds all possible capturing moves for a king, including multiple captures
func buildAllCapturingMovesForKing(board Board, piece PiecePosition, color string, capturedPositions []PiecePosition, forbiddenCaptureDirections [][]int) []Move {
	var capturingMoves []Move

	captureDirections := ALL_DIRECTIONS
	for _, forbiddenDir := range forbiddenCaptureDirections {
		captureDirections = removeDirection(captureDirections, forbiddenDir)
	}

	for _, dir := range captureDirections {
		captureRow, captureCol, landingCoords := calculateCaptureAndLandingsForKing(board, piece.Row, piece.Col, dir)
		var landingCoordFurtherMoves map[int][]Move = make(map[int][]Move)
		for i, landingCoord := range landingCoords {
			landingRow, landingCol := landingCoord[0], landingCoord[1]
			if isValidCaptureWithTracking(board, captureRow, captureCol, landingRow, landingCol, color, capturedPositions) {
				newCaptured := append(capturedPositions, PiecePosition{Row: captureRow, Col: captureCol, Piece: board[captureRow][captureCol]})
				newPiece := PiecePosition{Row: landingRow, Col: landingCol, Piece: piece.Piece}
				// remove the opposite direction from the capture directions - we can't go back
				forbiddenCaptureDirections := [][]int{getOppositeDirection(dir)}

				if i != len(landingCoords)-1 {
					forbiddenCaptureDirections = append(forbiddenCaptureDirections, dir)
				}

				// Recursively look for further captures
				furtherMoves := buildAllCapturingMovesForKing(board, newPiece, color, newCaptured, forbiddenCaptureDirections)
				landingCoordFurtherMoves[i] = furtherMoves
			}
		}
		// if in landingCoordFurtherMoves there is at least one key with non-empty value, remove the keys with empty values
		if hasNonEmptyValues(landingCoordFurtherMoves) {
			for k, v := range landingCoordFurtherMoves {
				if len(v) == 0 {
					delete(landingCoordFurtherMoves, k)
				}
			}
		}
		for i, furtherMoves := range landingCoordFurtherMoves {
			landingRow, landingCol := landingCoords[i][0], landingCoords[i][1]
			newPiece := PiecePosition{Row: landingRow, Col: landingCol, Piece: piece.Piece}
			if len(furtherMoves) > 0 {
				for _, fm := range furtherMoves {
					// Prepend this capture to the sequence
					combined := CombineMoves(Move{
						Positions: []PiecePosition{piece, newPiece},
						Captures:  []PiecePosition{{Row: captureRow, Col: captureCol, Piece: board[captureRow][captureCol]}},
					}, fm)
					capturingMoves = append(capturingMoves, *combined)
				}
			} else {
				move := NewMove([]PiecePosition{piece, newPiece}, []PiecePosition{{Row: captureRow, Col: captureCol, Piece: board[captureRow][captureCol]}})
				capturingMoves = append(capturingMoves, *move)
			}
		}
	}

	return capturingMoves
}

// calculateCaptureAndLandingsForKing calculates capture and landing positions from a starting position and direction,
// considering empty squares before the capture and multiple landing options after the capture
func calculateCaptureAndLandingsForKing(board Board, startRow, startCol int, dir []int) (captureRow, captureCol int, landingRowColPairs [][2]int) {
	// Find how many empty squares we can skip before finding an opponent
	emptyBeforeCaptureCount := getMaxEmptySquaresInDirection(board, startRow, startCol, dir)

	// Calculate the position of the last empty square before the capture
	lastEmptySquareBeforeCaptureRow := startRow + (dir[0] * emptyBeforeCaptureCount)
	lastEmptySquareBeforeCaptureCol := startCol + (dir[1] * emptyBeforeCaptureCount)

	// Calculate the position of the capture and the first landing
	captureRow, captureCol, firstLandingRow, firstLandingCol := calculateCaptureAndLandingForMan(lastEmptySquareBeforeCaptureRow, lastEmptySquareBeforeCaptureCol, dir)

	// Find how many empty squares are there after the capture
	emptyAfterCaptureCount := getMaxEmptySquaresInDirection(board, captureRow, captureCol, dir)

	// Calculate the position of the first landing square after the capture

	// Generate landing coordinates for each empty square
	for i := 0; i < emptyAfterCaptureCount; i++ {
		finalRow := firstLandingRow + (dir[0] * i)
		finalCol := firstLandingCol + (dir[1] * i)
		landingRowColPairs = append(landingRowColPairs, [2]int{finalRow, finalCol})
	}

	return
}

package main

// getPossibleMovesForMan returns all possible moves for a man piece
func getPossibleMovesForMan(board Board, piece PiecePosition, color string) []Move {
	var simpleMoves []Move
	var captureMoves []Move

	simpleMoveDirections := getPossibleMoveDirections(piece, false)

	for _, dir := range simpleMoveDirections {
		newRow := piece.Row + dir[0]
		newCol := piece.Col + dir[1]
		if isValidMove(board, newRow, newCol) {
			// Check if this move promotes the man to king
			finalPiece := piece.Piece
			if (color == "W" && newRow == 0) || (color == "B" && newRow == 7) {
				finalPiece = color + "K" // Promote to king
			}
			newMove := NewMove([]PiecePosition{piece, {Row: newRow, Col: newCol, Piece: finalPiece}}, []PiecePosition{})
			simpleMoves = append(simpleMoves, *newMove)
		}
	}

	captureMoves = buildAllCapturingMovesForMan(copyBoardWithoutMovingPiece(board, piece), piece, color, []PiecePosition{}, [][]int{})

	if len(captureMoves) > 0 {
		return captureMoves
	}

	return simpleMoves
}

func buildAllCapturingMovesForMan(board Board, piece PiecePosition, color string, capturedPositions []PiecePosition, forbiddenCaptureDirections [][]int) []Move {
	var capturingMoves []Move

	captureDirections := ALL_DIRECTIONS
	for _, forbiddenDir := range forbiddenCaptureDirections {
		captureDirections = removeDirection(captureDirections, forbiddenDir)
	}

	for _, dir := range captureDirections {
		captureRow, captureCol, landingRow, landingCol := calculateCaptureAndLandingForMan(piece.Row, piece.Col, dir)
		if isValidCaptureWithTracking(board, captureRow, captureCol, landingRow, landingCol, color, capturedPositions) {
			// check if the landing position is in a promotion row
			var newPiece string
			var promotedDuringCapture bool = false
			if isPromotionRow(landingRow, color) {
				newPiece = piece.Piece[0:1] + "K"
				promotedDuringCapture = true
			} else {
				newPiece = piece.Piece
			}
			newPosition := PiecePosition{Row: landingRow, Col: landingCol, Piece: newPiece}
			capturedPiece := PiecePosition{Row: captureRow, Col: captureCol, Piece: board[captureRow][captureCol]}
			newCapturedPositions := append(capturedPositions, capturedPiece)
			move := NewMove([]PiecePosition{piece, newPosition}, []PiecePosition{capturedPiece})
			forbiddenCaptureDirections := [][]int{getOppositeDirection(dir)}
			if promotedDuringCapture {
				forbiddenCaptureDirections = append(forbiddenCaptureDirections, dir)
			}

			var capturingMovesFromNewPosition []Move
			if !promotedDuringCapture {
				capturingMovesFromNewPosition = buildAllCapturingMovesForMan(board, newPosition, color, newCapturedPositions, forbiddenCaptureDirections)
			} else {
				capturingMovesFromNewPosition = buildAllCapturingMovesForKing(board, newPosition, color, newCapturedPositions, forbiddenCaptureDirections)
			}

			if len(capturingMovesFromNewPosition) == 0 {
				capturingMoves = append(capturingMoves, *move)
			} else {
				var capturingMovesFromThisPosition []Move
				for _, capturingMoveFromNewPosition := range capturingMovesFromNewPosition {
					// combine the move with the capturing move from the new position
					capturingMoveFromThisPosition := CombineMoves(*move, capturingMoveFromNewPosition)
					capturingMovesFromThisPosition = append(capturingMovesFromThisPosition, *capturingMoveFromThisPosition)
				}
				capturingMoves = append(capturingMoves, capturingMovesFromThisPosition...)
			}
		}
	}
	return capturingMoves
}

// calculateCaptureAndLandingForMan calculates capture and landing positions from a starting position and direction
func calculateCaptureAndLandingForMan(startRow, startCol int, dir []int) (captureRow, captureCol, landingRow, landingCol int) {
	captureRow = startRow + dir[0]
	captureCol = startCol + dir[1]
	landingRow = captureRow + dir[0]
	landingCol = captureCol + dir[1]
	return
}

// getPossibleMoveDirections returns a list of one-step directions for a given piece
func getPossibleMoveDirections(piece PiecePosition, isCapturing bool) [][]int {
	pieceType := piece.Piece

	color := pieceType[0:1] // W or B
	isKing := pieceType[1:2] == "K"

	if isKing || isCapturing {
		// Kings can move in all 4 diagonal directions; men can capture in all 4 diagonal directions
		return ALL_DIRECTIONS
	} else {
		// Men can only move forward (up for white, down for black)
		if color == "W" {
			return UP_DIRECTIONS
		} else {
			return DOWN_DIRECTIONS
		}
	}
}

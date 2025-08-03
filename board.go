package main

import (
	"fmt"
	"strings"
)

// GetNextMoveSide determines which side should make the next move
func GetNextMoveSide(moves []Move) string {
	if len(moves)%2 == 0 {
		return "W" // Even number of moves means white's turn
	}
	return "B" // Odd number of moves means black's turn
}

// FindPiecesByColor finds all pieces of a specific color on the board
func FindPiecesByColor(board Board, color string) []PiecePosition {
	var pieces []PiecePosition

	for row := 0; row < len(board); row++ {
		for col := 0; col < len(board[row]); col++ {
			piece := board[row][col]
			if piece != "" && strings.HasPrefix(piece, color) {
				pieces = append(pieces, PiecePosition{
					Row:   row,
					Col:   col,
					Piece: piece,
				})
			}
		}
	}

	return pieces
}

func copyBoardWithoutMovingPiece(board Board, piece PiecePosition) Board {
	newBoard := make(Board, len(board))
	for i := range board {
		newBoard[i] = make([]string, len(board[i]))
		copy(newBoard[i], board[i])
	}
	newBoard[piece.Row][piece.Col] = ""
	return newBoard
}

// getPossibleMovesForPiece returns all possible moves for a given piece on the board
func getPossibleMovesForPiece(board Board, piece PiecePosition) []Move {
	pieceType := piece.Piece

	color := pieceType[0:1] // W or B
	isKing := pieceType[1:2] == "K"

	if isKing {
		return getPossibleMovesForKing(board, piece, color)
	} else {
		return getPossibleMovesForMan(board, piece, color)
	}
}

// GetPossibleMovesForBoard returns the possible moves for the current player given a board and move history
func GetPossibleMovesForBoard(board Board, moves []Move) map[string][]Move {
	possibleMoves := make(map[string][]Move)

	// Determine which color is moving next
	nextColor := GetNextMoveSide(moves)

	// Find all pieces of the current player's color
	currentPieces := FindPiecesByColor(board, nextColor)

	var capturingPossible = false
	// Generate possible moves for each piece
	for _, piece := range currentPieces {
		movesForPiece := getPossibleMovesForPiece(board, piece)
		pieceKey := fmt.Sprintf("%d,%d", piece.Row, piece.Col)
		if len(movesForPiece) > 0 {
			possibleMoves[pieceKey] = movesForPiece
			if len(movesForPiece[0].Captures) > 0 {
				capturingPossible = true
			}
		}
	}

	if capturingPossible {
		for pieceKey, moves := range possibleMoves {
			if len(moves[0].Captures) == 0 {
				delete(possibleMoves, pieceKey)
			}
		}
	}

	return possibleMoves
}

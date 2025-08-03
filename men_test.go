package main

import (
	"sort"
	"testing"
)

func TestManPromotionToKing(t *testing.T) {
	tests := []struct {
		name     string
		pieces   map[string]string // position -> piece (e.g., "11" -> "WM")
		piece    PiecePosition
		color    string
		expected string // expected final piece type after move
	}{
		{
			name: "white man promotes to king on simple move",
			pieces: map[string]string{
				"11": "WM", // white man at (1,1) that can move to promotion row
			},
			piece:    PiecePosition{Row: 1, Col: 1, Piece: "WM"},
			color:    "W",
			expected: "WK", // should become king
		},
		{
			name: "black man promotes to king on simple move",
			pieces: map[string]string{
				"61": "BM", // black man at (6,1) that can move to promotion row
			},
			piece:    PiecePosition{Row: 6, Col: 1, Piece: "BM"},
			color:    "B",
			expected: "BK", // should become king
		},
		{
			name: "white man does not promote on simple move",
			pieces: map[string]string{
				"21": "WM", // white man at (2,1) that cannot reach promotion row in one move
			},
			piece:    PiecePosition{Row: 2, Col: 1, Piece: "WM"},
			color:    "W",
			expected: "WM", // should remain man
		},
		{
			name: "black man does not promote on simple move",
			pieces: map[string]string{
				"51": "BM", // black man at (5,1) that cannot reach promotion row in one move
			},
			piece:    PiecePosition{Row: 5, Col: 1, Piece: "BM"},
			color:    "B",
			expected: "BM", // should remain man
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			board := createBoardWithPieces(tt.pieces)

			moves := getPossibleMovesForMan(board, tt.piece, tt.color)

			// Check that at least one move exists
			if len(moves) == 0 {
				t.Errorf("Expected at least one move, got none")
				return
			}

			// Check that the final piece type is correct
			found := false
			for _, move := range moves {
				if len(move.Positions) >= 2 {
					finalPiece := move.Positions[len(move.Positions)-1].Piece
					if finalPiece == tt.expected {
						found = true
						break
					}
				}
			}
			if !found {
				t.Errorf("Expected final piece type %s, but no move with that piece type found", tt.expected)
			}
		})
	}
}

func TestManPromotionToKingOnCapture(t *testing.T) {
	tests := []struct {
		name     string
		pieces   map[string]string // position -> piece (e.g., "21" -> "WM")
		piece    PiecePosition
		color    string
		expected string // expected final piece type after capture
	}{
		{
			name: "white man promotes to king on capture",
			pieces: map[string]string{
				"12": "BM", // black piece to capture
				"21": "WM", // white man that will capture and promote
			},
			piece:    PiecePosition{Row: 2, Col: 1, Piece: "WM"}, // (2,1) is a black square
			color:    "W",
			expected: "WK", // should become king
		},
		{
			name: "black man promotes to king on capture",
			pieces: map[string]string{
				"52": "BM", // black man that will capture and promote
				"63": "WM", // white piece to capture
			},
			piece:    PiecePosition{Row: 5, Col: 2, Piece: "BM"}, // (5,2) is a black square
			color:    "B",
			expected: "BK", // should become king
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			board := createBoardWithPieces(tt.pieces)

			moves := getPossibleMovesForMan(board, tt.piece, tt.color)

			// Check that at least one capture move exists
			if len(moves) == 0 {
				t.Errorf("Expected at least one capture move, got none")
				return
			}

			// Check that the final piece type is correct
			found := false
			for _, move := range moves {
				if len(move.Captures) > 0 && len(move.Positions) >= 2 {
					finalPiece := move.Positions[len(move.Positions)-1].Piece
					if finalPiece == tt.expected {
						found = true
						break
					}
				}
			}
			if !found {
				t.Errorf("Expected final piece type %s after capture, but no move with that piece type found", tt.expected)
			}
		})
	}
}

func TestPromotionToKingDuringCapture(t *testing.T) {
	tests := []struct {
		name              string
		pieces            map[string]string // position -> piece (e.g., "21" -> "WM")
		piece             PiecePosition
		color             string
		expected          string // expected final piece type after capture
		expectedCaptures  int    // expected number of captures
		expectedPositions int    // expected number of positions
	}{
		{
			name: "white man promotes to king during capture and continues capturing",
			pieces: map[string]string{
				"12": "BM", // first black piece to capture
				"21": "WM", // white man that will capture and promote
				"25": "BM", // second black piece to capture
			},
			piece:             PiecePosition{Row: 2, Col: 1, Piece: "WM"},
			color:             "W",
			expected:          "WK", // should become king
			expectedCaptures:  2,    // should capture 2 pieces
			expectedPositions: 3,    // should have 3 positions
		},
		{
			name: "black man promotes to king during capture and continues capturing",
			pieces: map[string]string{
				"52": "BM", // black man that will capture and promote
				"63": "WM", // first white piece to capture
				"65": "WM", // second white piece to capture
			},
			piece:             PiecePosition{Row: 5, Col: 2, Piece: "BM"},
			color:             "B",
			expected:          "BK", // should become king
			expectedCaptures:  2,    // should capture 2 pieces
			expectedPositions: 3,    // should have 3 positions
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			board := createBoardWithPieces(tt.pieces)

			moves := getPossibleMovesForMan(board, tt.piece, tt.color)

			// Check that at least one capture move exists
			if len(moves) == 0 {
				t.Errorf("Expected at least one capture move, got none")
				return
			}

			move := moves[0]
			// Check that the number of positions is correct
			if len(move.Positions) != 3 {
				t.Errorf("Expected %d positions in the move, got %d", tt.expectedPositions, len(move.Positions))
				return
			}

			// Check that the final piece type is correct
			finalPiece := move.Positions[len(move.Positions)-1].Piece
			if finalPiece != tt.expected {
				t.Errorf("Expected final piece type %s, got %s", tt.expected, finalPiece)
			}

			// Check that the number of captures is correct
			if len(move.Captures) != tt.expectedCaptures {
				t.Errorf("Expected %d captures, got %d", tt.expectedCaptures, len(move.Captures))
			}

			// Check that the piece was promoted during the sequence
			promoted := false
			for _, pos := range move.Positions {
				if pos.Piece == tt.expected {
					promoted = true
					break
				}
			}
			if !promoted {
				t.Errorf("Piece was not promoted to king during capture sequence")
			}
		})
	}
}

func TestWhiteManPromotesToKingCapturingTwoPieces(t *testing.T) {
	// Test scenario: White man at (4,5), black men at (3,4) and (1,2)
	// White man should be able to capture both black men and promote to king

	pieces := map[string]string{
		"45": "WM", // white man at (4,5)
		"34": "BM", // black man at (3,4) - first capture
		"12": "BM", // black man at (1,2) - second capture
	}

	board := createBoardWithPieces(pieces)
	piece := PiecePosition{Row: 4, Col: 5, Piece: "WM"}
	color := "W"

	moves := getPossibleMovesForMan(board, piece, color)

	// Check that at least one capture move exists
	if len(moves) == 0 {
		t.Errorf("Expected at least one move for white man at (4,5), got none")
		return
	}

	move := moves[0]
	if len(move.Captures) != 2 {
		t.Errorf("Expected 2 captures, got %d", len(move.Captures))
		return
	}

	finalPiece := move.Positions[len(move.Positions)-1].Piece
	if finalPiece != "WK" {
		t.Errorf("Expected final piece to be king, got %s", finalPiece)
		return
	}
	finalPosition := move.Positions[len(move.Positions)-1]
	if finalPosition.Row != 0 || finalPosition.Col != 1 {
		t.Errorf("Expected final position to be (0,1), got %d,%d", finalPosition.Row, finalPosition.Col)
		return
	}

}

func TestWhiteManMultipleCaptureMovesDetailed(t *testing.T) {
	// Test case: White man at h6, Black men at g7, e7, c5, b2, g5
	// Expected: White man should have 2 capturing moves - a short one and a long one

	// Create the specific board position
	board := createEmptyBoard()

	// Place white man at h6 (row 2, col 7)
	board[2][7] = "WM"

	// Place black men
	board[1][6] = "BM" // g7
	board[1][4] = "BM" // e7
	board[3][2] = "BM" // c5
	board[6][1] = "BM" // b2
	board[3][6] = "BM" // g5

	// Get possible moves for the white man
	whiteMan := PiecePosition{Row: 2, Col: 7, Piece: "WM"}
	moves := getPossibleMovesForMan(board, whiteMan, "W")

	// Filter for capture moves only
	var captureMoves []Move
	for _, move := range moves {
		if len(move.Captures) > 0 {
			captureMoves = append(captureMoves, move)
		}
	}

	// Verify we have exactly 2 capture moves
	if len(moves) != 2 || len(captureMoves) != 2 {
		t.Errorf("Expected 2 capture moves, got %d", len(captureMoves))
		t.Logf("All moves: %+v", moves)
		return
	}

	// Sort by number of captures
	sort.Slice(captureMoves, func(i, j int) bool {
		return len(captureMoves[i].Captures) < len(captureMoves[j].Captures)
	})

	shortCapture := captureMoves[0]
	longCapture := captureMoves[1]

	// Verify short capture details
	if len(shortCapture.Captures) != 1 {
		t.Errorf("Short capture should capture exactly 1 piece, got %d", len(shortCapture.Captures))
	}

	// Verify long capture details
	if len(longCapture.Captures) != 5 {
		t.Errorf("Long capture should capture 5 pieces, got %d", len(longCapture.Captures))
	}

	// Verify that both captures start from the same position (h6)
	if len(shortCapture.Positions) == 0 || len(longCapture.Positions) == 0 {
		t.Errorf("Both captures should have starting positions")
		return
	}

	startPosShortCapture := shortCapture.Positions[0]
	startPosLongCapture := longCapture.Positions[0]
	if startPosShortCapture.Row != 2 || startPosShortCapture.Col != 7 || startPosLongCapture.Row != 2 || startPosLongCapture.Col != 7 {
		t.Errorf("Expected both captures to start from (2,7), got (%d,%d)", startPosShortCapture.Row, startPosShortCapture.Col)
	}

	endPosShortCapture := shortCapture.Positions[len(shortCapture.Positions)-1]
	endPosLongCapture := longCapture.Positions[len(longCapture.Positions)-1]

	if endPosShortCapture.Row != 4 || endPosShortCapture.Col != 5 {
		t.Errorf("Expected short capture to end at (4,5), got (%d,%d)", startPosShortCapture.Row, startPosShortCapture.Col)
	}

	if endPosLongCapture.Row != 2 || endPosLongCapture.Col != 7 {
		t.Errorf("Expected short capture to end at (2,7), got (%d,%d)", startPosShortCapture.Row, startPosShortCapture.Col)
	}

	// Verify specific captures for short capture (should capture g5)
	expectedShortCaptures := []PiecePosition{{Row: 3, Col: 6, Piece: "BM"}} // g5
	if len(shortCapture.Captures) != len(expectedShortCaptures) {
		t.Errorf("Short capture should capture exactly %d pieces, got %d", len(expectedShortCaptures), len(shortCapture.Captures))
	} else {
		for i, expected := range expectedShortCaptures {
			if i < len(shortCapture.Captures) {
				actual := shortCapture.Captures[i]
				if actual.Row != expected.Row || actual.Col != expected.Col {
					t.Errorf("Short capture: expected capture at (%d,%d), got (%d,%d)", expected.Row, expected.Col, actual.Row, actual.Col)
				}
			}
		}
	}

	// Verify specific captures for long capture (should capture g7, e7, c5, b2)
	expectedLongCaptures := []PiecePosition{
		{Row: 1, Col: 6, Piece: "BM"}, // g7
		{Row: 1, Col: 4, Piece: "BM"}, // e7
		{Row: 3, Col: 2, Piece: "BM"}, // c5
		{Row: 6, Col: 1, Piece: "BM"}, // b2
		{Row: 3, Col: 6, Piece: "BM"}, // g5
	}
	if len(longCapture.Captures) != len(expectedLongCaptures) {
		t.Errorf("Long capture should capture exactly %d pieces, got %d", len(expectedLongCaptures), len(longCapture.Captures))
	} else {
		for i, expected := range expectedLongCaptures {
			if i < len(longCapture.Captures) {
				actual := longCapture.Captures[i]
				if actual.Row != expected.Row || actual.Col != expected.Col {
					t.Errorf("Long capture: expected capture at (%d,%d), got (%d,%d)", expected.Row, expected.Col, actual.Row, actual.Col)
				}
			}
		}
	}

	// Verify that the long capture promotes to king
	longCaptureFinalPiece := longCapture.Positions[len(longCapture.Positions)-1].Piece
	if longCaptureFinalPiece != "WK" {
		t.Errorf("Long capture should end with king, got %s", longCaptureFinalPiece)
	}

	// Verify that the short capture remains a man (no promotion)
	shortCaptureFinalPiece := shortCapture.Positions[len(shortCapture.Positions)-1].Piece
	if shortCaptureFinalPiece != "WM" {
		t.Errorf("Short capture should end with man, got %s", shortCaptureFinalPiece)
	}

	t.Logf("Short capture: %+v", shortCapture)
	t.Logf("Long capture: %+v", longCapture)
}

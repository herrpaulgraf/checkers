package main

import (
	"sort"
	"testing"
)

// Test for findPiecesByColor function
func TestFindPiecesByColor(t *testing.T) {
	tests := []struct {
		name     string
		board    Board
		color    string
		expected []PiecePosition
	}{
		{
			name:     "empty board - white pieces",
			board:    createEmptyBoard(),
			color:    "W",
			expected: []PiecePosition{},
		},
		{
			name:     "empty board - black pieces",
			board:    createEmptyBoard(),
			color:    "B",
			expected: []PiecePosition{},
		},
		{
			name: "board with white pieces only",
			board: func() Board {
				board := createEmptyBoard()
				board[0][0] = "WM"
				board[1][1] = "WK"
				board[2][2] = "WM"
				return board
			}(),
			color: "W",
			expected: []PiecePosition{
				{Row: 0, Col: 0, Piece: "WM"},
				{Row: 1, Col: 1, Piece: "WK"},
				{Row: 2, Col: 2, Piece: "WM"},
			},
		},
		{
			name: "board with black pieces only",
			board: func() Board {
				board := createEmptyBoard()
				board[5][5] = "BM"
				board[6][6] = "BK"
				board[7][7] = "BM"
				return board
			}(),
			color: "B",
			expected: []PiecePosition{
				{Row: 5, Col: 5, Piece: "BM"},
				{Row: 6, Col: 6, Piece: "BK"},
				{Row: 7, Col: 7, Piece: "BM"},
			},
		},
		{
			name: "board with mixed pieces - find white",
			board: func() Board {
				board := createEmptyBoard()
				board[0][0] = "WM"
				board[1][1] = "BK"
				board[2][2] = "WK"
				board[3][3] = "BM"
				return board
			}(),
			color: "W",
			expected: []PiecePosition{
				{Row: 0, Col: 0, Piece: "WM"},
				{Row: 2, Col: 2, Piece: "WK"},
			},
		},
		{
			name: "board with mixed pieces - find black",
			board: func() Board {
				board := createEmptyBoard()
				board[0][0] = "WM"
				board[1][1] = "BK"
				board[2][2] = "WK"
				board[3][3] = "BM"
				return board
			}(),
			color: "B",
			expected: []PiecePosition{
				{Row: 1, Col: 1, Piece: "BK"},
				{Row: 3, Col: 3, Piece: "BM"},
			},
		},
		{
			name: "board with invalid piece codes",
			board: func() Board {
				board := createEmptyBoard()
				board[0][0] = "WM"
				board[1][1] = "XX" // Invalid piece
				board[2][2] = "WK"
				board[3][3] = "YY" // Invalid piece
				return board
			}(),
			color: "W",
			expected: []PiecePosition{
				{Row: 0, Col: 0, Piece: "WM"},
				{Row: 2, Col: 2, Piece: "WK"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FindPiecesByColor(tt.board, tt.color)

			if len(result) != len(tt.expected) {
				t.Errorf("FindPiecesByColor() expected %d pieces, got %d", len(tt.expected), len(result))
				return
			}

			// Sort both slices for comparison (order doesn't matter)
			sort.Slice(result, func(i, j int) bool {
				if result[i].Row != result[j].Row {
					return result[i].Row < result[j].Row
				}
				return result[i].Col < result[j].Col
			})

			sort.Slice(tt.expected, func(i, j int) bool {
				if tt.expected[i].Row != tt.expected[j].Row {
					return tt.expected[i].Row < tt.expected[j].Row
				}
				return tt.expected[i].Col < tt.expected[j].Col
			})

			for i, piece := range result {
				expected := tt.expected[i]
				if piece.Row != expected.Row || piece.Col != expected.Col || piece.Piece != expected.Piece {
					t.Errorf("FindPiecesByColor() piece %d expected %+v, got %+v", i, expected, piece)
				}
			}
		})
	}
}

func TestGetPossibleMovesForBoard_StandardPosition_Detailed(t *testing.T) {
	// Standard checkers starting position
	positionStr := "Whites: men a3, c3, e3, g3, b2, d2, f2, h2, a1, c1, e1, g1; blacks: men b8, d8, f8, h8, a7, c7, e7, g7, b6, d6, f6, h6"

	board, err := ParseInitialPositionFromString(positionStr)
	if err != nil {
		t.Fatalf("Failed to parse position: %v", err)
	}

	// Get possible moves for white (first move)
	moves := GetPossibleMovesForBoard(board, []Move{})

	// In standard position, white should have exactly 4 starting positions with 7 total moves
	// Only the pieces in row 5 can move (the front row)
	expectedMoves := map[string]bool{
		"5,0": true, // a3 -> b4
		"5,2": true, // c3 -> b4 or d4
		"5,4": true, // e3 -> d4 or f4
		"5,6": true, // g3 -> f4 or h4
	}

	// Check that we have the expected number of starting positions
	if len(moves) != len(expectedMoves) {
		t.Errorf("Expected %d starting positions, got %d", len(expectedMoves), len(moves))
	}

	// Check each expected starting position
	for startPos := range expectedMoves {
		if _, exists := moves[startPos]; !exists {
			t.Errorf("Expected starting position %s not found", startPos)
		}
	}

	// Check for unexpected starting positions
	for startPos := range moves {
		if !expectedMoves[startPos] {
			t.Errorf("Unexpected starting position %s", startPos)
		}
	}

	// Verify that each move is a simple diagonal move (no captures)
	for startPos, moveList := range moves {
		for _, move := range moveList {
			if len(move.Positions) != 2 {
				t.Errorf("Move from %s should have exactly 2 positions (start and end)", startPos)
			}

			if len(move.Captures) != 0 {
				t.Errorf("Move from %s should have no captures in standard position", startPos)
			}

			start := move.Positions[0]
			end := move.Positions[1]

			// Verify it's a forward diagonal move of distance 1
			rowDiff := end.Row - start.Row
			colDiff := end.Col - start.Col

			if rowDiff != -1 {
				t.Errorf("Move from %s should move forward by 1 row, got %d", startPos, rowDiff)
			}

			if abs(colDiff) != 1 {
				t.Errorf("Move from %s should move diagonally by 1 column, got %d", startPos, colDiff)
			}
		}
	}
}

func TestGetPossibleMovesForBoard_AfterTwoMoves(t *testing.T) {
	// Standard checkers starting position
	positionStr := "Whites: men a3, c3, e3, g3, b2, d2, f2, h2, a1, c1, e1, g1; blacks: men b8, d8, f8, h8, a7, c7, e7, g7, b6, d6, f6, h6"

	board, err := ParseInitialPositionFromString(positionStr)
	if err != nil {
		t.Fatalf("Failed to parse position: %v", err)
	}

	// Apply first move: white c3 -> d4
	firstMove := Move{
		Positions: []PiecePosition{
			{Row: 5, Col: 2, Piece: "WM"}, // c3
			{Row: 4, Col: 3, Piece: "WM"}, // d4
		},
		Captures: []PiecePosition{},
	}

	boardAfterFirstMove := ApplyMove(board, firstMove)

	// Apply second move: black f6 -> e5
	secondMove := Move{
		Positions: []PiecePosition{
			{Row: 2, Col: 5, Piece: "BM"}, // f6
			{Row: 3, Col: 4, Piece: "BM"}, // e5
		},
		Captures: []PiecePosition{},
	}

	boardAfterSecondMove := ApplyMove(boardAfterFirstMove, secondMove)

	// Get possible moves for white (third move)
	moves := GetPossibleMovesForBoard(boardAfterSecondMove, []Move{firstMove, secondMove})

	// Verify that moves contains exactly one key
	if len(moves) != 1 {
		t.Errorf("Expected exactly 1 key in moves map, got %d", len(moves))
	}

	// Get the single key and its value
	var key string
	var moveList []Move
	for k, v := range moves {
		key = k
		moveList = v
		break
	}

	// Verify that the key is "4,3" (the white piece at d4)
	if key != "4,3" {
		t.Errorf("Expected key to be '4,3', got '%s'", key)
	}

	// Verify that the value is a list of exactly 1 item
	if len(moveList) != 1 {
		t.Errorf("Expected exactly 1 move in the list, got %d", len(moveList))
	}

	// Verify that this item is a capturing move
	move := moveList[0]
	if len(move.Captures) == 0 {
		t.Error("Expected the move to be a capturing move, but it has no captures")
	}

	// Verify it has exactly 1 capture
	if len(move.Captures) != 1 {
		t.Errorf("Expected exactly 1 capture, got %d", len(move.Captures))
	}

	// Verify the capture is of the black piece at e5 (3,4)
	capture := move.Captures[0]
	if capture.Row != 3 || capture.Col != 4 {
		t.Errorf("Expected capture at (3,4), got (%d,%d)", capture.Row, capture.Col)
	}

	// Verify the move goes from d4 (4,3) to f6 (2,5)
	if len(move.Positions) != 2 {
		t.Errorf("Expected exactly 2 positions, got %d", len(move.Positions))
	}

	start := move.Positions[0]
	end := move.Positions[1]

	if start.Row != 4 || start.Col != 3 {
		t.Errorf("Expected start position (4,3), got (%d,%d)", start.Row, start.Col)
	}

	if end.Row != 2 || end.Col != 5 {
		t.Errorf("Expected end position (2,5), got (%d,%d)", end.Row, end.Col)
	}
}

// Helper function for absolute value
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

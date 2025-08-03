package main

import (
	"testing"
)

// Tests for the Move type
func TestNewMove(t *testing.T) {
	positions := []PiecePosition{
		{Row: 5, Col: 2, Piece: "WM"}, // c3
		{Row: 3, Col: 4, Piece: "WM"}, // e5
	}

	captures := []PiecePosition{
		{Row: 4, Col: 3, Piece: "BM"}, // d4
		{Row: 2, Col: 5, Piece: "BK"}, // f6
	}

	move := NewMove(positions, captures)

	if len(move.Positions) != 2 {
		t.Errorf("NewMove() expected 2 positions, got %d", len(move.Positions))
	}

	if len(move.Captures) != 2 {
		t.Errorf("NewMove() expected 2 captures, got %d", len(move.Captures))
	}

	// Check first capture position
	if move.Captures[0].Row != 4 || move.Captures[0].Col != 3 {
		t.Errorf("NewMove() expected first capture at (4,3), got (%d,%d)", move.Captures[0].Row, move.Captures[0].Col)
	}

	// Check second capture position
	if move.Captures[1].Row != 2 || move.Captures[1].Col != 5 {
		t.Errorf("NewMove() expected second capture at (2,5), got (%d,%d)", move.Captures[1].Row, move.Captures[1].Col)
	}
}

func TestCombineMoves(t *testing.T) {
	// Create the first move: (4,5) -> (2,7) capturing (3,6)
	move1 := *NewMove(
		[]PiecePosition{
			{Row: 4, Col: 5, Piece: "WM"},
			{Row: 2, Col: 7, Piece: "WM"},
		},
		[]PiecePosition{
			{Row: 3, Col: 6, Piece: "BM"},
		},
	)

	// Create the second move: (2,7) -> (0,5) capturing (1,6)
	move2 := *NewMove(
		[]PiecePosition{
			{Row: 2, Col: 7, Piece: "WM"},
			{Row: 0, Col: 5, Piece: "WM"},
		},
		[]PiecePosition{
			{Row: 1, Col: 6, Piece: "BM"},
		},
	)

	// Combine the moves
	combined := CombineMoves(move1, move2)

	if combined == nil {
		t.Fatal("CombineMoves() returned nil, expected a valid move")
	}

	// Check positions: should be (4,5) -> (2,7) -> (0,5)
	if len(combined.Positions) != 3 {
		t.Errorf("CombineMoves() expected 3 positions, got %d", len(combined.Positions))
	}

	// Check first position
	if combined.Positions[0].Row != 4 || combined.Positions[0].Col != 5 {
		t.Errorf("CombineMoves() expected first position at (4,5), got (%d,%d)", combined.Positions[0].Row, combined.Positions[0].Col)
	}

	// Check middle position
	if combined.Positions[1].Row != 2 || combined.Positions[1].Col != 7 {
		t.Errorf("CombineMoves() expected middle position at (2,7), got (%d,%d)", combined.Positions[1].Row, combined.Positions[1].Col)
	}

	// Check last position
	if combined.Positions[2].Row != 0 || combined.Positions[2].Col != 5 {
		t.Errorf("CombineMoves() expected last position at (0,5), got (%d,%d)", combined.Positions[2].Row, combined.Positions[2].Col)
	}

	// Check captures: should be (3,6) and (1,6)
	if len(combined.Captures) != 2 {
		t.Errorf("CombineMoves() expected 2 captures, got %d", len(combined.Captures))
	}

	// Check first capture
	if combined.Captures[0].Row != 3 || combined.Captures[0].Col != 6 {
		t.Errorf("CombineMoves() expected first capture at (3,6), got (%d,%d)", combined.Captures[0].Row, combined.Captures[0].Col)
	}

	// Check second capture
	if combined.Captures[1].Row != 1 || combined.Captures[1].Col != 6 {
		t.Errorf("CombineMoves() expected second capture at (1,6), got (%d,%d)", combined.Captures[1].Row, combined.Captures[1].Col)
	}
}

// Test for GetNextMoveSide function
func TestGetNextMoveSide(t *testing.T) {
	app := &App{}

	tests := []struct {
		name     string
		moves    []Move
		expected string
	}{
		{
			name:     "no moves - white's turn",
			moves:    []Move{},
			expected: "W",
		},
		{
			name:     "1 move - black's turn",
			moves:    []Move{*NewMove([]PiecePosition{{Row: 5, Col: 2}, {Row: 3, Col: 4}}, []PiecePosition{})},
			expected: "B",
		},
		{
			name: "2 moves - white's turn",
			moves: []Move{
				*NewMove([]PiecePosition{{Row: 5, Col: 2}, {Row: 3, Col: 4}}, []PiecePosition{}),
				*NewMove([]PiecePosition{{Row: 2, Col: 5}, {Row: 4, Col: 3}}, []PiecePosition{}),
			},
			expected: "W",
		},
		{
			name: "3 moves - black's turn",
			moves: []Move{
				*NewMove([]PiecePosition{{Row: 5, Col: 2}, {Row: 3, Col: 4}}, []PiecePosition{}),
				*NewMove([]PiecePosition{{Row: 2, Col: 5}, {Row: 4, Col: 3}}, []PiecePosition{}),
				*NewMove([]PiecePosition{{Row: 6, Col: 1}, {Row: 4, Col: 3}}, []PiecePosition{{Row: 5, Col: 2}}),
			},
			expected: "B",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			problem := Problem{
				Boards: []Board{},
				Moves:  tt.moves,
			}

			result := app.GetNextMoveSide(problem)
			if result != tt.expected {
				t.Errorf("GetNextMoveSide() expected %s, got %s", tt.expected, result)
			}
		})
	}
}

// Test for ParseProblem function
func TestParseProblem(t *testing.T) {
	app := &App{}

	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "valid position",
			input:   "whites: kings c1, e1, men e3, e5, f4, g3; blacks: kings a5, men c7, e7, f8, g7",
			wantErr: false,
		},
		{
			name:    "empty input",
			input:   "",
			wantErr: true,
		},
		{
			name:    "whitespace only",
			input:   "   ",
			wantErr: true,
		},
		{
			name:    "invalid format",
			input:   "just random text",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := app.ParseProblem(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseProblem() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if len(result.Boards) == 0 {
					t.Errorf("ParseProblem() expected a board, got none")
				}
				// Check that the board has pieces
				hasPieces := false
				for _, row := range result.Boards[0] {
					for _, cell := range row {
						if cell != "" {
							hasPieces = true
							break
						}
					}
					if hasPieces {
						break
					}
				}
				if !hasPieces {
					t.Errorf("ParseProblem() expected pieces on board, got none")
				}
			}
		})
	}
}

func TestApplyMove(t *testing.T) {
	tests := []struct {
		name     string
		board    Board
		move     Move
		expected Board
	}{
		{
			name: "simple move",
			board: Board{
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "WM", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
			},
			move: Move{
				Positions: []PiecePosition{
					{Row: 2, Col: 1, Piece: "WM"},
					{Row: 1, Col: 0, Piece: "WM"},
				},
				Captures: []PiecePosition{},
			},
			expected: Board{
				{"", "", "", "", "", "", "", ""},
				{"WM", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
			},
		},
		{
			name: "capture move",
			board: Board{
				{"", "", "", "", "", "", "", ""},
				{"", "", "BM", "", "", "", "", ""},
				{"", "WM", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
			},
			move: Move{
				Positions: []PiecePosition{
					{Row: 2, Col: 1, Piece: "WM"},
					{Row: 0, Col: 3, Piece: "WK"},
				},
				Captures: []PiecePosition{
					{Row: 1, Col: 2, Piece: "BM"},
				},
			},
			expected: Board{
				{"", "", "", "WK", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
			},
		},
		{
			name: "multi-capture move",
			board: Board{
				{"", "", "", "BM", "", "", "", ""},
				{"", "", "BM", "", "", "", "", ""},
				{"", "WM", "", "", "", "BM", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
			},
			move: Move{
				Positions: []PiecePosition{
					{Row: 2, Col: 1, Piece: "WM"},
					{Row: 0, Col: 3, Piece: "WK"},
					{Row: 2, Col: 5, Piece: "WK"},
				},
				Captures: []PiecePosition{
					{Row: 1, Col: 2, Piece: "BM"},
					{Row: 0, Col: 3, Piece: "BM"},
				},
			},
			expected: Board{
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "WK", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", ""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ApplyMove(tt.board, tt.move)

			// Compare the result with expected
			for row := 0; row < 8; row++ {
				for col := 0; col < 8; col++ {
					if result[row][col] != tt.expected[row][col] {
						t.Errorf("At position (%d,%d): expected %s, got %s", row, col, tt.expected[row][col], result[row][col])
					}
				}
			}
		})
	}
}

func TestApplyMoveWithGeneratedMoves(t *testing.T) {
	// Create a simple board with a white man that can capture
	board := Board{
		{"", "", "", "", "", "", "", ""},
		{"", "", "BM", "", "", "", "", ""},
		{"", "WM", "", "", "", "", "", ""},
		{"", "WM", "", "", "", "", "", ""},
		{"", "", "", "", "", "", "", ""},
		{"", "", "", "", "", "", "", ""},
		{"", "", "", "", "", "", "", ""},
		{"", "", "", "", "", "", "", ""},
	}

	// Get possible moves for the white man
	piece := PiecePosition{Row: 2, Col: 1, Piece: "WM"}
	moves := getPossibleMovesForMan(board, piece, "W")

	// Should have at least one capture move
	if len(moves) == 0 {
		t.Fatal("Expected at least one move for the white man")
	}

	// Apply the first move
	move := moves[0]
	newBoard := ApplyMove(board, move)

	// Verify the move was applied correctly
	// Starting position should be empty
	if newBoard[2][1] != "" {
		t.Errorf("Expected starting position (2,1) to be empty, got %s", newBoard[2][1])
	}

	// Captured piece should be removed
	if newBoard[1][2] != "" {
		t.Errorf("Expected captured piece at (1,2) to be removed, got %s", newBoard[1][2])
	}

	// Final position should have the piece (possibly promoted to king)
	finalPos := move.Positions[len(move.Positions)-1]
	if newBoard[finalPos.Row][finalPos.Col] != finalPos.Piece {
		t.Errorf("Expected final position (%d,%d) to have piece %s, got %s",
			finalPos.Row, finalPos.Col, finalPos.Piece, newBoard[finalPos.Row][finalPos.Col])
	}

	// Verify that the piece was promoted to king (should land on row 0)
	if finalPos.Row == 0 && finalPos.Piece != "WK" {
		t.Errorf("Expected piece to be promoted to king on row 0, got %s", finalPos.Piece)
	}
}

func TestGetOppositeDirection(t *testing.T) {
	tests := []struct {
		name      string
		direction []int
		expected  []int
	}{
		{
			name:      "up-left to down-right",
			direction: UP_LEFT_DIR,
			expected:  DOWN_RIGHT_DIR,
		},
		{
			name:      "up-right to down-left",
			direction: UP_RIGHT_DIR,
			expected:  DOWN_LEFT_DIR,
		},
		{
			name:      "down-left to up-right",
			direction: DOWN_LEFT_DIR,
			expected:  UP_RIGHT_DIR,
		},
		{
			name:      "down-right to up-left",
			direction: DOWN_RIGHT_DIR,
			expected:  UP_LEFT_DIR,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getOppositeDirection(tt.direction)

			if len(result) != len(tt.expected) {
				t.Errorf("Expected result length %d, got %d", len(tt.expected), len(result))
				return
			}

			for i := 0; i < len(result); i++ {
				if result[i] != tt.expected[i] {
					t.Errorf("Expected result[%d] = %d, got %d", i, tt.expected[i], result[i])
				}
			}
		})
	}
}

func TestBoardToPositionString(t *testing.T) {
	app := NewApp()

	// Create a test board with some pieces
	board := Board{
		{"", "", "", "", "", "", "", ""},     // 0
		{"", "WM", "", "WK", "", "", "", ""}, // 1 (b7, d7)
		{"", "", "BM", "", "", "", "", ""},   // 2 (c6)
		{"", "", "", "", "", "", "", ""},     // 3
		{"", "", "", "", "", "", "", ""},     // 4
		{"", "", "", "", "", "", "", ""},     // 5
		{"", "", "", "", "", "", "", ""},     // 6
		{"", "", "", "", "", "", "", ""},     // 7
	}

	result := app.BoardToPositionString(board)
	expected := "Whites: kings d7; men b7; blacks: men c6"

	if result != expected {
		t.Errorf("BoardToPositionString() = %v, want %v", result, expected)
	}
}

func TestLoadProblemsWithSolutions(t *testing.T) {
	app := NewApp()
	problems, err := app.LoadProblemsWithSolutions()

	if err != nil {
		t.Errorf("LoadProblemsWithSolutions failed: %v", err)
		return
	}

	if len(problems) == 0 {
		t.Errorf("Expected problems to be loaded, but got 0")
		return
	}

	// Check that each problem has the expected structure
	for i, problem := range problems {
		if problem.Name == "" {
			t.Errorf("Problem %d has empty name", i)
		}
		if problem.Position == "" {
			t.Errorf("Problem %d has empty position", i)
		}
		// Solution can be empty for some problems
	}

	t.Logf("Successfully loaded %d problems with solutions", len(problems))
}

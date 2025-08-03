package main

import (
	"testing"
)

func TestRollbackLastMove(t *testing.T) {
	tests := []struct {
		name        string
		problem     Problem
		expectedLen int
		expectError bool
	}{
		{
			name:        "Rollback with one move",
			problem:     createTestProblemWithMoves(1),
			expectedLen: 0,
			expectError: false,
		},
		{
			name:        "Rollback with multiple moves",
			problem:     createTestProblemWithMoves(3),
			expectedLen: 2,
			expectError: false,
		},
		{
			name:        "Rollback with no moves",
			problem:     createTestProblemWithMoves(0),
			expectedLen: 0,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := RollbackLastMove(tt.problem)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if len(result.Moves) != tt.expectedLen {
				t.Errorf("Expected %d moves, got %d", tt.expectedLen, len(result.Moves))
			}

			if len(result.Boards) != tt.expectedLen+1 {
				t.Errorf("Expected %d boards, got %d", tt.expectedLen+1, len(result.Boards))
			}

			// Verify that the last board matches the last move's end state
			if len(result.Moves) > 0 {
				lastMove := result.Moves[len(result.Moves)-1]
				lastBoard := result.Boards[len(result.Boards)-1]
				if len(lastMove.Positions) > 0 {
					endPos := lastMove.Positions[len(lastMove.Positions)-1]
					if lastBoard[endPos.Row][endPos.Col] == "" {
						t.Errorf("Expected piece at end position %d,%d but found none", endPos.Row, endPos.Col)
					}
				}
			}
		})
	}
}

func TestRestartProblem(t *testing.T) {
	tests := []struct {
		name        string
		problem     Problem
		expectError bool
	}{
		{
			name:        "Restart with moves",
			problem:     createTestProblemWithMoves(3),
			expectError: false,
		},
		{
			name:        "Restart with no moves",
			problem:     createTestProblemWithMoves(0),
			expectError: false,
		},
		{
			name:        "Restart with no boards",
			problem:     Problem{Boards: []Board{}, Moves: []Move{}},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := RestartProblem(tt.problem)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			// Should have exactly one board (the initial board)
			if len(result.Boards) != 1 {
				t.Errorf("Expected 1 board, got %d", len(result.Boards))
			}

			// Should have no moves
			if len(result.Moves) != 0 {
				t.Errorf("Expected 0 moves, got %d", len(result.Moves))
			}

			// The board should be the same as the original first board
			if len(tt.problem.Boards) > 0 {
				if !boardsEqual(result.Boards[0], tt.problem.Boards[0]) {
					t.Errorf("Restarted board does not match original initial board")
				}
			}
		})
	}
}

func TestApplyMoveToProblem(t *testing.T) {
	tests := []struct {
		name        string
		problem     Problem
		move        Move
		expectError bool
	}{
		{
			name:        "Apply move to problem with boards",
			problem:     createTestProblemWithMoves(1),
			move:        createTestMove(),
			expectError: false,
		},
		{
			name:        "Apply move to problem with no boards",
			problem:     Problem{Boards: []Board{}, Moves: []Move{}},
			move:        createTestMove(),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ApplyMoveToProblem(tt.problem, tt.move)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			// Should have one more board than the original
			if len(result.Boards) != len(tt.problem.Boards)+1 {
				t.Errorf("Expected %d boards, got %d", len(tt.problem.Boards)+1, len(result.Boards))
			}

			// Should have one more move than the original
			if len(result.Moves) != len(tt.problem.Moves)+1 {
				t.Errorf("Expected %d moves, got %d", len(tt.problem.Moves)+1, len(result.Moves))
			}

			// The last move should be the applied move
			lastMove := result.Moves[len(result.Moves)-1]
			if !movesEqual(lastMove, tt.move) {
				t.Errorf("Last move does not match the applied move")
			}

			// Verify that the move was actually applied by checking the board state
			lastBoard := result.Boards[len(result.Boards)-1]

			// Check that the piece moved from start to end position
			startPos := tt.move.Positions[0]
			endPos := tt.move.Positions[len(tt.move.Positions)-1]

			// The start position should be empty in the new board
			if lastBoard[startPos.Row][startPos.Col] != "" {
				t.Errorf("Start position should be empty after move, but found: %s", lastBoard[startPos.Row][startPos.Col])
			}

			// The end position should have the piece
			if lastBoard[endPos.Row][endPos.Col] != endPos.Piece {
				t.Errorf("End position should have piece %s, but found: %s", endPos.Piece, lastBoard[endPos.Row][endPos.Col])
			}
		})
	}
}

func TestFormatMove(t *testing.T) {
	tests := []struct {
		name     string
		move     Move
		expected string
	}{
		{
			name: "Simple move",
			move: Move{
				Positions: []PiecePosition{
					{Row: 5, Col: 0, Piece: "WM"}, // a3
					{Row: 4, Col: 1, Piece: "WM"}, // b4
				},
				Captures: []PiecePosition{},
			},
			expected: "a3-b4",
		},
		{
			name: "Capture move",
			move: Move{
				Positions: []PiecePosition{
					{Row: 5, Col: 0, Piece: "WM"}, // a3
					{Row: 3, Col: 2, Piece: "WM"}, // c5
				},
				Captures: []PiecePosition{
					{Row: 4, Col: 1, Piece: "BM"}, // b4 (captured)
				},
			},
			expected: "a3:c5",
		},
		{
			name: "Multiple captures",
			move: Move{
				Positions: []PiecePosition{
					{Row: 5, Col: 0, Piece: "WM"}, // a3
					{Row: 3, Col: 2, Piece: "WM"}, // c5
					{Row: 1, Col: 4, Piece: "WM"}, // e7
				},
				Captures: []PiecePosition{
					{Row: 4, Col: 1, Piece: "BM"}, // b4 (captured)
					{Row: 2, Col: 3, Piece: "BM"}, // d6 (captured)
				},
			},
			expected: "a3:e7",
		},
		{
			name: "Empty move",
			move: Move{
				Positions: []PiecePosition{},
				Captures:  []PiecePosition{},
			},
			expected: "",
		},
		{
			name: "Single position move",
			move: Move{
				Positions: []PiecePosition{
					{Row: 5, Col: 0, Piece: "WM"}, // a3
				},
				Captures: []PiecePosition{},
			},
			expected: "a3-a3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatMove(tt.move)
			if result != tt.expected {
				t.Errorf("FormatMove() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestCheckSolution(t *testing.T) {
	tests := []struct {
		name                string
		problemWithSolution ProblemWithSolution
		moves               []Move
		expectedResult      bool
	}{
		{
			name: "Correct solution - single variant",
			problemWithSolution: ProblemWithSolution{
				Name:     "Test Problem",
				Position: "Whites: men a1, a3; blacks: men b8, d2",
				Solution: "1. a1-b2 b8:d6 2. a3:g1",
			},
			moves: []Move{
				{
					Positions: []PiecePosition{
						{Row: 7, Col: 0, Piece: "WM"}, // a1
						{Row: 6, Col: 1, Piece: "WM"}, // b2
					},
					Captures: []PiecePosition{},
				},
				{
					Positions: []PiecePosition{
						{Row: 0, Col: 1, Piece: "BM"}, // b8
						{Row: 2, Col: 3, Piece: "BM"}, // d6
					},
					Captures: []PiecePosition{
						{Row: 1, Col: 2, Piece: "WM"}, // c7 (captured)
					},
				},
				{
					Positions: []PiecePosition{
						{Row: 5, Col: 0, Piece: "WM"}, // a3
						{Row: 7, Col: 6, Piece: "WM"}, // g1
					},
					Captures: []PiecePosition{
						{Row: 3, Col: 1, Piece: "BM"}, // b4 (captured)
					},
				},
			},
			expectedResult: true,
		},
		{
			name: "Correct solution - multiple variants",
			problemWithSolution: ProblemWithSolution{
				Name:     "Test Problem",
				Position: "Whites: men a1, a3; blacks: men b8, d2",
				Solution: "1. a1-b2 b8:d6 2. a3:g1 | 1. a3:g1 b8:d6 2. a1-b2",
			},
			moves: []Move{
				{
					Positions: []PiecePosition{
						{Row: 5, Col: 0, Piece: "WM"}, // a3
						{Row: 7, Col: 6, Piece: "WM"}, // g1
					},
					Captures: []PiecePosition{
						{Row: 3, Col: 1, Piece: "BM"}, // b4 (captured)
					},
				},
				{
					Positions: []PiecePosition{
						{Row: 0, Col: 1, Piece: "BM"}, // b8
						{Row: 2, Col: 3, Piece: "BM"}, // d6
					},
					Captures: []PiecePosition{
						{Row: 1, Col: 2, Piece: "WM"}, // c7 (captured)
					},
				},
				{
					Positions: []PiecePosition{
						{Row: 7, Col: 0, Piece: "WM"}, // a1
						{Row: 6, Col: 1, Piece: "WM"}, // b2
					},
					Captures: []PiecePosition{},
				},
			},
			expectedResult: true,
		},
		{
			name: "Correct solution - unordered moves",
			problemWithSolution: ProblemWithSolution{
				Name:     "Test Problem",
				Position: "Whites: men a1, a3; blacks: men b8, d2",
				Solution: "1. a1-b2 b8:d6 2. a3:g1",
			},
			moves: []Move{
				{
					Positions: []PiecePosition{
						{Row: 7, Col: 0, Piece: "WM"}, // a1
						{Row: 6, Col: 1, Piece: "WM"}, // b2
					},
					Captures: []PiecePosition{},
				},
				{
					Positions: []PiecePosition{
						{Row: 0, Col: 1, Piece: "BM"}, // b8
						{Row: 2, Col: 3, Piece: "BM"}, // d6
					},
					Captures: []PiecePosition{
						{Row: 1, Col: 2, Piece: "WM"}, // c7 (captured)
					},
				},
				{
					Positions: []PiecePosition{
						{Row: 5, Col: 0, Piece: "WM"}, // a3
						{Row: 7, Col: 6, Piece: "WM"}, // g1
					},
					Captures: []PiecePosition{
						{Row: 3, Col: 1, Piece: "BM"}, // b4 (captured)
					},
				},
			},
			expectedResult: true,
		},
		{
			name: "Incorrect solution - wrong moves",
			problemWithSolution: ProblemWithSolution{
				Name:     "Test Problem",
				Position: "Whites: men a1, a3; blacks: men b8, d2",
				Solution: "1. a1-b2 b8:d6 2. a3:g1",
			},
			moves: []Move{
				{
					Positions: []PiecePosition{
						{Row: 7, Col: 0, Piece: "WM"}, // a1
						{Row: 6, Col: 1, Piece: "WM"}, // b2
					},
					Captures: []PiecePosition{},
				},
				{
					Positions: []PiecePosition{
						{Row: 5, Col: 0, Piece: "WM"}, // a3 (wrong move)
						{Row: 4, Col: 1, Piece: "WM"}, // b4
					},
					Captures: []PiecePosition{},
				},
			},
			expectedResult: false,
		},
		{
			name: "Incorrect solution - wrong number of moves",
			problemWithSolution: ProblemWithSolution{
				Name:     "Test Problem",
				Position: "Whites: men a1, a3; blacks: men b8, d2",
				Solution: "1. a1-b2 b8:d6 2. a3:g1",
			},
			moves: []Move{
				{
					Positions: []PiecePosition{
						{Row: 7, Col: 0, Piece: "WM"}, // a1
						{Row: 6, Col: 1, Piece: "WM"}, // b2
					},
					Captures: []PiecePosition{},
				},
			},
			expectedResult: false,
		},
		{
			name: "Empty solution",
			problemWithSolution: ProblemWithSolution{
				Name:     "Test Problem",
				Position: "Whites: men a1; blacks: men b8",
				Solution: "",
			},
			moves:          []Move{},
			expectedResult: true,
		},
		{
			name: "Empty moves with non-empty solution",
			problemWithSolution: ProblemWithSolution{
				Name:     "Test Problem",
				Position: "Whites: men a1; blacks: men b8",
				Solution: "1. a1-b2",
			},
			moves:          []Move{},
			expectedResult: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckSolution(tt.problemWithSolution, tt.moves)
			if result != tt.expectedResult {
				t.Errorf("CheckSolution() = %v, want %v", result, tt.expectedResult)
			}
		})
	}
}

func TestParseSolutionString(t *testing.T) {
	tests := []struct {
		name     string
		solution string
		expected []string
	}{
		{
			name:     "Simple solution",
			solution: "1. a1-b2 b8:d6 2. a3:g1",
			expected: []string{"a1-b2", "b8:d6", "a3:g1"},
		},
		{
			name:     "Solution with extra spaces",
			solution: "1.  a1-b2   b8:d6  2.  a3:g1  ",
			expected: []string{"a1-b2", "b8:d6", "a3:g1"},
		},
		{
			name:     "Empty solution",
			solution: "",
			expected: []string{},
		},
		{
			name:     "Solution with only move numbers",
			solution: "1. 2. 3.",
			expected: []string{},
		},
		{
			name:     "Complex solution",
			solution: "1. d6-e7 f8:f4 2. a1-b2 b8:d6 3. h6-g7 h8:f6",
			expected: []string{"d6-e7", "f8:f4", "a1-b2", "b8:d6", "h6-g7", "h8:f6"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseSolutionString(tt.solution)
			if len(result) != len(tt.expected) {
				t.Errorf("parseSolutionString() length = %d, want %d", len(result), len(tt.expected))
				return
			}
			for i, move := range result {
				if move != tt.expected[i] {
					t.Errorf("parseSolutionString()[%d] = %s, want %s", i, move, tt.expected[i])
				}
			}
		})
	}
}

func TestParseSolutionVariants(t *testing.T) {
	tests := []struct {
		name     string
		solution string
		expected [][]string
	}{
		{
			name:     "Single variant",
			solution: "1. a1-b2 b8:d6 2. a3:g1",
			expected: [][]string{
				{"a1-b2", "b8:d6", "a3:g1"},
			},
		},
		{
			name:     "Multiple variants",
			solution: "1. a1-b2 b8:d6 2. a3:g1 | 1. a3:g1 b8:d6 2. a1-b2",
			expected: [][]string{
				{"a1-b2", "b8:d6", "a3:g1"},
				{"a3:g1", "b8:d6", "a1-b2"},
			},
		},
		{
			name:     "Empty solution",
			solution: "",
			expected: [][]string{},
		},
		{
			name:     "Solution with extra spaces around pipe",
			solution: "1. a1-b2 | 1. a3:g1",
			expected: [][]string{
				{"a1-b2"},
				{"a3:g1"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseSolutionVariants(tt.solution)
			if len(result) != len(tt.expected) {
				t.Errorf("parseSolutionVariants() length = %d, want %d", len(result), len(tt.expected))
				return
			}
			for i, variant := range result {
				if len(variant) != len(tt.expected[i]) {
					t.Errorf("parseSolutionVariants()[%d] length = %d, want %d", i, len(variant), len(tt.expected[i]))
					continue
				}
				for j, move := range variant {
					if move != tt.expected[i][j] {
						t.Errorf("parseSolutionVariants()[%d][%d] = %s, want %s", i, j, move, tt.expected[i][j])
					}
				}
			}
		})
	}
}

func TestSeparateYourAndOpponentMoves(t *testing.T) {
	tests := []struct {
		name          string
		moves         []string
		expectedYours []string
		expectedOpp   []string
	}{
		{
			name:          "Even number of moves",
			moves:         []string{"a1-b2", "b8:d6", "a3:g1"},
			expectedYours: []string{"a1-b2", "a3:g1"},
			expectedOpp:   []string{"b8:d6"},
		},
		{
			name:          "Odd number of moves",
			moves:         []string{"a1-b2", "b8:d6", "a3:g1", "d2:e3"},
			expectedYours: []string{"a1-b2", "a3:g1"},
			expectedOpp:   []string{"b8:d6", "d2:e3"},
		},
		{
			name:          "Empty moves",
			moves:         []string{},
			expectedYours: []string{},
			expectedOpp:   []string{},
		},
		{
			name:          "Single move",
			moves:         []string{"a1-b2"},
			expectedYours: []string{"a1-b2"},
			expectedOpp:   []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			yours, opp := separateYourAndOpponentMoves(tt.moves)

			if len(yours) != len(tt.expectedYours) {
				t.Errorf("separateYourAndOpponentMoves() yours length = %d, want %d", len(yours), len(tt.expectedYours))
				return
			}
			if len(opp) != len(tt.expectedOpp) {
				t.Errorf("separateYourAndOpponentMoves() opp length = %d, want %d", len(opp), len(tt.expectedOpp))
				return
			}

			for i, move := range yours {
				if move != tt.expectedYours[i] {
					t.Errorf("separateYourAndOpponentMoves() yours[%d] = %s, want %s", i, move, tt.expectedYours[i])
				}
			}

			for i, move := range opp {
				if move != tt.expectedOpp[i] {
					t.Errorf("separateYourAndOpponentMoves() opp[%d] = %s, want %s", i, move, tt.expectedOpp[i])
				}
			}
		})
	}
}

func TestSetsEqual(t *testing.T) {
	tests := []struct {
		name     string
		set1     []string
		set2     []string
		expected bool
	}{
		{
			name:     "Equal sets - same order",
			set1:     []string{"a1-b2", "a3:g1"},
			set2:     []string{"a1-b2", "a3:g1"},
			expected: true,
		},
		{
			name:     "Equal sets - different order",
			set1:     []string{"a1-b2", "a3:g1"},
			set2:     []string{"a3:g1", "a1-b2"},
			expected: true,
		},
		{
			name:     "Equal sets - with duplicates",
			set1:     []string{"a1-b2", "a3:g1", "a1-b2"},
			set2:     []string{"a1-b2", "a1-b2", "a3:g1"},
			expected: true,
		},
		{
			name:     "Different sets - different moves",
			set1:     []string{"a1-b2", "a3:g1"},
			set2:     []string{"a1-b2", "b8:d6"},
			expected: false,
		},
		{
			name:     "Different sets - different lengths",
			set1:     []string{"a1-b2", "a3:g1"},
			set2:     []string{"a1-b2"},
			expected: false,
		},
		{
			name:     "Empty sets",
			set1:     []string{},
			set2:     []string{},
			expected: true,
		},
		{
			name:     "One empty set",
			set1:     []string{"a1-b2"},
			set2:     []string{},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := setsEqual(tt.set1, tt.set2)
			if result != tt.expected {
				t.Errorf("setsEqual() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// Helper function to create a test problem with a specified number of moves
func createTestProblemWithMoves(moveCount int) Problem {
	// Create a simple initial board
	initialBoard := createEmptyBoard()
	initialBoard[1][1] = "WM" // White man at position 1,1
	initialBoard[6][6] = "BM" // Black man at position 6,6

	problem := Problem{
		Boards: []Board{initialBoard},
		Moves:  []Move{},
	}

	// Add moves
	for i := 0; i < moveCount; i++ {
		// Create a simple move
		move := Move{
			Positions: []PiecePosition{
				{Row: 1, Col: 1, Piece: "WM"},
				{Row: 2, Col: 2, Piece: "WM"},
			},
			Captures: []PiecePosition{},
		}

		// Apply the move to create a new board
		newBoard := createEmptyBoard()
		newBoard[2][2] = "WM" // Move the piece
		newBoard[6][6] = "BM" // Keep the black piece

		problem.Moves = append(problem.Moves, move)
		problem.Boards = append(problem.Boards, newBoard)
	}

	return problem
}

// Helper function to create a test move
func createTestMove() Move {
	return Move{
		Positions: []PiecePosition{
			{Row: 1, Col: 1, Piece: "WM"},
			{Row: 2, Col: 2, Piece: "WM"},
		},
		Captures: []PiecePosition{},
	}
}

// Helper function to compare two moves
func movesEqual(move1, move2 Move) bool {
	if len(move1.Positions) != len(move2.Positions) {
		return false
	}
	if len(move1.Captures) != len(move2.Captures) {
		return false
	}

	// Compare positions
	for i, pos1 := range move1.Positions {
		pos2 := move2.Positions[i]
		if pos1.Row != pos2.Row || pos1.Col != pos2.Col || pos1.Piece != pos2.Piece {
			return false
		}
	}

	// Compare captures
	for i, cap1 := range move1.Captures {
		cap2 := move2.Captures[i]
		if cap1.Row != cap2.Row || cap1.Col != cap2.Col || cap1.Piece != cap2.Piece {
			return false
		}
	}

	return true
}

// Helper function to compare two boards
func boardsEqual(board1, board2 Board) bool {
	if len(board1) != len(board2) {
		return false
	}
	for i := range board1 {
		if len(board1[i]) != len(board2[i]) {
			return false
		}
		for j := range board1[i] {
			if board1[i][j] != board2[i][j] {
				return false
			}
		}
	}
	return true
}

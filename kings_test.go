package main

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

// Helper function to create a board with pieces
func createBoardWithPieces(pieces map[string]string) Board {
	board := createEmptyBoard()
	for pos, piece := range pieces {
		row := int(pos[0] - '0')
		col := int(pos[1] - '0')
		board[row][col] = piece
	}
	return board
}

func TestGetSimpleMovesForKing(t *testing.T) {
	tests := []struct {
		name     string
		pieces   map[string]string // position -> piece (e.g., "32" -> "WK")
		kingPos  [2]int            // [row, col] of king
		expected map[[2]int]bool   // expected destinations
	}{
		{
			name: "empty board",
			pieces: map[string]string{
				"32": "WK", // king at (3,2)
			},
			kingPos: [2]int{3, 2},
			expected: map[[2]int]bool{
				{1, 0}: true, {2, 1}: true, // up-left
				{4, 1}: true, {5, 0}: true, // down-left
				{4, 3}: true, {5, 4}: true, {6, 5}: true, {7, 6}: true, // down-right
				{2, 3}: true, {1, 4}: true, {0, 5}: true, // up-right
			},
		},
		{
			name: "king blocked by opponent in some directions",
			pieces: map[string]string{
				"32": "WK", // king
				"41": "BM", // blocks down-left
				"54": "BM", // blocks down-right
			},
			kingPos: [2]int{3, 2},
			expected: map[[2]int]bool{
				{1, 0}: true, {2, 1}: true, // up-left (unblocked)
				{2, 3}: true, {1, 4}: true, {0, 5}: true, // up-right (unblocked)
				{4, 3}: true, // down-right (one square before being blocked)
				// down-left is blocked by black piece at (4,1)
			},
		},
		{
			name: "king blocked by pieces of same color in some directions",
			pieces: map[string]string{
				"32": "WK", // king
				"41": "WM", // blocks down-left
				"54": "WM", // blocks down-right
			},
			kingPos: [2]int{3, 2},
			expected: map[[2]int]bool{
				{1, 0}: true, {2, 1}: true, // up-left (unblocked)
				{2, 3}: true, {1, 4}: true, {0, 5}: true, // up-right (unblocked)
				{4, 3}: true, // down-right (one square before being blocked)
				// down-left is blocked by white piece at (4,1)
			},
		},
		{
			name: "king blocked in all directions",
			pieces: map[string]string{
				"32": "WK", // king
				"21": "BM", // blocks up-left
				"23": "BM", // blocks up-right
				"41": "BM", // blocks down-left
				"43": "BM", // blocks down-right
			},
			kingPos:  [2]int{3, 2},
			expected: map[[2]int]bool{
				// All directions blocked, no moves expected
			},
		},
		{
			name: "king partially blocked with multiple pieces",
			pieces: map[string]string{
				"32": "WK", // king
				"21": "BM", // blocks up-left path
				"43": "WM", // blocks down-right path
				"14": "BM", // blocks up-right path further
			},
			kingPos: [2]int{3, 2},
			expected: map[[2]int]bool{
				{2, 3}: true, {4, 1}: true, {5, 0}: true, // down-left (fully unblocked) + one square up-right before being blocked by black piece at (1,4)
			},
		},
		{
			name: "king on long diagonal",
			pieces: map[string]string{
				"07": "WK", // king at corner
			},
			kingPos: [2]int{0, 7},
			expected: map[[2]int]bool{
				{1, 6}: true, {2, 5}: true, {3, 4}: true, {4, 3}: true, {5, 2}: true, {6, 1}: true, {7, 0}: true, // long diagonal
			},
		},
		{
			name: "king on long diagonal with blocking pieces",
			pieces: map[string]string{
				"07": "WK", // king at corner
				"34": "BM", // blocks middle of diagonal
				"61": "WM", // blocks further down diagonal
			},
			kingPos: [2]int{0, 7},
			expected: map[[2]int]bool{
				{1, 6}: true, {2, 5}: true, // up to the blocking piece
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			board := createBoardWithPieces(tt.pieces)
			piece := PiecePosition{Row: tt.kingPos[0], Col: tt.kingPos[1], Piece: "W" + "K"}
			moves := getSimpleMovesForKing(board, piece)
			validateMoves(t, moves, tt.expected, tt.name)
		})
	}
}

func TestGetMaxEmptySquaresInDirection(t *testing.T) {
	tests := []struct {
		name      string
		pieces    map[string]string // position -> piece (e.g., "32" -> "WK")
		startRow  int
		startCol  int
		direction []int
		expected  int
	}{
		{
			name: "0 squares - king blocked",
			pieces: map[string]string{
				"32": "WK", // king at (3,2)
				"41": "BM", // blocks down-left direction immediately
			},
			startRow:  3,
			startCol:  2,
			direction: DOWN_LEFT_DIR,
			expected:  0,
		},
		{
			name: "0 squares - king blocked",
			pieces: map[string]string{
				"32": "WK", // king at (3,2)
				"43": "BM", // blocks down-right direction immediately
			},
			startRow:  3,
			startCol:  2,
			direction: DOWN_RIGHT_DIR,
			expected:  0,
		},
		{
			name: "0 squares - king blocked",
			pieces: map[string]string{
				"43": "WK", // king at (4,3)
				"32": "BM", // blocks up-left direction immediately
			},
			startRow:  4,
			startCol:  3,
			direction: UP_LEFT_DIR,
			expected:  0, // (4,3) -> immediately blocked at (3,2)
		},
		{
			name: "0 squares - king on long diagonal",
			pieces: map[string]string{
				"07": "WK", // king at top-right corner (0,7)
			},
			startRow:  0,
			startCol:  7,
			direction: UP_RIGHT_DIR,
			expected:  0, // hits board edge immediately
		},
		{
			name: "7 squares - king on long diagonal",
			pieces: map[string]string{
				"70": "WK", // king at bottom-left corner (7,0)
			},
			startRow:  7,
			startCol:  0,
			direction: UP_RIGHT_DIR, // up-right (long diagonal)
			expected:  7,
		},
		{
			name: "1 square - king near edge",
			pieces: map[string]string{
				"16": "WK", // king near right edge
			},
			startRow:  1,
			startCol:  6,
			direction: DOWN_RIGHT_DIR,
			expected:  1, // hits board edge after 1 square: (1,6) -> (2,7) -> edge
		},
		{
			name: "3 squares - king in middle",
			pieces: map[string]string{
				"43": "WK", // king at (4,3)
				"34": "BM", // not blocking
			},
			startRow:  4,
			startCol:  3,
			direction: DOWN_RIGHT_DIR,
			expected:  3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			board := createBoardWithPieces(tt.pieces)
			result := getMaxEmptySquaresInDirection(board, tt.startRow, tt.startCol, tt.direction)

			if result != tt.expected {
				t.Errorf("Expected %d empty squares, got %d", tt.expected, result)
			}
		})
	}
}

// Helper function to validate moves
func validateMoves(t *testing.T, moves []Move, expectedDestinations map[[2]int]bool, testName string) {
	// Check that all returned moves are expected
	for _, move := range moves {
		end := move.Positions[len(move.Positions)-1]
		if !expectedDestinations[[2]int{end.Row, end.Col}] {
			t.Errorf("%s: Unexpected destination for king: (%d,%d)", testName, end.Row, end.Col)
		}
	}

	// Check that all expected destinations are returned
	actualDestinations := make(map[[2]int]bool)
	for _, move := range moves {
		end := move.Positions[len(move.Positions)-1]
		actualDestinations[[2]int{end.Row, end.Col}] = true
	}

	for expectedDest := range expectedDestinations {
		if !actualDestinations[expectedDest] {
			t.Errorf("%s: Missing expected destination for king: (%d,%d)", testName, expectedDest[0], expectedDest[1])
		}
	}

	// Check move count
	expectedCount := len(expectedDestinations)
	actualCount := len(moves)
	if actualCount != expectedCount {
		t.Errorf("%s: Expected %d moves, got %d", testName, expectedCount, actualCount)
	}
}

// Helper function to create a move key for comparison
func createMoveKey(move Move) string {
	if len(move.Positions) < 2 {
		return ""
	}

	start := move.Positions[0]
	end := move.Positions[len(move.Positions)-1]

	// Create captures string
	captures := make([]string, len(move.Captures))
	for i, capture := range move.Captures {
		captures[i] = fmt.Sprintf("%d%d", capture.Row, capture.Col)
	}
	// Sort captures for consistent comparison
	sort.Strings(captures)

	return fmt.Sprintf("%d%d->%d%d:[%s]", start.Row, start.Col, end.Row, end.Col, strings.Join(captures, ","))
}

func TestBuildAllCapturingMovesForKing(t *testing.T) {
	tests := []struct {
		name          string
		pieces        map[string]string // position -> piece (e.g., "32" -> "WK")
		kingPos       [2]int            // [row, col] of king
		expectedMoves []string          // expected moves as "start->end:[captures]" strings
	}{
		{
			name: "single capture opportunity",
			pieces: map[string]string{
				"52": "WK", // king at center
				"61": "BM", // black man to capture
			},
			kingPos:       [2]int{5, 2},
			expectedMoves: []string{"52->70:[61]"},
		},
		{
			name: "multiple landing options after capture",
			pieces: map[string]string{
				"43": "WK", // king at center
				"52": "BM", // black man to capture
			},
			kingPos:       [2]int{4, 3},
			expectedMoves: []string{"43->61:[52]", "43->70:[52]"},
		},
		{
			name: "no capture opportunities",
			pieces: map[string]string{
				"43": "WK", // king at center, no opponent pieces nearby
			},
			kingPos:       [2]int{4, 3},
			expectedMoves: []string{},
		},
		{
			name: "multiple capture opportunity",
			pieces: map[string]string{
				"25": "WK", // white king
				"43": "BM", // first black man to capture
				"61": "BM", // second black man to capture
			},
			kingPos:       [2]int{2, 5},
			expectedMoves: []string{"25->70:[43,61]"},
		},
		{
			name: "two captures in different directions",
			pieces: map[string]string{
				"32": "WK", // white king at center
				"41": "BM", // black man to capture (down-left direction)
				"43": "BM", // black man to capture (down-right direction)
				"65": "BM", // second black man in down-right direction
			},
			kingPos: [2]int{3, 2},
			expectedMoves: []string{
				"32->50:[41]",    // down-left capture
				"32->76:[43,65]", // down-right multiple capture
			},
		},
		{
			name: "white king with multiple black men",
			pieces: map[string]string{
				"03": "WK", // white king
				"25": "BM", // black man
				"45": "BM", // black man
				"43": "BM", // black man
			},
			kingPos: [2]int{0, 3},
			expectedMoves: []string{
				"03->10:[25,43,45]",
				"03->21:[25,43,45]",
				"03->32:[25,43,45]",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			board := createBoardWithPieces(tt.pieces)
			piece := PiecePosition{Row: tt.kingPos[0], Col: tt.kingPos[1], Piece: "WK"}
			actualMoves := buildAllCapturingMovesForKing(board, piece, "W", []PiecePosition{}, [][]int{})

			// Check number of moves
			if len(actualMoves) != len(tt.expectedMoves) {
				t.Errorf("Expected %d capture moves, got %d", len(tt.expectedMoves), len(actualMoves))
			}

			if len(actualMoves) == 0 {
				return // No moves to validate
			}

			// Create sets of move keys for comparison
			expectedKeys := make(map[string]bool)
			for _, moveStr := range tt.expectedMoves {
				expectedKeys[moveStr] = true
			}

			actualKeys := make(map[string]bool)
			for _, move := range actualMoves {
				key := createMoveKey(move)
				actualKeys[key] = true
			}

			// Check that all expected moves are found
			for expectedKey := range expectedKeys {
				if !actualKeys[expectedKey] {
					t.Errorf("Missing expected move: %s", expectedKey)
				}
			}

			// Check that all actual moves are expected
			for actualKey := range actualKeys {
				if !expectedKeys[actualKey] {
					t.Errorf("Unexpected move: %s", actualKey)
				}
			}
		})
	}
}

func TestCalculateCaptureAndLandingsForKing(t *testing.T) {
	tests := []struct {
		name               string
		pieces             map[string]string
		startRow, startCol int
		direction          []int
		expectedCapture    [2]int
		expectedLandings   [][2]int
	}{
		{
			name: "original case - empty spaces before and after capture",
			pieces: map[string]string{
				"61": "WK", // white king
				"43": "BM", // black man to capture
				"16": "WM", // white man blocks up-right direction
			},
			startRow: 6, startCol: 1,
			direction:        UP_RIGHT_DIR,
			expectedCapture:  [2]int{4, 3},
			expectedLandings: [][2]int{{3, 4}, {2, 5}},
		},
		{
			name: "no empty spaces between king and capture",
			pieces: map[string]string{
				"61": "WK", // white king
				"52": "BM", // black man to capture (adjacent to king)
				"16": "WM", // white man blocks up-right direction
			},
			startRow: 6, startCol: 1,
			direction:        UP_RIGHT_DIR,
			expectedCapture:  [2]int{5, 2},
			expectedLandings: [][2]int{{4, 3}, {3, 4}, {2, 5}},
		},
		{
			name: "no empty spaces between capture and blocking piece",
			pieces: map[string]string{
				"61": "WK", // white king
				"43": "BM", // black man to capture
				"34": "WM", // white man blocks immediately after capture
			},
			startRow: 6, startCol: 1,
			direction:        UP_RIGHT_DIR,
			expectedCapture:  [2]int{4, 3},
			expectedLandings: [][2]int{}, // no landing positions available
		},
		{
			name: "king in upper right corner",
			pieces: map[string]string{
				"07": "WK", // white king in upper right corner
				"25": "BM",
				"43": "WM",
			},
			startRow: 0, startCol: 7,
			direction:        UP_RIGHT_DIR,
			expectedCapture:  [2]int{-1, 8}, // capture is off the board
			expectedLandings: [][2]int{},    // no landing positions available
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			board := createBoardWithPieces(tt.pieces)
			captureRow, captureCol, landingCoords := calculateCaptureAndLandingsForKing(board, tt.startRow, tt.startCol, tt.direction)

			// Verify capture position
			if captureRow != tt.expectedCapture[0] || captureCol != tt.expectedCapture[1] {
				t.Errorf("Expected capture at (%d,%d), got (%d,%d)",
					tt.expectedCapture[0], tt.expectedCapture[1], captureRow, captureCol)
			}

			// Verify landing positions
			if len(landingCoords) != len(tt.expectedLandings) {
				t.Errorf("Expected %d landing positions, got %d",
					len(tt.expectedLandings), len(landingCoords))
			}

			for i, expected := range tt.expectedLandings {
				if i >= len(landingCoords) {
					t.Errorf("Missing landing position %d: expected (%d,%d)", i, expected[0], expected[1])
					continue
				}
				actual := landingCoords[i]
				if actual[0] != expected[0] || actual[1] != expected[1] {
					t.Errorf("Landing position %d: expected (%d,%d), got (%d,%d)",
						i, expected[0], expected[1], actual[0], actual[1])
				}
			}
		})
	}
}

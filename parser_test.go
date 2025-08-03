package main

import (
	"testing"
)

func TestChessToBoard(t *testing.T) {
	tests := []struct {
		name     string
		chessPos string
		wantRow  int
		wantCol  int
		wantErr  bool
	}{
		{"a1", "a1", 7, 0, false},
		{"h8", "h8", 0, 7, false},
		{"e4", "e4", 4, 4, false},
		{"c3", "c3", 5, 2, false},
		{"invalid length", "abc", 0, 0, true},
		{"invalid row", "a9", 0, 0, true},
		{"invalid col", "i1", 0, 0, true},
		{"empty", "", 0, 0, true},
		{"row 0", "a0", 0, 0, true},
		{"col j", "j3", 0, 0, true},
		{"row 9", "b9", 0, 0, true},
		{"col k", "k5", 0, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			row, col, err := chessToBoard(tt.chessPos)
			if (err != nil) != tt.wantErr {
				t.Errorf("chessToBoard() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if row != tt.wantRow {
					t.Errorf("chessToBoard() row = %v, want %v", row, tt.wantRow)
				}
				if col != tt.wantCol {
					t.Errorf("chessToBoard() col = %v, want %v", col, tt.wantCol)
				}
			}
		})
	}
}

func TestParsePositions(t *testing.T) {
	tests := []struct {
		name         string
		positionsStr string
		pieceType    string
		wantCount    int
		wantErr      bool
	}{
		{
			name:         "single position",
			positionsStr: "e3",
			pieceType:    "WM",
			wantCount:    1,
			wantErr:      false,
		},
		{
			name:         "multiple positions",
			positionsStr: "c1, e1, e3, e5",
			pieceType:    "WK",
			wantCount:    4,
			wantErr:      false,
		},
		{
			name:         "with spaces",
			positionsStr: "c1 , e1 , e3 , e5",
			pieceType:    "WM",
			wantCount:    4,
			wantErr:      false,
		},
		{
			name:         "empty string",
			positionsStr: "",
			pieceType:    "WM",
			wantCount:    0,
			wantErr:      false,
		},
		{
			name:         "invalid position",
			positionsStr: "c1, invalid, e3",
			pieceType:    "WM",
			wantCount:    0,
			wantErr:      true,
		},
		{
			name:         "white square position",
			positionsStr: "a2", // a2 is a white square
			pieceType:    "WM",
			wantCount:    0,
			wantErr:      true, // Should error, not skip
		},
		{
			name:         "mixed valid and invalid",
			positionsStr: "c1, invalid, e3",
			pieceType:    "WM",
			wantCount:    0,
			wantErr:      true,
		},
		{
			name:         "boundary violation - row 9",
			positionsStr: "a9",
			pieceType:    "WM",
			wantCount:    0,
			wantErr:      true,
		},
		{
			name:         "boundary violation - col i",
			positionsStr: "i3",
			pieceType:    "WM",
			wantCount:    0,
			wantErr:      true,
		},
		{
			name:         "boundary violation - row 0",
			positionsStr: "a0",
			pieceType:    "WM",
			wantCount:    0,
			wantErr:      true,
		},
		{
			name:         "boundary violation - col j",
			positionsStr: "j5",
			pieceType:    "WM",
			wantCount:    0,
			wantErr:      true,
		},
		{
			name:         "mixed boundary violations",
			positionsStr: "c1, a9, e3, i5",
			pieceType:    "WM",
			wantCount:    0,
			wantErr:      true,
		},
		{
			name:         "wrong length position",
			positionsStr: "abc",
			pieceType:    "WM",
			wantCount:    0,
			wantErr:      true,
		},
		{
			name:         "single character",
			positionsStr: "a",
			pieceType:    "WM",
			wantCount:    0,
			wantErr:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			positions, err := parsePositions(tt.positionsStr, tt.pieceType)
			if (err != nil) != tt.wantErr {
				t.Errorf("parsePositions() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if len(positions) != tt.wantCount {
				t.Errorf("parsePositions() count = %v, want %v", len(positions), tt.wantCount)
			}
			for _, pos := range positions {
				if pos.Piece != tt.pieceType {
					t.Errorf("parsePositions() piece type = %v, want %v", pos.Piece, tt.pieceType)
				}
			}
		})
	}
}

func TestParseInitialSide(t *testing.T) {
	tests := []struct {
		name        string
		section     string
		colorPrefix string
		wantCount   int
		wantErr     bool
	}{
		{
			name:        "kings only",
			section:     "kings c1, e1",
			colorPrefix: "W",
			wantCount:   2,
			wantErr:     false,
		},
		{
			name:        "men only",
			section:     "men e3, e5, f4, g3",
			colorPrefix: "W",
			wantCount:   4,
			wantErr:     false,
		},
		{
			name:        "kings and men",
			section:     "kings c1, e1; men e3, e5, f4, g3",
			colorPrefix: "B",
			wantCount:   6,
			wantErr:     false,
		},
		{
			name:        "empty section",
			section:     "",
			colorPrefix: "W",
			wantCount:   0,
			wantErr:     false,
		},
		{
			name:        "invalid position in kings",
			section:     "kings c1, invalid; men e3, e5",
			colorPrefix: "W",
			wantCount:   0,
			wantErr:     true,
		},
		{
			name:        "boundary violation in kings",
			section:     "kings c1, a9; men e3, e5",
			colorPrefix: "W",
			wantCount:   0,
			wantErr:     true,
		},
		{
			name:        "boundary violation in men",
			section:     "kings c1, e1; men e3, i5",
			colorPrefix: "W",
			wantCount:   0,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			positions, err := parseInitialSide(tt.section, tt.colorPrefix)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseInitialSide() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if len(positions) != tt.wantCount {
				t.Errorf("parseInitialSide() count = %v, want %v", len(positions), tt.wantCount)
			}
			for _, pos := range positions {
				if len(pos.Piece) != 2 || pos.Piece[0] != tt.colorPrefix[0] {
					t.Errorf("parseInitialSide() piece type = %v, should start with %v", pos.Piece, tt.colorPrefix)
				}
			}
		})
	}
}

func TestParsePositionString(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantCount int
		wantErr   bool
	}{
		{
			name:      "valid complete position",
			input:     "whites: kings c1, e1, men e3, e5, f4, g3; blacks: kings a5, men c7, e7, f8, g7.",
			wantCount: 11, // Only positions on black squares
			wantErr:   false,
		},
		{
			name:      "whites only",
			input:     "whites: kings c1, e1, men e3, e5; blacks:",
			wantCount: 0,
			wantErr:   true, // Should error
		},
		{
			name:      "blacks only",
			input:     "whites: ; blacks: kings a5, men c7, e7, f8, g7.",
			wantCount: 0,
			wantErr:   true, // Should error
		},
		{
			name:      "both sides empty",
			input:     "whites: ; blacks:",
			wantCount: 0,
			wantErr:   true, // Should error
		},
		{
			name:      "missing blacks section",
			input:     "whites: kings c1, e1",
			wantCount: 0,
			wantErr:   true,
		},
		{
			name:      "empty input",
			input:     "",
			wantCount: 0,
			wantErr:   true,
		},
		{
			name:      "invalid format",
			input:     "just some random text",
			wantCount: 0,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			positions, err := parsePositionString(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("parsePositionString() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if len(positions) != tt.wantCount {
				t.Errorf("parsePositionString() count = %v, want %v", len(positions), tt.wantCount)
			}
		})
	}
}

func TestParseInitialPosition(t *testing.T) {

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
			name:    "invalid format",
			input:   "just random text",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseInitialPositionFromString(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseInitialPositionFromString() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				// Check that the board has pieces
				hasPieces := false
				for _, row := range result {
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
					t.Errorf("ParseInitialPosition() expected pieces on board, got none")
				}
			}
		})
	}
}

// Benchmark tests for performance
func BenchmarkParseInitialPosition(b *testing.B) {
	input := "whites: kings c1, e1, men e3, e5, f4, g3; blacks: kings a5, men c7, e7, f8, g7."

	for i := 0; i < b.N; i++ {
		_, _ = ParseInitialPositionFromString(input)
	}
}

// Test for createEmptyBoard function
func TestCreateEmptyBoard(t *testing.T) {
	board := createEmptyBoard()

	// Check board dimensions
	if len(board) != 8 {
		t.Errorf("createEmptyBoard() expected 8 rows, got %d", len(board))
	}

	for i, row := range board {
		if len(row) != 8 {
			t.Errorf("createEmptyBoard() row %d expected 8 columns, got %d", i, len(row))
		}

		// Check that all cells are empty
		for j, cell := range row {
			if cell != "" {
				t.Errorf("createEmptyBoard() cell [%d][%d] expected empty string, got %s", i, j, cell)
			}
		}
	}
}

// Test for boardToChess function
func TestBoardToChess(t *testing.T) {
	tests := []struct {
		name     string
		row      int
		col      int
		expected string
	}{
		{
			name:     "a1",
			row:      7,
			col:      0,
			expected: "a1",
		},
		{
			name:     "h8",
			row:      0,
			col:      7,
			expected: "h8",
		},
		{
			name:     "e4",
			row:      4,
			col:      4,
			expected: "e4",
		},
		{
			name:     "c3",
			row:      5,
			col:      2,
			expected: "c3",
		},
		{
			name:     "f6",
			row:      2,
			col:      5,
			expected: "f6",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := boardToChess(tt.row, tt.col)
			if result != tt.expected {
				t.Errorf("boardToChess(%d, %d) expected %s, got %s", tt.row, tt.col, tt.expected, result)
			}
		})
	}
}

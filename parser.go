package main

import (
	"fmt"
	"strconv"
	"strings"
)

// chessToBoard converts chess notation to board coordinates
func chessToBoard(chessPos string) (int, int, error) {
	if len(chessPos) != 2 {
		return 0, 0, fmt.Errorf("invalid chess position: %s", chessPos)
	}

	col := int(chessPos[0] - 'a') // a=0, b=1, etc.
	rowStr := string(chessPos[1])
	rowNum, err := strconv.Atoi(rowStr)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid row number: %s", rowStr)
	}

	row := 8 - rowNum // 8=0, 7=1, etc.

	if row < 0 || row >= 8 || col < 0 || col >= 8 {
		return 0, 0, fmt.Errorf("position out of bounds: %s", chessPos)
	}

	return row, col, nil
}

// boardToChess converts board coordinates to chess notation
func boardToChess(row, col int) string {
	colChar := string(rune('a' + col))
	rowNum := 8 - row
	return colChar + strconv.Itoa(rowNum)
}

// parsePositions parses a list of positions for a given piece type
func parsePositions(positionsStr string, pieceType string) ([]PiecePosition, error) {
	var positions []PiecePosition

	// Split by comma and clean up
	posList := strings.Split(positionsStr, ",")

	for _, pos := range posList {
		pos = strings.TrimSpace(pos)
		if pos == "" {
			continue
		}
		// Must be exactly 2 characters
		if len(pos) != 2 {
			return nil, fmt.Errorf("invalid position '%s': must be 2 characters", pos)
		}
		row, col, err := chessToBoard(pos)
		if err != nil {
			return nil, fmt.Errorf("invalid position '%s': %v", pos, err)
		}
		// Only place pieces on black squares
		if (row+col)%2 != 1 {
			return nil, fmt.Errorf("invalid position '%s': not a black square", pos)
		}
		positions = append(positions, PiecePosition{
			Row:   row,
			Col:   col,
			Piece: pieceType,
		})
	}
	return positions, nil
}

// parseInitialSide parses kings and men from a section (whites or blacks)
func parseInitialSide(section string, colorPrefix string) ([]PiecePosition, error) {
	var allPositions []PiecePosition

	// Parse kings
	if strings.Contains(section, "kings") {
		kingsStart := strings.Index(section, "kings")
		if kingsStart != -1 {
			// Find where kings section ends (either at "men" or at the end)
			kingsEnd := len(section)
			menIndex := strings.Index(section, "men")
			if menIndex != -1 && menIndex > kingsStart {
				kingsEnd = menIndex
			}

			// Extract kings positions
			kingsText := strings.TrimSpace(section[kingsStart+5 : kingsEnd])
			kingsText = strings.TrimSuffix(kingsText, ";")
			kingsText = strings.TrimSpace(kingsText)

			positions, err := parsePositions(kingsText, colorPrefix+"K")
			if err != nil {
				return nil, fmt.Errorf("error parsing %s kings: %v", colorPrefix, err)
			}
			allPositions = append(allPositions, positions...)
		}
	}

	// Parse men
	if strings.Contains(section, "men") {
		menStart := strings.Index(section, "men")
		if menStart != -1 {
			// Extract everything after "men"
			menText := strings.TrimSpace(section[menStart+3:])
			menText = strings.TrimSuffix(menText, ";")
			menText = strings.TrimSpace(menText)

			positions, err := parsePositions(menText, colorPrefix+"M")
			if err != nil {
				return nil, fmt.Errorf("error parsing %s men: %v", colorPrefix, err)
			}
			allPositions = append(allPositions, positions...)
		}
	}

	return allPositions, nil
}

// parsePositionString parses the entire position string and returns all piece positions
func parsePositionString(input string) ([]PiecePosition, error) {
	var allPositions []PiecePosition
	// Remove trailing dot and whitespace
	input = strings.TrimSpace(input)
	input = strings.TrimSuffix(input, ".")
	// Split into whites and blacks sections
	parts := strings.Split(input, "blacks:")
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid format: must contain both 'whites:' and 'blacks:'")
	}
	whitesSection := strings.Split(parts[0], "whites:")[1]
	blacksSection := parts[1]

	// Parse whites
	whitePositions, err := parseInitialSide(whitesSection, "W")
	if err != nil {
		return nil, fmt.Errorf("whites: %v", err)
	}
	// Parse blacks
	blackPositions, err := parseInitialSide(blacksSection, "B")
	if err != nil {
		return nil, fmt.Errorf("blacks: %v", err)
	}
	// Enforce both sides must have at least one piece
	if len(whitePositions) == 0 || len(blackPositions) == 0 {
		return nil, fmt.Errorf("both sides must have at least one piece")
	}
	allPositions = append(allPositions, whitePositions...)
	allPositions = append(allPositions, blackPositions...)
	return allPositions, nil
}

// createEmptyBoard creates a new empty 8x8 board
func createEmptyBoard() Board {
	board := make(Board, 8)
	for i := range board {
		board[i] = make([]string, 8)
		for j := range board[i] {
			board[i][j] = ""
		}
	}
	return board
}

// ParseInitialPosition parses the initial position string and returns a Board or error
func ParseInitialPositionFromString(positionStr string) (Board, error) {
	// Create a new empty board
	board := createEmptyBoard()

	input := strings.ToLower(strings.TrimSpace(positionStr))

	// Parse all positions
	positions, err := parsePositionString(input)
	if err != nil {
		return board, err
	}

	// Apply positions to board
	for _, pos := range positions {
		board[pos.Row][pos.Col] = pos.Piece
	}

	return board, nil
}

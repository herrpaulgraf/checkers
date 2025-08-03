package main

import (
	"fmt"
	"strings"
)

// PiecePosition represents a piece on the board
type PiecePosition struct {
	Row   int    `json:"row"`
	Col   int    `json:"col"`
	Piece string `json:"piece"`
}

// Move represents a move in the game
type Move struct {
	Positions []PiecePosition `json:"positions"` // Start, intermediate, end positions
	Captures  []PiecePosition `json:"captures"`  // Positions where pieces were captured during this move
}

// Problem represents a checkers problem
type Problem struct {
	Boards        []Board           `json:"boards"`
	Moves         []Move            `json:"moves"`         // List of moves to solve the problem
	PossibleMoves map[string][]Move `json:"possibleMoves"` // HashMap: "row,col" -> list of possible moves
}

// Board represents a checkers board as a 2-D array of strings
type Board [][]string

// ParseResult represents the result of parsing a position
type ParseResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Board   Board  `json:"board"`
}

// ProblemWithSolution represents a problem with its solution from the problems file
type ProblemWithSolution struct {
	Name     string `json:"name"`
	Position string `json:"position"`
	Solution string `json:"solution"`
}

// NewMove creates a new Move with the given positions and captures
func NewMove(positions []PiecePosition, captures []PiecePosition) *Move {
	return &Move{
		Positions: positions,
		Captures:  captures,
	}
}

// CombineMoves combines two moves into a single move
// The second move should start from where the first move ends
func CombineMoves(move1 Move, move2 Move) *Move {

	// Combine positions (start from move1, then add move2's positions except the first one)
	combinedPositions := make([]PiecePosition, 0, len(move1.Positions)+len(move2.Positions)-1)
	combinedPositions = append(combinedPositions, move1.Positions...)
	combinedPositions = append(combinedPositions, move2.Positions[1:]...)

	// Combine captures
	combinedCaptures := make([]PiecePosition, 0, len(move1.Captures)+len(move2.Captures))
	combinedCaptures = append(combinedCaptures, move1.Captures...)
	combinedCaptures = append(combinedCaptures, move2.Captures...)

	return NewMove(combinedPositions, combinedCaptures)
}

// RollbackLastMove removes the last move from a problem and returns the updated problem
func RollbackLastMove(problem Problem) (Problem, error) {
	if len(problem.Moves) == 0 {
		return problem, fmt.Errorf("no moves to rollback")
	}

	// Remove the last move and board
	updatedMoves := problem.Moves[:len(problem.Moves)-1]
	updatedBoards := problem.Boards[:len(problem.Boards)-1]

	// Get the previous board state
	previousBoard := updatedBoards[len(updatedBoards)-1]

	// Create updated problem
	updatedProblem := Problem{
		Boards:        updatedBoards,
		Moves:         updatedMoves,
		PossibleMoves: GetPossibleMovesForBoard(previousBoard, updatedMoves),
	}

	return updatedProblem, nil
}

// RestartProblem resets a problem to its initial state (first board, no moves)
func RestartProblem(problem Problem) (Problem, error) {
	if len(problem.Boards) == 0 {
		return problem, fmt.Errorf("no boards in problem")
	}

	// Get the initial board state
	initialBoard := problem.Boards[0]

	// Create restarted problem
	restartedProblem := Problem{
		Boards:        []Board{initialBoard},
		Moves:         []Move{},
		PossibleMoves: GetPossibleMovesForBoard(initialBoard, []Move{}),
	}

	return restartedProblem, nil
}

// ApplyMoveToProblem applies a move to a problem and returns the updated problem
func ApplyMoveToProblem(problem Problem, move Move) (Problem, error) {
	if len(problem.Boards) == 0 {
		return problem, fmt.Errorf("no boards in problem")
	}
	currentBoard := problem.Boards[len(problem.Boards)-1]
	newBoard := ApplyMove(currentBoard, move)
	updatedProblem := Problem{
		Boards:        append(problem.Boards, newBoard),
		Moves:         append(problem.Moves, move),
		PossibleMoves: GetPossibleMovesForBoard(newBoard, append(problem.Moves, move)),
	}
	return updatedProblem, nil
}

// FormatMove formats a move in chess notation (e.g., "a3-b4" or "a3:c5" for captures)
func FormatMove(move Move) string {
	if len(move.Positions) == 0 {
		return ""
	}

	start := boardToChess(move.Positions[0].Row, move.Positions[0].Col)
	end := boardToChess(move.Positions[len(move.Positions)-1].Row, move.Positions[len(move.Positions)-1].Col)

	separator := "-"
	if len(move.Captures) > 0 {
		separator = ":"
	}

	return start + separator + end
}

// CheckSolution checks if a list of moves matches the solution
func CheckSolution(problemWithSolution ProblemWithSolution, moves []Move) bool {
	// Step 1: Convert Move objects to strings
	moveStrings := make([]string, 0, len(moves))
	for _, move := range moves {
		moveString := FormatMove(move)
		if moveString != "" {
			moveStrings = append(moveStrings, moveString)
		}
	}

	// Step 2: Parse the solution string and split by pipe to get multiple variants
	solutionVariants := parseSolutionVariants(problemWithSolution.Solution)

	// Special case: if both solution and moves are empty, return true
	if len(solutionVariants) == 0 && len(moveStrings) == 0 {
		return true
	}

	// Step 3: Check if any variant matches
	for _, variant := range solutionVariants {
		if checkVariantMatch(moveStrings, variant) {
			return true
		}
	}

	return false
}

// parseSolutionVariants parses a solution string and returns multiple variants separated by pipe
func parseSolutionVariants(solution string) [][]string {
	if solution == "" {
		return [][]string{}
	}

	// Split by pipe to get different variants
	variants := strings.Split(solution, "|")
	var result [][]string

	for _, variant := range variants {
		variant = strings.TrimSpace(variant)
		if variant != "" {
			moveStrings := parseSolutionString(variant)
			if len(moveStrings) > 0 {
				result = append(result, moveStrings)
			}
		}
	}

	return result
}

// checkVariantMatch checks if the actual moves match a specific solution variant
func checkVariantMatch(actualMoves []string, solutionMoves []string) bool {
	// Separate your moves and opponent moves from the solution
	yourMoves, opponentMoves := separateYourAndOpponentMoves(solutionMoves)

	// Separate your moves and opponent moves from the actual moves
	actualYourMoves, actualOpponentMoves := separateYourAndOpponentMoves(actualMoves)

	// Compare the four sets
	return setsEqual(actualYourMoves, yourMoves) && setsEqual(actualOpponentMoves, opponentMoves)
}

// separateYourAndOpponentMoves separates moves into your moves (even indices) and opponent moves (odd indices)
func separateYourAndOpponentMoves(moves []string) ([]string, []string) {
	var yourMoves []string
	var opponentMoves []string

	for i, move := range moves {
		if i%2 == 0 {
			// Even index - your move
			yourMoves = append(yourMoves, move)
		} else {
			// Odd index - opponent move
			opponentMoves = append(opponentMoves, move)
		}
	}

	return yourMoves, opponentMoves
}

// setsEqual checks if two sets of moves are equal (order doesn't matter)
func setsEqual(set1, set2 []string) bool {
	if len(set1) != len(set2) {
		return false
	}

	// Create maps to count occurrences
	count1 := make(map[string]int)
	count2 := make(map[string]int)

	for _, move := range set1 {
		count1[move]++
	}

	for _, move := range set2 {
		count2[move]++
	}

	// Compare the maps
	for move, count := range count1 {
		if count2[move] != count {
			return false
		}
	}

	for move, count := range count2 {
		if count1[move] != count {
			return false
		}
	}

	return true
}

// parseSolutionString parses a solution string and returns a list of move strings
func parseSolutionString(solution string) []string {
	if solution == "" {
		return []string{}
	}

	// Split by spaces and filter out empty strings and move numbers
	var moveStrings []string
	parts := strings.Fields(solution)

	for _, part := range parts {
		// Skip move numbers (like "1.", "2.", etc.)
		if strings.HasSuffix(part, ".") {
			continue
		}

		// Skip empty strings
		if strings.TrimSpace(part) == "" {
			continue
		}

		// Add valid move strings
		moveStrings = append(moveStrings, strings.TrimSpace(part))
	}

	return moveStrings
}

package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// GetNextMoveSide determines which side should make the next move
func (a *App) GetNextMoveSide(problem Problem) string {
	return GetNextMoveSide(problem.Moves)
}

// LoadProblemsWithSolutions reads and parses the problems.txt file
func (a *App) LoadProblemsWithSolutions() ([]ProblemWithSolution, error) {
	file, err := os.Open("problems.txt")
	if err != nil {
		return nil, fmt.Errorf("failed to open problems.txt: %v", err)
	}
	defer file.Close()

	var problems []ProblemWithSolution
	scanner := bufio.NewScanner(file)

	var currentProblem ProblemWithSolution
	lineCount := 0

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		lineCount++
		switch lineCount % 3 {
		case 1: // Problem name
			if currentProblem.Name != "" {
				problems = append(problems, currentProblem)
			}
			currentProblem = ProblemWithSolution{Name: line}
		case 2: // Position
			currentProblem.Position = line
		case 0: // Solution (ignored for now)
			currentProblem.Solution = line
			problems = append(problems, currentProblem)
			currentProblem = ProblemWithSolution{}
		}
	}

	// Add the last problem if it's incomplete
	if currentProblem.Name != "" && currentProblem.Position != "" {
		problems = append(problems, currentProblem)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading problems.txt: %v", err)
	}

	return problems, nil
}

// GetProblemsWithSolutions returns the list of problems with solutions
func (a *App) GetProblemsWithSolutions() ([]ProblemWithSolution, error) {
	return a.LoadProblemsWithSolutions()
}

// App method wrapper for Wails compatibility
func (a *App) ApplyMoveToProblem(problem Problem, move Move) (Problem, error) {
	return ApplyMoveToProblem(problem, move)
}

// Refactor ParseProblem to use GetPossibleMoves
func (a *App) ParseProblem(positionStr string) (Problem, error) {
	board, err := ParseInitialPositionFromString(positionStr)
	if err != nil {
		return Problem{}, err
	}
	problem := Problem{
		Boards:        []Board{board},
		Moves:         []Move{},
		PossibleMoves: GetPossibleMovesForBoard(board, []Move{}),
	}
	return problem, nil
}

// App method wrappers for Wails compatibility
func (a *App) RollbackLastMove(problem Problem) (Problem, error) {
	return RollbackLastMove(problem)
}

func (a *App) RestartProblem(problem Problem) (Problem, error) {
	return RestartProblem(problem)
}

// BoardToPositionString converts a board state to a position string
func (a *App) BoardToPositionString(board Board) string {
	whites := make(map[string][]string)
	blacks := make(map[string][]string)

	// Initialize maps
	whites["kings"] = []string{}
	whites["men"] = []string{}
	blacks["kings"] = []string{}
	blacks["men"] = []string{}

	// Scan the board and collect pieces
	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			piece := board[row][col]
			if piece != "" {
				position := boardToChess(row, col)
				switch piece {
				case "WM":
					whites["men"] = append(whites["men"], position)
				case "WK":
					whites["kings"] = append(whites["kings"], position)
				case "BM":
					blacks["men"] = append(blacks["men"], position)
				case "BK":
					blacks["kings"] = append(blacks["kings"], position)
				}
			}
		}
	}

	// Build the position string
	var parts []string

	// Add whites section if there are white pieces
	if len(whites["kings"]) > 0 || len(whites["men"]) > 0 {
		whitePart := "Whites:"
		if len(whites["kings"]) > 0 {
			whitePart += " kings " + strings.Join(whites["kings"], ", ")
		}
		if len(whites["men"]) > 0 {
			if len(whites["kings"]) > 0 {
				whitePart += ";"
			}
			whitePart += " men " + strings.Join(whites["men"], ", ")
		}
		parts = append(parts, whitePart)
	}

	// Add blacks section if there are black pieces
	if len(blacks["kings"]) > 0 || len(blacks["men"]) > 0 {
		blackPart := "blacks:"
		if len(blacks["kings"]) > 0 {
			blackPart += " kings " + strings.Join(blacks["kings"], ", ")
		}
		if len(blacks["men"]) > 0 {
			if len(blacks["kings"]) > 0 {
				blackPart += ";"
			}
			blackPart += " men " + strings.Join(blacks["men"], ", ")
		}
		parts = append(parts, blackPart)
	}

	return strings.Join(parts, "; ")
}

// App method wrapper for Wails compatibility
func (a *App) FormatMove(move Move) string {
	return FormatMove(move)
}

// App method wrapper for Wails compatibility
func (a *App) CheckSolution(problemWithSolution ProblemWithSolution, moves []Move) bool {
	return CheckSolution(problemWithSolution, moves)
}

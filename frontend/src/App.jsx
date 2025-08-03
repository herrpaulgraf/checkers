import {useState, useEffect, useRef} from 'react';
import './App.css';
import {ParseProblem, ApplyMoveToProblem, RollbackLastMove, RestartProblem, BoardToPositionString, GetProblemsWithSolutions, CheckSolution} from "../wailsjs/go/main/App";

function App() {
    const [gameStarted, setGameStarted] = useState(false);
    const [status, setStatus] = useState("Left-click to place white pieces, right-click to place black pieces. Or enter a position string below.");
    const [positionInput, setPositionInput] = useState('');
    const [boardPieces, setBoardPieces] = useState(Array(8).fill(null).map(() => Array(8).fill(null)));
    const [possibleMoves, setPossibleMoves] = useState({});
    const [animatingColor, setAnimatingColor] = useState(null);
    const [waitingForClick, setWaitingForClick] = useState(false);
    const [selectedPiece, setSelectedPiece] = useState(null);
    const [highlightedSquares, setHighlightedSquares] = useState([]);
    const [draggedPiece, setDraggedPiece] = useState(null);
    const [currentProblem, setCurrentProblem] = useState(null);
    const [showingSolution, setShowingSolution] = useState(false);
    	const [problemsWithSolutions, setProblemsWithSolutions] = useState([]);
	const [selectedProblemWithSolution, setSelectedProblemWithSolution] = useState('');
	const [currentProblemWithSolution, setCurrentProblemWithSolution] = useState(null);
    const animationTimeoutRef = useRef(null);
    
    const updatePositionInput = (e) => setPositionInput(e.target.value);
    
    // Load problems with solutions on component mount
    useEffect(() => {
        const loadProblemsWithSolutions = async () => {
            try {
                const problems = await GetProblemsWithSolutions();
                setProblemsWithSolutions(problems);
            } catch (error) {
                console.error('Failed to load problems with solutions:', error);
                setStatus('Failed to load problems with solutions');
            }
        };
        
        loadProblemsWithSolutions();
    }, []);
    
    // Handle problem with solution selection
    const handleProblemWithSolutionSelect = (e) => {
        const selectedIndex = e.target.value;
        if (selectedIndex === '') {
            setSelectedProblemWithSolution('');
            setPositionInput('');
            setCurrentProblemWithSolution(null);
            return;
        }
        
        const problem = problemsWithSolutions[selectedIndex];
        setSelectedProblemWithSolution(selectedIndex);
        setPositionInput(problem.position);
        setCurrentProblemWithSolution(problem);
        setStatus(`Loaded problem with solution: ${problem.name}`);
    };
    
    // Check if a piece at the given position can move
    const canPieceMove = (row, col) => {
        const key = `${row},${col}`;
        return possibleMoves[key] && possibleMoves[key].length > 0;
    };
    
    // Get destination positions from moves
    const getDestinationPositions = (moves) => {
        return moves.map(move => {
            const endPosition = move.positions[move.positions.length - 1];
            return [endPosition.row, endPosition.col];
        });
    };
    
    // Check if a square is highlighted as a possible destination
    const isHighlightedSquare = (row, col) => {
        return highlightedSquares.some(([destRow, destCol]) => destRow === row && destCol === col);
    };
    
    // Find the move that matches the user's selection
    const findMatchingMove = (fromRow, fromCol, toRow, toCol) => {
        const key = `${fromRow},${fromCol}`;
        const moves = possibleMoves[key];
        if (!moves) return null;
        
        return moves.find(move => {
            const endPosition = move.positions[move.positions.length - 1];
            return endPosition.row === toRow && endPosition.col === toCol;
        });
    };

    // Convert row/col coordinates to chess notation (a1-h8)
    const toChessNotation = (row, col) => {
        const file = String.fromCharCode(97 + col);
        const rank = 8 - row;
        return file + rank;
    };
    
    // Format a single move in chess notation
    const formatMove = (move) => {
        const start = toChessNotation(move.positions[0].row, move.positions[0].col);
        const end = toChessNotation(move.positions[move.positions.length - 1].row, move.positions[move.positions.length - 1].col);
        const separator = move.captures.length > 0 ? ':' : '-';
        return `${start}${separator}${end}`;
    };
    
    // Update status with information from the problem
    const updateStatus = (problem) => {
        if (!problem) return;
        
        if (problem.moves.length === 0) {
            setStatus("No moves made yet. White's turn to move.");
            return;
        }
        
        let statusText = `Moves executed:\n`;
        
        // Group moves into pairs (White move + Black move)
        for (let i = 0; i < problem.moves.length; i += 2) {
            const moveNumber = Math.floor(i / 2) + 1;
            const whiteMove = problem.moves[i];
            
            if (whiteMove) {
                const blackMove = problem.moves[i + 1];
                if (blackMove) {
                    statusText += `${moveNumber}. ${formatMove(whiteMove)}         ${formatMove(blackMove)}\n`;
                } else {
                    statusText += `${moveNumber}. ${formatMove(whiteMove)}\n`;
                }
            }
        }
        
        setStatus(statusText);
    };

    // Handle piece move (both drag and drop and click)
    const handlePieceMove = async (fromRow, fromCol, toRow, toCol) => {
        if (!currentProblem) {
            setStatus("No problem loaded. Please enter a starting position first.");
            return;
        }

        const selectedMove = findMatchingMove(fromRow, fromCol, toRow, toCol);
        if (!selectedMove) {
            setStatus(`Invalid move from (${fromRow},${fromCol}) to (${toRow},${toCol})`);
            return;
        }

        try {
            const updatedProblem = await ApplyMoveToProblem(currentProblem, selectedMove);
            
            setCurrentProblem(updatedProblem);
            setBoardPieces(updatedProblem.boards[updatedProblem.boards.length - 1]);
            setPossibleMoves(updatedProblem.possibleMoves);
            
            setTimeout(() => {
                startAnimationForMovablePieces();
            }, 500);

            updateStatus(updatedProblem);
            setSelectedPiece(null);
            setHighlightedSquares([]);
            setDraggedPiece(null);
            
        } catch (error) {
            setStatus(`Error executing move: ${error.message}`);
        }
    };
    
    // Drag event handlers
    const handleDragStart = (event, row, col) => {
        if (canPieceMove(row, col)) {
            setDraggedPiece({row, col});
            event.dataTransfer.effectAllowed = 'move';
            event.dataTransfer.setData('text/plain', `${row},${col}`);
            event.dataTransfer.setDragImage(event.target, 25, 25);
            
            const key = `${row},${col}`;
            const destinations = getDestinationPositions(possibleMoves[key]);
            setSelectedPiece({row, col});
            setHighlightedSquares(destinations);
            setStatus(`Dragging piece from (${row},${col}). Drop on a highlighted square to make a move.`);
        }
    };
    
    const handleDragOver = (event) => {
        event.preventDefault();
        event.dataTransfer.dropEffect = 'move';
    };
    
    const handleDrop = (event, toRow, toCol) => {
        event.preventDefault();
        if (draggedPiece && isHighlightedSquare(toRow, toCol)) {
            handlePieceMove(draggedPiece.row, draggedPiece.col, toRow, toCol);
        }
        setDraggedPiece(null);
    };
    
    // Start animation for pieces that can move
    const startAnimationForMovablePieces = () => {
        setAnimatingColor('movable');
        setWaitingForClick(false);
    };

    // Handle click on board squares
    const handleBoardClick = (event) => {
        const square = event.target.closest('.square');
        if (!square) return;
        
        const row = parseInt(square.dataset.row);
        const col = parseInt(square.dataset.col);
        
        // Only allow piece placement when game hasn't started yet
        if (!gameStarted) {
            const newBoard = [...boardPieces];
            
            // Left click for white piece, right click for black piece
            if (event.button === 0) { // Left click
                if (boardPieces[row][col] === 'WM') {
                    // Remove white piece if clicking on existing white piece
                    newBoard[row][col] = null;
                    setBoardPieces(newBoard);
                    setStatus(`Removed white piece at (${row},${col}). Left-click to place white pieces.`);
                } else {
                    // Place white piece
                    newBoard[row][col] = 'WM';
                    setBoardPieces(newBoard);
                    setStatus(`Placed white piece at (${row},${col}). Right-click to place black pieces.`);
                }
            } else if (event.button === 2) { // Right click
                if (boardPieces[row][col] === 'BM') {
                    // Remove black piece if clicking on existing black piece
                    newBoard[row][col] = null;
                    setBoardPieces(newBoard);
                    setStatus(`Removed black piece at (${row},${col}). Right-click to place black pieces.`);
                } else {
                    // Place black piece
                    newBoard[row][col] = 'BM';
                    setBoardPieces(newBoard);
                    setStatus(`Placed black piece at (${row},${col}). Left-click for white pieces.`);
                }
            }
            return;
        }
        
        // Game logic for when game has started
        if (canPieceMove(row, col)) {
            const key = `${row},${col}`;
            const destinations = getDestinationPositions(possibleMoves[key]);
            
            setSelectedPiece({row, col});
            setHighlightedSquares(destinations);
        } else if (selectedPiece && isHighlightedSquare(row, col)) {
            handlePieceMove(selectedPiece.row, selectedPiece.col, row, col);
        } else {
            setSelectedPiece(null);
            setHighlightedSquares([]);
            setStatus("Selection cleared. Click on a movable piece to see its possible moves.");
        }
    };

    // Cleanup animation timeout on unmount
    useEffect(() => {
        return () => {
            if (animationTimeoutRef.current) {
                clearTimeout(animationTimeoutRef.current);
            }
        };
    }, []);

    // Animation effect
    useEffect(() => {
        if (animatingColor && !waitingForClick) {
            animationTimeoutRef.current = setTimeout(() => {
                setWaitingForClick(true);
            }, 3000);
        }
    }, [animatingColor, waitingForClick]);

    // Start solving the problem
    const startSolving = async () => {
        // Check if we have manually placed pieces or text input
        const hasManualPieces = boardPieces.some(row => row.some(piece => piece !== null));
        
        if (!positionInput.trim() && !hasManualPieces) {
            setStatus("Please enter a starting position or place pieces on the board manually.");
            return;
        }
        
        try {
            let problem;
            
            if (positionInput.trim()) {
                // Use text input if provided
                problem = await ParseProblem(positionInput);
            } else {
                // Create problem from manually placed pieces
                const positionString = await BoardToPositionString(boardPieces);
                if (!positionString.trim()) {
                    setStatus("No pieces placed on board. Please place pieces manually or enter a position string.");
                    return;
                }
                problem = await ParseProblem(positionString);
            }
      
            setBoardPieces(problem.boards[0]);
            setPossibleMoves(problem.possibleMoves);
            setCurrentProblem(problem);
            setGameStarted(true);
            
            // If we have a current problem with solution, keep it; otherwise clear it
            if (!currentProblemWithSolution) {
                setCurrentProblemWithSolution(null);
            }
            
            setStatus("Starting position parsed successfully! White's turn to move.");
            
            setTimeout(() => {
                startAnimationForMovablePieces();
            }, 1000);

        } catch (error) {
            setStatus("Error parsing position. Please check the format.\n\nExpected format:\nWhites: kings c1, e1, men e3, e5, f4, g3; blacks: kings a5, men c7, e7, f8, g7.\n\nUse chess notation (a1-h8) for positions.");
        }
    };
    
    // Rollback the last move
    const rollbackMove = async () => {
        if (!currentProblem || currentProblem.moves.length === 0) {
            return;
        }
        
        try {
            const updatedProblem = await RollbackLastMove(currentProblem);
            
            setCurrentProblem(updatedProblem);
            setBoardPieces(updatedProblem.boards[updatedProblem.boards.length - 1]);
            setPossibleMoves(updatedProblem.possibleMoves);
            
            setSelectedPiece(null);
            setHighlightedSquares([]);
            setDraggedPiece(null);
            
            updateStatus(updatedProblem);
            
            setTimeout(() => {
                startAnimationForMovablePieces();
            }, 500);
            
        } catch (error) {
            setStatus(`Error rolling back move: ${error.message}`);
        }
    };
    
    // Restart the problem to initial state
    const restartProblem = async () => {
        if (!currentProblem) {
            return;
        }
        
        try {
            const restartedProblem = await RestartProblem(currentProblem);
            
            setCurrentProblem(restartedProblem);
            setBoardPieces(restartedProblem.boards[0]);
            setPossibleMoves(restartedProblem.possibleMoves);
            
            setSelectedPiece(null);
            setHighlightedSquares([]);
            setDraggedPiece(null);
            
            updateStatus(restartedProblem);
            
            setTimeout(() => {
                startAnimationForMovablePieces();
            }, 500);
            
        } catch (error) {
            setStatus(`Error restarting problem: ${error.message}`);
        }
    };
    
    // Check solution - verify against backend and show result
    const checkSolution = async () => {
        if (!currentProblem || currentProblem.moves.length === 0) {
            setStatus("No moves to check. Please make some moves first.");
            return;
        }

        let solutionText = "Solution Check:\n\n";
        
        // Group moves into pairs (White move + Black move) for display
        for (let i = 0; i < currentProblem.moves.length; i += 2) {
            const moveNumber = Math.floor(i / 2) + 1;
            const whiteMove = currentProblem.moves[i];
            
            if (whiteMove) {
                const blackMove = currentProblem.moves[i + 1];
                if (blackMove) {
                    solutionText += `${moveNumber}. ${formatMove(whiteMove)}         ${formatMove(blackMove)}\n`;
                } else {
                    solutionText += `${moveNumber}. ${formatMove(whiteMove)}\n`;
                }
            }
        }

        // Check if we have a problem with solution to verify against
        if (currentProblemWithSolution) {
            try {
                const isCorrect = await CheckSolution(currentProblemWithSolution, currentProblem.moves);
                
                if (isCorrect) {
                    solutionText += "\n✅ SOLUTION IS CORRECT! 🎉\n";
                    solutionText += `\nProblem: ${currentProblemWithSolution.name}`;
                } else {
                    solutionText += "\n❌ SOLUTION IS INCORRECT!\n";
                    solutionText += `\nProblem: ${currentProblemWithSolution.name}`;
                    solutionText += "\n\nYour moves don't match the expected solution.";
                }
            } catch (error) {
                solutionText += "\n⚠️ Error checking solution: " + error.message;
            }
        } else {
            solutionText += "\n📝 No solution to verify against.";
            solutionText += "\n\nThis is a custom position without a predefined solution.";
        }
        
        setStatus(solutionText);
        setShowingSolution(true);
    };

    // Handle when user is ready after copying solution
    const handleReadyAfterCopy = () => {
        resetToInitialState();
    };

    // Reset to initial state
    const resetToInitialState = () => {
        setGameStarted(false);
        setPositionInput('');
        setBoardPieces(Array(8).fill(null).map(() => Array(8).fill(null)));
        setPossibleMoves({});
        setCurrentProblem(null);
        setAnimatingColor(null);
        setWaitingForClick(false);
        setSelectedPiece(null);
        setHighlightedSquares([]);
        setDraggedPiece(null);
        setShowingSolution(false);
        setSelectedProblemWithSolution('');
        setCurrentProblemWithSolution(null);
        setStatus("Left-click to place white pieces, right-click to place black pieces. Or enter a position string below.");
        
        // Clear any animation timeouts
        if (animationTimeoutRef.current) {
            clearTimeout(animationTimeoutRef.current);
        }
    };
    
    // Create a simple 8x8 checkers board with pieces
    const createBoard = () => {
        const board = [];
        for (let row = 0; row < 8; row++) {
            const boardRow = [];
            for (let col = 0; col < 8; col++) {
                const isBlackSquare = (row + col) % 2 === 1;
                const squareClass = isBlackSquare ? 'square black' : 'square white';
                const piece = boardPieces[row][col];
                
                const index = isBlackSquare ? toChessNotation(row, col) : null;
                const isHighlighted = isHighlightedSquare(row, col);
                
                const finalSquareClass = `${squareClass} ${
                    isHighlighted ? 'highlighted' : ''
                }`.trim();
                
                boardRow.push(
                    <div 
                        key={`${row}-${col}`} 
                        className={finalSquareClass}
                        data-row={row}
                        data-col={col}
                        onDragOver={handleDragOver}
                        onDrop={(e) => handleDrop(e, row, col)}
                    >
                        {isBlackSquare && (
                            <div className="square-index">{index}</div>
                        )}
                        {piece && (
                            <div 
                                className={`piece ${piece.toLowerCase()} ${
                                    animatingColor === 'movable' && canPieceMove(row, col) ? 'bouncing' : ''
                                }`}
                                draggable={canPieceMove(row, col)}
                                onDragStart={(e) => handleDragStart(e, row, col)}
                            >
                                {piece === 'WK' ? '♔' : piece === 'BK' ? '♚' : ''}
                            </div>
                        )}
                    </div>
                );
            }
            board.push(
                <div key={row} className="board-row">
                    {boardRow}
                </div>
            );
        }
        return board;
    };

    return (
        <div id="App">
            <div className="game-container">
                {/* Left side - Checkers Board */}
                <div className="board-container">
                    <h2>Checkers Board</h2>
                    <div 
                        className={`checkers-board ${!gameStarted ? 'placement-mode' : ''}`}
                        onClick={handleBoardClick}
                        onContextMenu={(e) => {
                            e.preventDefault();
                            handleBoardClick(e);
                        }}
                    >
                        {createBoard()}
                    </div>
                </div>
                
                {/* Right side - Controls and Status */}
                <div className="controls-container">
                    <h2>Game Controls</h2>
                    
                    {!gameStarted ? (
                        /* Initial state - Position input */
                        <div className="input-section">
                            <h3>Enter starting position or select from list</h3>
                            <div className="input-box">
                                <div className="problems-with-solutions-section">
                                    <select
                                        id="problems-with-solutions"
                                        className="problems-with-solutions-select"
                                        value={selectedProblemWithSolution}
                                        onChange={handleProblemWithSolutionSelect}
                                    >
                                        <option value="">Select a problem...</option>
                                        {problemsWithSolutions.map((problem, index) => (
                                            <option key={index} value={index}>
                                                {problem.name}
                                            </option>
                                        ))}
                                    </select>
                                </div>
                                <textarea 
                                    className="position-input" 
                                    value={positionInput}
                                    onChange={updatePositionInput}
                                    placeholder="Enter starting position...&#10;Format:&#10;Whites: kings c1, e1, men e3, e5, f4, g3; blacks: kings a5, men c7, e7, f8, g7."
                                    rows="8"
                                />
                                <div className="button-group">
                                    <button className="btn start-btn" onClick={startSolving}>Start Solving</button>
                                </div>
                            </div>
                        </div>
                    ) : (
                        /* Game started - Status and action buttons */
                        <div className="game-section">
                            <div className="status-section">
                                <h3>Status</h3>
                                <textarea 
                                    className="status-display" 
                                    value={status} 
                                    readOnly
                                    rows="10"
                                />
                            </div>
                            
                            <div className="action-buttons">
                                {!showingSolution ? (
                                    <>
                                        <button 
                                            className="btn rollback-btn" 
                                            onClick={rollbackMove}
                                            disabled={!currentProblem || currentProblem.moves.length === 0}
                                        >
                                            Rollback Move
                                        </button>
                                        <button 
                                            className="btn restart-btn" 
                                            onClick={restartProblem}
                                            disabled={!currentProblem}
                                        >
                                            Restart Problem
                                        </button>
                                        <button 
                                            className="btn check-btn" 
                                            onClick={checkSolution}
                                        >
                                            Check Solution
                                        </button>
                                    </>
                                ) : (
                                    <button 
                                        className="btn ready-btn" 
                                        onClick={handleReadyAfterCopy}
                                    >
                                        I'm Ready (Copy Complete)
                                    </button>
                                )}
                            </div>
                        </div>
                    )}
                </div>
            </div>
        </div>
    )
}

export default App;

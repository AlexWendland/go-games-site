package topconnectfour

const (
	emptyCell     = -1
	winningLength = 4
)

// coord is a (row, col) pair.
type coord struct {
	row, col int
}

// logic holds the in-memory game state and operates independently of the HTTP
// or WebSocket layers.
type logic struct {
	boardSize    int
	numPlayers   int
	board        [][]int // board[row][col] = move number (emptyCell when empty)
	moveNumber   int
	winner       int // player index, or emptyCell when no winner yet
	winningLine  []coord
	geometry     GeometryFunc
	gravity      GravityFunc
	geometryName string
	gravityName  string
}

func newLogic(boardSize, numPlayers int, geometryName, gravityName string) *logic {
	board := make([][]int, boardSize)
	for i := range board {
		board[i] = make([]int, boardSize)
		for j := range board[i] {
			board[i][j] = emptyCell
		}
	}
	return &logic{
		boardSize:    boardSize,
		numPlayers:   numPlayers,
		board:        board,
		moveNumber:   0,
		winner:       emptyCell,
		geometry:     geometryFuncs[geometryName],
		gravity:      gravityFuncs[gravityName],
		geometryName: geometryName,
		gravityName:  gravityName,
	}
}

func (l *logic) currentPlayer() int {
	return l.moveNumber % l.numPlayers
}

func (l *logic) normalise(row, col int) (int, int, bool) {
	r, c := l.geometry(l.boardSize, row, col)
	if r == -1 {
		return -1, -1, false
	}
	return r, c, true
}

// playerAt returns the player who occupies (row, col), or emptyCell if empty.
// The row/col must already be normalised.
func (l *logic) playerAt(row, col int) int {
	v := l.board[row][col]
	if v == emptyCell {
		return emptyCell
	}
	return v % l.numPlayers
}

// availableMoves returns all board positions where a move is currently legal.
func (l *logic) availableMoves() []coord {
	var moves []coord
	for row := 0; row < l.boardSize; row++ {
		for col := 0; col < l.boardSize; col++ {
			if l.gravity(l.board, row, col) {
				moves = append(moves, coord{row, col})
			}
		}
	}
	return moves
}

// gameOver is true when there is a winner or no moves remain.
func (l *logic) gameOver() bool {
	if l.winner != emptyCell {
		return true
	}
	return len(l.availableMoves()) == 0
}

// makeMove places the current player's piece at the normalised (row, col).
// Returns false if the move is illegal.
func (l *logic) makeMove(row, col int) bool {
	if l.gameOver() {
		return false
	}
	r, c, ok := l.normalise(row, col)
	if !ok {
		return false
	}
	if l.board[r][c] != emptyCell {
		return false
	}
	if !l.gravity(l.board, r, c) {
		return false
	}
	l.board[r][c] = l.moveNumber
	l.checkWinner(r, c)
	l.moveNumber++
	return true
}

// checkWinner updates l.winner and l.winningLine after a piece is placed at (row, col).
func (l *logic) checkWinner(row, col int) {
	directions := [][2]int{{1, 0}, {0, 1}, {1, 1}, {1, -1}}
	for _, d := range directions {
		if line := l.checkLine(row, col, d[0], d[1]); line != nil {
			l.winner = l.currentPlayer()
			l.winningLine = line
			return
		}
	}
	l.winner = emptyCell
	l.winningLine = nil
}

// checkLine checks for a winning sequence of length winningLength starting from
// (row, col) in direction (rowDelta, colDelta) and its opposite.
// Returns the winning positions, or nil if none found.
//
// Traversal uses the raw arithmetic progression (row ± k*rowDelta, col ± k*colDelta)
// rather than stepping from already-normalised coordinates. This is necessary for
// orientation-reversing topologies (Möbius, Klein, RP², sphere) where a boundary
// crossing can flip a direction, causing step-from-normalised to follow a different
// geodesic after each crossing.
func (l *logic) checkLine(row, col, rowDelta, colDelta int) []coord {
	sr, sc, ok := l.normalise(row, col)
	if !ok || l.playerAt(sr, sc) != l.currentPlayer() {
		return nil
	}
	player := l.currentPlayer()
	seen := make(map[coord]bool)

	// Collect positions in the backward direction (k = 1, 2, ...).
	backward := make([]coord, 0, winningLength-1)
	for k := 1; k < winningLength; k++ {
		nr, nc, ok := l.normalise(row-k*rowDelta, col-k*colDelta)
		if !ok || l.playerAt(nr, nc) != player {
			break
		}
		c := coord{nr, nc}
		if seen[c] {
			break
		}
		seen[c] = true
		backward = append(backward, c)
	}

	// Build positions: backward reversed + starting cell + forward.
	positions := make([]coord, 0, winningLength*2-1)
	for i := len(backward) - 1; i >= 0; i-- {
		positions = append(positions, backward[i])
	}
	startCoord := coord{sr, sc}
	seen[startCoord] = true
	positions = append(positions, startCoord)

	for k := 1; k < winningLength; k++ {
		nr, nc, ok := l.normalise(row+k*rowDelta, col+k*colDelta)
		if !ok || l.playerAt(nr, nc) != player {
			break
		}
		c := coord{nr, nc}
		if seen[c] {
			break
		}
		seen[c] = true
		positions = append(positions, c)
	}

	if len(positions) >= winningLength {
		return positions
	}
	return nil
}

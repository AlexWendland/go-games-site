package topconnectfour

// GravityFunc reports whether placing a piece at (row, col) is legal given the
// current board state. It assumes the caller has already verified that the
// position is in bounds and unoccupied.
type GravityFunc func(board [][]int, row, col int) bool

// noGravity allows placement anywhere on an empty cell.
func noGravity(board [][]int, row, col int) bool {
	return board[row][col] == emptyCell
}

// bottomGravity requires the cell below (row-1) to be occupied (like classic
// Connect Four where row 0 is the bottom).
func bottomGravity(board [][]int, row, col int) bool {
	if board[row][col] != emptyCell {
		return false
	}
	return checkDirection(board, row, col, -1, 0)
}

// edgeGravity allows placement when any orthogonal edge of the board can be
// reached without passing through an empty cell (pieces must be attached to a
// full edge).
func edgeGravity(board [][]int, row, col int) bool {
	if board[row][col] != emptyCell {
		return false
	}
	return checkDirection(board, row, col, 1, 0) ||
		checkDirection(board, row, col, -1, 0) ||
		checkDirection(board, row, col, 0, 1) ||
		checkDirection(board, row, col, 0, -1)
}

// checkDirection returns true if stepping in (rowDelta, colDelta) from (row,
// col) eventually exits the board without passing through an empty cell.
func checkDirection(board [][]int, row, col, rowDelta, colDelta int) bool {
	boardSize := len(board)
	r, c := row+rowDelta, col+colDelta
	for r >= 0 && r < boardSize && c >= 0 && c < boardSize {
		if board[r][c] == emptyCell {
			return false
		}
		r += rowDelta
		c += colDelta
	}
	return true
}

var gravityFuncs = map[string]GravityFunc{
	"none":   noGravity,
	"bottom": bottomGravity,
	"edge":   edgeGravity,
}

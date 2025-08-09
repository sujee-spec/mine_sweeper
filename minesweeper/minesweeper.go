package minesweeper

import (
	"errors"
)

type Board struct {
	Layout [][]rune
}

func (b *Board) CalculateNeighbourMines(coordinates []int) (int, error) {

	if !b.isClickValid(coordinates) {
		return 0, errors.New("click out of range")
	}

	dir := [][]int{
		{-1, -1}, {-1, 0}, {-1, 1},
		{0, -1}, {0, 1},
		{1, -1}, {1, 0}, {1, 1},
	}
	counter := 0

	for i := range dir {
		x := coordinates[0] + dir[i][0]
		y := coordinates[1] + dir[i][1]
		if x >= 0 && x < len(b.Layout) && y >= 0 && y < len(b.Layout[0]) && b.Layout[x][y] == 'M' {
			counter++
		}
	}

	return counter, nil
}

func (b *Board) isClickValid(coordinates []int) bool {
	rowLength := len(b.Layout)
	colLength := len(b.Layout[0])

	if coordinates[0] < 0 || coordinates[0] > rowLength-1 || coordinates[1] < 0 || coordinates[1] > colLength-1 {
		return false
	}

	return true
}

func NewBoard(input [][]rune) (*Board, error) {
	for _, row := range input {
		for _, v := range row {
			if !(v == 'M' || v == 'E' || v == 'B' || v == 'X' || (v >= '1' && v <= '8')) {
				return nil, errors.New("input is not a valid entry")
			}
		}
	}
	return &Board{Layout: input}, nil
}

func (board *Board) updateBoard(coordinate []int) *Board {
	rowlength := len(board.Layout)
	columnlength := len(board.Layout[0])

	x := coordinate[0]
	y := coordinate[1]

	if board.Layout[x][y] == 'M' {
		board.Layout[x][y] = 'X'
		return board
	}

	numberOfAdjacentMines, _ := board.CalculateNeighbourMines(coordinate)

	if numberOfAdjacentMines > 0 {

		board.Layout[x][y] = '0' + rune(numberOfAdjacentMines)
	}

	if numberOfAdjacentMines == 0 {
		board.Layout[x][y] = 'B'

		clicks := [][]int{
			{x - 1, y - 1}, {x - 1, y + 0}, {x - 1, y + 1},
			{x + 0, y - 1}, {x + 0, y + 1},
			{x + 1, y - 1}, {x + 1, y + 0}, {x + 1, y + 1},
		}

		for i := range clicks {
			a := clicks[i][0]
			b := clicks[i][1]
			if a >= 0 && a < rowlength && b >= 0 && b < columnlength && board.Layout[a][b] == 'E' {
				clickArray := []int{a, b}
				board.updateBoard(clickArray)
			}
		}
	}

	return board

}

package minesweeper

import (
	"errors"
)

type Board struct {
	Layout [][]rune
}

func (b *Board) CalculateNeighbourMines(coordinates []int) (int, error) {
	rowLength := len(b.Layout)
	colLength := len(b.Layout[0])

	if coordinates[0] < 0 || coordinates[0] > rowLength-1 || coordinates[1] < 0 || coordinates[1] > colLength-1 {
		return 0, errors.New("click coordinates cannot be outside the board")
	}

	return 0, nil

}

func NewBoard(input [][]rune) (*Board, error) {
	for _, row := range input {
		for _, v := range row {
			if !(v == 'M' || v == 'E' || v == 'B' || v == 'X' || (v >= 0 && v <= 8)) {
				return nil, errors.New("input is not a valid entry")
			}
		}
	}
	return &Board{Layout: input}, nil
}

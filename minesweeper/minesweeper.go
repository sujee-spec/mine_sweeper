package minesweeper

import (
	"errors"
)

type Board struct {
	Layout [][]rune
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

package minesweeper

import (
	"testing"
)

func TestTestCreationOfBoardPositiveTest(t *testing.T) {

	input := [][]rune{
		{'E', 'E', 'E', 'E', 'E'},
		{'E', 'E', 'M', 'E', 'E'},
		{'E', 'E', 'E', 'E', 'E'},
		{'E', 'E', 'E', 'E', 'E'},
	}

	_, err := NewBoard(input)

	if err != nil {
		t.Errorf("board should be created with valid input")
	}

}

func TestTestCreationOfBoardNegativeTest(t *testing.T) {

	input := [][]rune{
		{'E', 'E', 10, 'E', 'E'},
		{'E', 'E', 'M', 'E', 'E'},
		{'E', 'E', 'E', 'E', 'E'},
		{'E', 'E', 'E', 'E', 'E'},
	}

	_, err := NewBoard(input)

	if err == nil {
		t.Errorf("board should not be created with invalid input 10")
	}

}

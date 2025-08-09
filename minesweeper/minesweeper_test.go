package minesweeper

import (
	"reflect"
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

func TestValidateClickIsWithinBoardRange(t *testing.T) {
	input := [][]rune{
		{'E', 'E', 'E', 'E', 'E'},
		{'E', 'E', 'M', 'E', 'E'},
		{'E', 'E', 'E', 'E', 'E'},
		{'E', 'E', 'E', 'E', 'E'},
	}

	board, _ := NewBoard(input)

	coordinates := []int{1, 1}

	check := board.isClickValid(coordinates)

	if !check {
		t.Errorf("error should be nil for a valid click inside the board")
	}

}

func TestValidateClickIsOutsideBoardRangeNegativeXCoordinate(t *testing.T) {
	input := [][]rune{
		{'E', 'E', 'E', 'E', 'E'},
		{'E', 'E', 'M', 'E', 'E'},
		{'E', 'E', 'E', 'E', 'E'},
		{'E', 'E', 'E', 'E', 'E'},
	}

	board, _ := NewBoard(input)

	coordinates := []int{-1, 1}

	check := board.isClickValid(coordinates)

	if check {
		t.Errorf("the click %v is outside the board range", coordinates)
	}

}

func TestValidateClickIsOutsideBoardRangeNegativeYCoordinate(t *testing.T) {
	input := [][]rune{
		{'E', 'E', 'E', 'E', 'E'},
		{'E', 'E', 'M', 'E', 'E'},
		{'E', 'E', 'E', 'E', 'E'},
		{'E', 'E', 'E', 'E', 'E'},
	}

	board, _ := NewBoard(input)

	coordinates := []int{1, -1}

	click := board.isClickValid(coordinates)

	if click {
		t.Errorf("the click %v is outside the board range", coordinates)
	}

}

func TestClickShouldNotBeAllowedWithBothClickCoordinatesNegative(t *testing.T) {
	input := [][]rune{
		{'E', 'E', 'E', 'E', 'E'},
		{'E', 'E', 'M', 'E', 'E'},
		{'E', 'E', 'E', 'E', 'E'},
		{'E', 'E', 'E', 'E', 'E'},
	}

	board, _ := NewBoard(input)

	coordinates := []int{1, 1}

	check := board.isClickValid(coordinates)

	if !check {
		t.Errorf("the click %v should be valid on the board", coordinates)
	}

}

func TestCheckNumberOfNeighbourMines(t *testing.T) {
	input := [][]rune{
		{'E', 'E', 'E', 'E', 'E'},
		{'M', 'E', 'E', 'E', 'E'},
		{'M', 'M', 'E', 'E', 'E'},
		{'E', 'E', 'E', 'E', 'E'},
	}

	board, _ := NewBoard(input)

	coordinates := []int{1, 0}

	mines, err := board.CalculateNeighbourMines(coordinates)

	if mines != 2 {
		t.Errorf("there should be 2 neighbouring mines")
	}

	if err != nil {
		t.Errorf("there should be 2 mines with click %v", coordinates)
	}

}

func TestCheckBoardStateAfterClick(t *testing.T) {
	input := [][]rune{
		{'E', 'E', 'E', 'E', 'E'},
		{'E', 'E', 'M', 'E', 'E'},
		{'E', 'E', 'E', 'E', 'E'},
		{'E', 'E', 'E', 'E', 'E'},
	}

	board, _ := NewBoard(input)

	coordinates := []int{3, 0}

	actualUpdatedBoard := board.updateBoard(coordinates)

	expectedInput := [][]rune{
		{'B', '1', 'E', '1', 'B'},
		{'B', '1', 'M', '1', 'B'},
		{'B', '1', '1', '1', 'B'},
		{'B', 'B', 'B', 'B', 'B'},
	}

	expectedBoard, _ := NewBoard(expectedInput)

	if !reflect.DeepEqual(actualUpdatedBoard.Layout, expectedBoard.Layout) {
		t.Errorf("expect board %v and actual board %v should be equal", expectedBoard, actualUpdatedBoard)
	}

}

func TestCheckBoardStateAfterClickOnMine(t *testing.T) {
	input := [][]rune{
		{'B', '1', 'E', '1', 'B'},
		{'B', '1', 'M', '1', 'B'},
		{'B', '1', '1', '1', 'B'},
		{'B', 'B', 'B', 'B', 'B'},
	}

	board, _ := NewBoard(input)

	coordinates := []int{1, 2}

	actualUpdatedBoard := board.updateBoard(coordinates)

	expectedInput := [][]rune{
		{'B', '1', 'E', '1', 'B'},
		{'B', '1', 'X', '1', 'B'},
		{'B', '1', '1', '1', 'B'},
		{'B', 'B', 'B', 'B', 'B'},
	}

	expectedBoard, _ := NewBoard(expectedInput)

	if !reflect.DeepEqual(actualUpdatedBoard.Layout, expectedBoard.Layout) {
		t.Errorf("expect board %v and actual board %v should be equal", expectedBoard, actualUpdatedBoard)
	}

}

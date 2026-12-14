package model

type CardCellState string

const (
	CardCellStateBingo  CardCellState = "bingo"
	CardCellStateReach  CardCellState = "reach"
	CardCellStateOpen   CardCellState = "open"
	CardCellStateClosed CardCellState = "closed"
)

type CellIndex uint8

type CardCell struct {
	Index     CellIndex
	Number    *BallNumber
	CellState CardCellState
}

const (
	CardCellCount = 25
	FreeCellIndex = 12
)

func (card *Card) Cell(index CellIndex) (CardCell, bool) {
	if int(index) >= len(card.Cells) {
		return CardCell{}, false
	}
	return card.Cells[index], true
}

func (card *Card) IsOpenLike(index CellIndex) bool {
	cell, ok := card.Cell(index)
	if !ok {
		return false
	}
	return cell.CellState == CardCellStateOpen || cell.CellState == CardCellStateBingo
}

func (card *Card) OpenNumber(number BallNumber) []CellIndex {
	opened := make([]CellIndex, 0)
	for i := range card.Cells {
		cell := &card.Cells[i]
		if cell.Number == nil || *cell.Number != number {
			continue
		}
		if cell.CellState == CardCellStateOpen || cell.CellState == CardCellStateBingo {
			continue
		}
		cell.CellState = CardCellStateOpen
		opened = append(opened, cell.Index)
	}
	return opened
}

func (card *Card) MarkBingoLines(lines []LineIndex) {
	for _, line := range lines {
		indices, ok := LineCells(line)
		if !ok {
			continue
		}
		for _, index := range indices {
			card.Cells[index].CellState = CardCellStateBingo
		}
	}
}

func (card *Card) MarkReachLines(lines []LineIndex) {
	for _, line := range lines {
		index, ok := card.LastMissingCellIndex(line)
		if !ok {
			continue
		}
		if card.Cells[index].CellState == CardCellStateClosed {
			card.Cells[index].CellState = CardCellStateReach
		}
	}
}

func isOpenLikeState(state CardCellState) bool {
	return state == CardCellStateOpen || state == CardCellStateBingo
}

func numberInColumn(index CellIndex, number BallNumber) bool {
	column := index / 5
	min := BallNumber(column*15 + 1)
	max := BallNumber((column + 1) * 15)
	return number >= min && number <= max
}

package model

import (
	"math/rand"
	"strconv"

	"github.com/google/uuid"
)

type CardID uuid.UUID

type CardNumber string

type Card struct {
	CardID      CardID
	CardNumber  CardNumber
	OwnerUserID UserID
	Cells       [25]CardCell
}

type CardChanges struct {
	OpenedCellIndices []CellIndex
	NewReachLines     []LineIndex
	NewBingoLines     []LineIndex
}

type ParticipantCardUpdate struct {
	UserID       UserID
	Card         Card
	CardChanges  CardChanges
	ChangedCells []CardCell
}

func (number CardNumber) Valid() bool {
	if len(number) != 36 {
		return false
	}
	for _, r := range number {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func (room *Room) CardByUserID(userID UserID) (Card, bool) {
	for _, card := range room.Cards {
		if card.OwnerUserID == userID {
			return card, true
		}
	}
	return Card{}, false
}

func NewCard(cardID CardID, cardNumber CardNumber, owner UserID, numbers [24]BallNumber) (Card, error) {
	if !cardNumber.Valid() {
		return Card{}, ErrInvalidCard
	}

	var cells [CardCellCount]CardCell
	numberIndex := 0
	seenByColumn := [5]map[BallNumber]struct{}{}
	for i := range seenByColumn {
		seenByColumn[i] = map[BallNumber]struct{}{}
	}

	for i := range cells {
		index := CellIndex(i)
		if index == FreeCellIndex {
			cells[i] = CardCell{
				Index:     index,
				Number:    nil,
				CellState: CardCellStateOpen,
			}
			continue
		}

		number := numbers[numberIndex]
		numberIndex++
		if !number.Valid() || !numberInColumn(index, number) {
			return Card{}, ErrInvalidCard
		}
		column := int(index) / 5
		if _, ok := seenByColumn[column][number]; ok {
			return Card{}, ErrInvalidCard
		}
		seenByColumn[column][number] = struct{}{}
		cells[i] = CardCell{
			Index:     index,
			Number:    &number,
			CellState: CardCellStateClosed,
		}
	}

	return Card{
		CardID:      cardID,
		CardNumber:  cardNumber,
		OwnerUserID: owner,
		Cells:       cells,
	}, nil
}

func random36Digits() string {
	result := ""
	for i := 0; i < 36; i++ {
		result += strconv.Itoa(rand.Intn(10))
	}
	return result
}

func shuffleBalls(s []BallNumber) {
	rand.Shuffle(len(s), func(i, j int) { s[i], s[j] = s[j], s[i] })
}

func MakeRandomCard(owner UserID) (Card, error) {
	cardNumber := random36Digits()
	numbers := make([]BallNumber, 0, 24)
	for i := 0; i < 5; i++ {
		useNumbers := []BallNumber{}
		for j := 15 * i; j < 15*(i+1); j++ {
			useNumbers = append(useNumbers, BallNumber(j+1))
		}
		shuffleBalls(useNumbers)
		if i == 2 {
			for _, ball := range useNumbers[:4] {
				numbers = append(numbers, ball)
			}
		} else {
			for _, ball := range useNumbers[:5] {
				numbers = append(numbers, ball)
			}
		}
	}
	cardID, err := uuid.NewV7()
	if err != nil {
		return Card{}, err
	}

	return NewCard(CardID(cardID), CardNumber(cardNumber), owner, [24]BallNumber(numbers))
}

func (card *Card) NewBingoLines(records []BingoRecord) []LineIndex {
	lines := make([]LineIndex, 0)
	for _, line := range AllBingoLines() {
		if hasBingoRecord(records, card.OwnerUserID, line) {
			continue
		}
		if card.lineIsBingo(line) {
			lines = append(lines, line)
		}
	}
	return lines
}

func (card *Card) ReachLines(records []BingoRecord) []LineIndex {
	lines := make([]LineIndex, 0)
	for _, line := range AllBingoLines() {
		if hasBingoRecord(records, card.OwnerUserID, line) {
			continue
		}
		if card.lineIsReach(line) {
			lines = append(lines, line)
		}
	}
	return lines
}

func (card *Card) LastMissingCellIndex(line LineIndex) (CellIndex, bool) {
	indices, ok := LineCells(line)
	if !ok {
		return 0, false
	}

	var missing CellIndex
	missingCount := 0
	for _, index := range indices {
		if card.IsOpenLike(index) {
			continue
		}
		missing = index
		missingCount++
	}
	return missing, missingCount == 1
}

func (card *Card) NewlyOpenedCells(before Card) []CellIndex {
	opened := make([]CellIndex, 0)
	for i, cell := range card.Cells {
		beforeCell := before.Cells[i]
		if isOpenLikeState(beforeCell.CellState) {
			continue
		}
		if isOpenLikeState(cell.CellState) {
			opened = append(opened, cell.Index)
		}
	}
	return opened
}

func (card *Card) lineIsBingo(line LineIndex) bool {
	indices, ok := LineCells(line)
	if !ok {
		return false
	}
	for _, index := range indices {
		if !card.IsOpenLike(index) {
			return false
		}
	}
	return true
}

func (card *Card) lineIsReach(line LineIndex) bool {
	_, ok := card.LastMissingCellIndex(line)
	return ok
}

func hasBingoRecord(records []BingoRecord, userID UserID, line LineIndex) bool {
	for _, record := range records {
		if record.UserID == userID && record.Line == line {
			return true
		}
	}
	return false
}

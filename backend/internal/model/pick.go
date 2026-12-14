package model

import (
	"time"
)

type RoomPickState string

const (
	RoomPickStateIdle      RoomPickState = "idle"
	RoomPickStatePicking   RoomPickState = "picking"
	RoomPickStateExhausted RoomPickState = "exhausted"
)

type PickFinishedResult struct {
	Room               *Room
	PickedBall         BallNumber
	ParticipantUpdates []ParticipantCardUpdate
	NewBingoRecords    []BingoRecord
	NewReachRecords    []ReachRecord
	AllPicked          bool
}

type RecordIDGenerator func() (RecordID, error)

// TODO あとで消して別々にチェックして別のエラーを返すようにする
func (room *Room) CanFinishPick(userID UserID) bool {
	return room.State == RoomStatePlaying && room.IsAdmin(userID) && room.PickState == RoomPickStatePicking
}

func (room *Room) DrawableNumbers() []BallNumber {
	return DrawableNumbers(room.PickedBalls)
}

func (room *Room) HasDrawableBalls() bool {
	return len(room.DrawableNumbers()) > 0
}

func (room *Room) AllPicked() bool {
	return len(room.DrawableNumbers()) == 0
}

func (room *Room) StartPick(actor UserID) error {
	if !room.IsAdmin(actor) {
		return ErrRoomForbidden
	}
	if room.State == RoomStatePlaying && room.PickState == RoomPickStatePicking {
		return nil
	}
	if room.State != RoomStatePlaying || room.PickState != RoomPickStateIdle {
		return ErrRoomPickNotStartable
	}
	if !room.HasDrawableBalls() {
		room.PickState = RoomPickStateExhausted
		return ErrNoDrawableBalls
	}
	room.PickState = RoomPickStatePicking
	return nil
}

func (room *Room) CancelPick(actor UserID) error {
	if !room.IsAdmin(actor) {
		return ErrRoomForbidden
	}
	if room.State != RoomStatePlaying || room.PickState != RoomPickStatePicking {
		return ErrRoomPickNotCancelable
	}
	room.PickState = RoomPickStateIdle
	return nil
}

func (room *Room) FinishPick(actor UserID, picked BallNumber, nextRecordID RecordIDGenerator, now time.Time) (PickFinishedResult, error) {
	if !room.IsAdmin(actor) {
		return PickFinishedResult{}, ErrRoomForbidden
	}
	if room.State != RoomStatePlaying || room.PickState != RoomPickStatePicking {
		return PickFinishedResult{}, ErrRoomPickNotFinishable
	}
	if !picked.Valid() {
		return PickFinishedResult{}, ErrInvalidBallNumber
	}
	if ballPicked(room.PickedBalls, picked) {
		return PickFinishedResult{}, ErrBallAlreadyPicked
	}
	if nextRecordID == nil {
		return PickFinishedResult{}, ErrRecordIDRequired
	}

	cards := append([]Card(nil), room.Cards...)
	pickedBalls := append(append([]BallNumber(nil), room.PickedBalls...), picked)
	bingoRecords := append([]BingoRecord(nil), room.BingoRecords...)
	reachRecords := append([]ReachRecord(nil), room.ReachRecords...)
	participantUpdates := make([]ParticipantCardUpdate, 0, len(cards))

	for i := range cards {
		before := cards[i]
		beforeReachLines := before.ReachLines(bingoRecords)

		cards[i].OpenNumber(picked)
		newBingoLines := cards[i].NewBingoLines(bingoRecords)
		for _, line := range newBingoLines {
			recordID, err := nextRecordID()
			if err != nil {
				return PickFinishedResult{}, err
			}
			record := BingoRecord{
				RecordID:  recordID,
				PickBall:  picked,
				UserID:    cards[i].OwnerUserID,
				Line:      line,
				Order:     BingoOrder(len(bingoRecords) + 1),
				CreatedAt: now,
			}
			bingoRecords = append(bingoRecords, record)
		}
		cards[i].MarkBingoLines(newBingoLines)

		reachLines := cards[i].ReachLines(bingoRecords)
		newReachLines := lineDifference(reachLines, beforeReachLines)
		if len(newReachLines) > 0 && !hasReachRecord(reachRecords, cards[i].OwnerUserID) {
			recordID, err := nextRecordID()
			if err != nil {
				return PickFinishedResult{}, err
			}
			lastCellIndex, _ := cards[i].LastMissingCellIndex(newReachLines[0])
			record := ReachRecord{
				RecordID:      recordID,
				PickBall:      picked,
				UserID:        cards[i].OwnerUserID,
				Line:          newReachLines[0],
				LastCellIndex: lastCellIndex,
				CreatedAt:     now,
			}
			reachRecords = append(reachRecords, record)
		}
		cards[i].MarkReachLines(reachLines)

		var changedCells []CardCell
		for index, cell := range cards[i].Cells {
			if cell.CellState != before.Cells[index].CellState {
				changedCells = append(changedCells, cell)
			}
		}
		participantUpdates = append(participantUpdates, ParticipantCardUpdate{
			UserID:       cards[i].OwnerUserID,
			Card:         cards[i],
			ChangedCells: changedCells,
			CardChanges: CardChanges{
				OpenedCellIndices: cards[i].NewlyOpenedCells(before),
				NewReachLines:     newReachLines,
				NewBingoLines:     newBingoLines,
			},
		})
	}

	newBingoRecords := bingoRecords[len(room.BingoRecords):]
	newReachRecords := reachRecords[len(room.ReachRecords):]
	room.Cards = cards
	room.PickedBalls = pickedBalls
	room.BingoRecords = bingoRecords
	room.ReachRecords = reachRecords
	if len(DrawableNumbers(pickedBalls)) == 0 {
		room.PickState = RoomPickStateExhausted
	} else {
		room.PickState = RoomPickStateIdle
	}

	return PickFinishedResult{
		Room:               room,
		PickedBall:         picked,
		ParticipantUpdates: participantUpdates,
		NewBingoRecords:    newBingoRecords,
		NewReachRecords:    newReachRecords,
		AllPicked:          room.AllPicked(),
	}, nil
}

func ballPicked(pickedBalls []BallNumber, number BallNumber) bool {
	for _, picked := range pickedBalls {
		if picked == number {
			return true
		}
	}
	return false
}

func hasReachRecord(records []ReachRecord, userID UserID) bool {
	for _, record := range records {
		if record.UserID == userID {
			return true
		}
	}
	return false
}

func lineDifference(lines []LineIndex, existing []LineIndex) []LineIndex {
	existingSet := make(map[LineIndex]struct{}, len(existing))
	for _, line := range existing {
		existingSet[line] = struct{}{}
	}
	result := make([]LineIndex, 0, len(lines))
	for _, line := range lines {
		if _, ok := existingSet[line]; !ok {
			result = append(result, line)
		}
	}
	return result
}

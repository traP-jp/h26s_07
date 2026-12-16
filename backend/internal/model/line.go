package model

type LineIndex uint8

const (
	BingoLineCount = 12
)

var bingoLineCellIndices = [BingoLineCount][5]CellIndex{
	{0, 1, 2, 3, 4},
	{5, 6, 7, 8, 9},
	{10, 11, 12, 13, 14},
	{15, 16, 17, 18, 19},
	{20, 21, 22, 23, 24},
	{0, 5, 10, 15, 20},
	{1, 6, 11, 16, 21},
	{2, 7, 12, 17, 22},
	{3, 8, 13, 18, 23},
	{4, 9, 14, 19, 24},
	{0, 6, 12, 18, 24},
	{4, 8, 12, 16, 20},
}

func AllBingoLines() []LineIndex {
	lines := make([]LineIndex, 0, BingoLineCount)
	for line := LineIndex(0); int(line) < BingoLineCount; line++ {
		lines = append(lines, line)
	}
	return lines
}

func (line LineIndex) Valid() bool {
	return int(line) < BingoLineCount
}

func LineCells(line LineIndex) ([5]CellIndex, bool) {
	if !line.Valid() {
		return [5]CellIndex{}, false
	}
	return bingoLineCellIndices[line], true
}

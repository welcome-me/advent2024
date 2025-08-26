package main

type gridRow int

type gridCol int

type gridPoint struct {
	Col gridCol
	Row gridRow
}

func (p gridPoint) movePoint(changeX, changeY int) gridPoint {
	return gridPoint{Col: p.Col + gridCol(changeX), Row: p.Row + gridRow(changeY)}
}

func (p gridPoint) inBounds(g igrid) bool {
	cols, rows := g.ColCount(), g.RowCount()
	if p.Col < 0 || int(p.Col) >= cols {
		return false
	} else if p.Row < 0 || int(p.Row) >= rows {
		return false
	}
	return true
}

type igrid interface {
	ColCount() int
	RowCount() int
}

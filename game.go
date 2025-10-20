package main

type Game struct {
	Grid       [][]int
	Rows       int
	Cols       int
	PlayerTurn int
	Players    [2]string
	Winner     int
	Draw       bool
}

func NewGame(rows, cols int, p1, p2 string) *Game {
	grid := make([][]int, rows)
	for i := range grid {
		grid[i] = make([]int, cols)
	}
	return &Game{
		Grid:       grid,
		Rows:       rows,
		Cols:       cols,
		PlayerTurn: 1,
		Players:    [2]string{p1, p2},
	}
}

func (g *Game) Play(col int) bool {
	for i := g.Rows - 1; i >= 0; i-- {
		if g.Grid[i][col] == 0 {
			g.Grid[i][col] = g.PlayerTurn
			g.checkWin()
			g.checkDraw()
			if g.Winner == 0 && !g.Draw {
				g.PlayerTurn = 3 - g.PlayerTurn
			}
			return true
		}
	}
	return false
}

func (g *Game) checkWin() {
	p := g.PlayerTurn
	for r := 0; r < g.Rows; r++ {
		for c := 0; c < g.Cols; c++ {
			if g.checkDir(r, c, 0, 1, p) || g.checkDir(r, c, 1, 0, p) ||
				g.checkDir(r, c, 1, 1, p) || g.checkDir(r, c, 1, -1, p) {
				g.Winner = p
				return
			}
		}
	}
}

func (g *Game) checkDir(r, c, dr, dc, p int) bool {
	for i := 0; i < 4; i++ {
		nr := r + i*dr
		nc := c + i*dc
		if nr < 0 || nr >= g.Rows || nc < 0 || nc >= g.Cols || g.Grid[nr][nc] != p {
			return false
		}
	}
	return true
}

func (g *Game) checkDraw() {
	for _, row := range g.Grid {
		for _, cell := range row {
			if cell == 0 {
				return
			}
		}
	}
	g.Draw = true
}

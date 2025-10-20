package main

import (
	"html/template"
	"net/http"
	"sync"
)

type GameData struct {
	Board   [][]string
	Player  string
	Message string
}

var (
	game   GameData
	mutex  sync.Mutex
	width  = 7
	height = 6
)

func main() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	http.HandleFunc("/", showGame)
	http.HandleFunc("/play", playMove)
	http.HandleFunc("/reset", resetGame)

	resetGame(nil, nil)
	http.ListenAndServe(":8080", nil)
}

func showGame(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("templates/game.html"))
	mutex.Lock()
	defer mutex.Unlock()
	tmpl.Execute(w, game)
}

func playMove(w http.ResponseWriter, r *http.Request) {
	mutex.Lock()
	defer mutex.Unlock()

	if game.Message != "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	r.ParseForm()
	col := r.FormValue("col")
	c := atoi(col)

	if c < 0 || c >= width {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	for row := height - 1; row >= 0; row-- {
		if game.Board[row][c] == "" {
			game.Board[row][c] = game.Player
			if checkWin(row, c, game.Player) {
				game.Message = "Le joueur " + translateColor(game.Player) + " a gagné !"
			} else {
				game.Player = switchPlayer(game.Player)
			}
			break
		}
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func resetGame(w http.ResponseWriter, r *http.Request) {
	mutex.Lock()
	defer mutex.Unlock()

	board := make([][]string, height)
	for i := range board {
		board[i] = make([]string, width)
	}

	game = GameData{
		Board:   board,
		Player:  "red",
		Message: "",
	}

	if w != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func switchPlayer(p string) string {
	if p == "red" {
		return "yellow"
	}
	return "red"
}

func translateColor(c string) string {
	if c == "red" {
		return "rouge"
	}
	return "jaune"
}

func atoi(s string) int {
	n := 0
	for _, r := range s {
		n = n*10 + int(r-'0')
	}
	return n
}

func checkWin(row, col int, player string) bool {
	directions := [][]int{
		{0, 1}, {1, 0}, {1, 1}, {1, -1},
	}

	for _, d := range directions {
		count := 1
		count += countDirection(row, col, d[0], d[1], player)
		count += countDirection(row, col, -d[0], -d[1], player)
		if count >= 4 {
			return true
		}
	}
	return false
}

func countDirection(row, col, dr, dc int, player string) int {
	count := 0
	for {
		row += dr
		col += dc
		if row < 0 || row >= height || col < 0 || col >= width {
			break
		}
		if game.Board[row][col] != player {
			break
		}
		count++
	}
	return count
}

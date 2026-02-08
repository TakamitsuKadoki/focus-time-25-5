package main

import (
	"fmt"
	"log"
	"net/http"

	"focus-timer/handlers"
	"focus-timer/timer"
)

func main() {
	t := timer.New()
	h := handlers.New(t)

	http.HandleFunc("/", h.Index)
	http.HandleFunc("/timer/mode", h.SetMode)
	http.HandleFunc("/timer/start", h.Start)
	http.HandleFunc("/timer/pause", h.Pause)
	http.HandleFunc("/timer/reset", h.Reset)
	http.HandleFunc("/timer/events", h.Events)
	http.HandleFunc("/timer/component", h.TimerComponent)

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	addr := ":8080"
	fmt.Printf("集中タイマーを起動しました: http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

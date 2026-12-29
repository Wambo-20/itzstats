package main

import "time"

var events []string

func event(msg string) {
	events = append(events, time.Now().Format("15:04:05")+"  "+msg)
	if len(events) > 80 {
		events = events[1:]
	}
}

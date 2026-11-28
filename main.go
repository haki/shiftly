package main

import (
	"fmt"
	"time"

	"github.com/haki/shiftly/winapi"
)

func main() {
	var last winapi.Window

	for {
		time.Sleep(2 * time.Second)

		w, err := winapi.ActiveWindow()

		if err != nil {
			fmt.Println("ActiveWindow error:", err)
			continue
		}

		if w == last {
			continue
		}

		now := time.Now().Format("15:04:05")
		fmt.Printf("%s %-15s %s\n", now, w.Exe, w.Title)
		last = w
	}
}

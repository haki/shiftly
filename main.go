package main

import (
	"fmt"
	"time"

	"github.com/haki/shiftly/winapi"
)

func main() {
	var last string

	for {
		time.Sleep(2 * time.Second)

		title, err := winapi.GetActiveWindowTitle()

		if err != nil {
			fmt.Println("GetActiveWindowTitle error:", err)
			continue
		}

		if title == last {
			continue
		}

		now := time.Now().Format("15:04:05")
		fmt.Println("%s %s", now, title)
		last = title
	}
}

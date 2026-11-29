package main

import (
	"fmt"
	"log"
	"time"

	"github.com/haki/shiftly/internal/activity"
	"github.com/haki/shiftly/internal/store"
	"github.com/haki/shiftly/winapi"
)

const sampleInterval = 15 * time.Second

func main() {
	dir, err := store.DefaultDir()
	if err != nil {
		log.Fatalf("data folder: %v", err)
	}

	st := store.New(dir)
	fmt.Println("Saving to", dir)

	for {
		time.Sleep(sampleInterval)

		w, err := winapi.ActiveWindow()

		if err != nil {
			fmt.Println("ActiveWindow error:", err)
			continue
		}

		idleTime, err := winapi.IdleTime()

		if err != nil {
			fmt.Println("IdleTime error:", err)
			continue
		}

		s := activity.Sample{
			Time:  time.Now(),
			Exe:   w.Exe,
			Title: w.Title,
			Idle:  idleTime,
		}

		if err := st.Append(s); err != nil {
			fmt.Println("Append error:", err)
		}

		fmt.Printf("%s %-15s idle %-6v %s\n", s.Time.Format("15:04:05"), s.Exe, s.Idle.Round(time.Second), s.Title)

	}
}

// Package activity holds what shiftly records about the user's time.
package activity

import "time"

// Sample is what the user was doing at one moment
type Sample struct {
	Time  time.Time `json:"time"`
	Exe   string    `json:"exe"`
	Title string    `json:"title"`
	// Idle is the time since the last key press or mouse move
	Idle time.Duration `json:"idle_ns"`
}

// Package store saves samples as JSON lines, one file per day.
package store

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/haki/shiftly/internal/activity"
)

// Store reads and writes sample files in one folder
type Store struct {
	dir string
}

// New returns a Store that keeps its files in dir
func New(dir string) *Store {
	return &Store{dir: dir}
}

// DefaultDir returns the folder shiftly uses for its data, like %AppData%\shiftly.
func DefaultDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, "shiftly"), nil
}

func (st *Store) path(day time.Time) string {
	return filepath.Join(st.dir, day.Format("2006-01-02")+".jsonl")
}

// Append adds s to the file for its day.
func (st *Store) Append(s activity.Sample) error {
	err := os.MkdirAll(st.dir, 0o775)

	if err != nil {
		return fmt.Errorf("create data folder: %w", err)
	}

	// Opening the file for each sample keeps it simple, and nothing is lost if the program stops.
	f, err := os.OpenFile(st.path(s.Time), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)

	if err != nil {
		return fmt.Errorf("open data file: %w", err)
	}

	err = json.NewEncoder(f).Encode(s)

	// Close can report a failed write, so its error is returned.
	if err := f.Close(); err != nil {
		return fmt.Errorf("close data file: %w", err)
	}

	if err != nil {
		return fmt.Errorf("encode sample: %w", err)
	}

	return nil
}

// Day returns the samples saved for day, oldest first.
// It returns no samples and no error if nothing was saved that day.
func (st *Store) Day(day time.Time) ([]activity.Sample, error) {
	f, err := os.Open(st.path(day))

	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("open data file: %w", err)
	}

	defer f.Close()

	scanner := bufio.NewScanner(f)

	var samples []activity.Sample

	for scanner.Scan() {
		var s activity.Sample
		if err := json.Unmarshal(scanner.Bytes(), &s); err != nil {
			// Skip a broken line, e.g. from a crash while writing, so it doesn't hide the whole day.
			continue
		}

		samples = append(samples, s)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read data file: %w", err)
	}

	return samples, nil
}

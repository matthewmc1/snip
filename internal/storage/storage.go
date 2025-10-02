package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Entry struct {
	Category  string    `json:"category"`
	Text      string    `json:"text"`
	Timestamp time.Time `json:"timestamp"`
	Author    string    `json:"author,omitempty"`
}

type WeekData struct {
	Week      string    `json:"week"`
	Year      int       `json:"year"`
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
	Entries   []Entry   `json:"entries"`
	Exported  bool      `json:"exported"`
}

type Store struct {
	dataDir     string
	archiveDir  string
	exportsDir  string
}

func NewStore() *Store {
	dataDir := viper.GetString("data_dir")
	archiveDir := filepath.Join(dataDir, "archive")
	exportsDir := filepath.Join(dataDir, "exports")
	os.MkdirAll(dataDir, 0755)
	os.MkdirAll(archiveDir, 0755)
	os.MkdirAll(exportsDir, 0755)
	return &Store{
		dataDir:    dataDir,
		archiveDir: archiveDir,
		exportsDir: exportsDir,
	}
}

// getWeekBounds returns the start (Sunday) and end (Saturday) of the week for a given date
func getWeekBounds(t time.Time) (time.Time, time.Time) {
	// Find the most recent Sunday
	weekday := int(t.Weekday())
	daysFromSunday := weekday

	startOfWeek := t.AddDate(0, 0, -daysFromSunday)
	startOfWeek = time.Date(startOfWeek.Year(), startOfWeek.Month(), startOfWeek.Day(), 0, 0, 0, 0, t.Location())

	endOfWeek := startOfWeek.AddDate(0, 0, 6)
	endOfWeek = time.Date(endOfWeek.Year(), endOfWeek.Month(), endOfWeek.Day(), 23, 59, 59, 0, t.Location())

	return startOfWeek, endOfWeek
}

// getWeekNumber returns the week number for Sunday-Saturday weeks
func getWeekNumber(t time.Time) int {
	start, _ := getWeekBounds(t)
	dayOfYear := start.YearDay()
	weekNum := (dayOfYear-1)/7 + 1
	return weekNum
}

func (s *Store) getCurrentWeekFile() string {
	start, _ := getWeekBounds(time.Now())
	weekNum := getWeekNumber(time.Now())
	filename := fmt.Sprintf("%d-W%02d.json", start.Year(), weekNum)
	return filepath.Join(s.dataDir, filename)
}

func (s *Store) AddEntry(category, text string) error {
	weekData, err := s.GetCurrentWeek()
	if err != nil {
		start, end := getWeekBounds(time.Now())
		weekNum := getWeekNumber(time.Now())
		weekData = &WeekData{
			Year:      start.Year(),
			Week:      fmt.Sprintf("W%02d", weekNum),
			StartDate: start,
			EndDate:   end,
			Entries:   []Entry{},
			Exported:  false,
		}
	}

	entry := Entry{
		Category:  category,
		Text:      text,
		Timestamp: time.Now(),
		Author:    os.Getenv("USER"),
	}

	weekData.Entries = append(weekData.Entries, entry)
	return s.saveWeek(weekData)
}

func (s *Store) GetCurrentWeek() (*WeekData, error) {
	file := s.getCurrentWeekFile()
	data, err := os.ReadFile(file)
	if err != nil {
		if os.IsNotExist(err) {
			start, end := getWeekBounds(time.Now())
			weekNum := getWeekNumber(time.Now())
			return &WeekData{
				Year:      start.Year(),
				Week:      fmt.Sprintf("W%02d", weekNum),
				StartDate: start,
				EndDate:   end,
				Entries:   []Entry{},
				Exported:  false,
			}, nil
		}
		return nil, err
	}

	var weekData WeekData
	if err := json.Unmarshal(data, &weekData); err != nil {
		return nil, err
	}

	return &weekData, nil
}

func (s *Store) UpdateEntry(index int, entry Entry) error {
	weekData, err := s.GetCurrentWeek()
	if err != nil {
		return err
	}

	if index < 0 || index >= len(weekData.Entries) {
		return fmt.Errorf("invalid entry index")
	}

	weekData.Entries[index] = entry
	return s.saveWeek(weekData)
}

func (s *Store) DeleteEntry(index int) error {
	weekData, err := s.GetCurrentWeek()
	if err != nil {
		return err
	}

	if index < 0 || index >= len(weekData.Entries) {
		return fmt.Errorf("invalid entry index")
	}

	weekData.Entries = append(weekData.Entries[:index], weekData.Entries[index+1:]...)
	return s.saveWeek(weekData)
}

func (s *Store) saveWeek(weekData *WeekData) error {
	file := s.getCurrentWeekFile()
	data, err := json.MarshalIndent(weekData, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(file, data, 0644)
}

// SaveExport saves the email export and marks the week as exported
func (s *Store) SaveExport(emailContent string) error {
	weekData, err := s.GetCurrentWeek()
	if err != nil {
		return err
	}

	// Save the export
	start, _ := getWeekBounds(time.Now())
	weekNum := getWeekNumber(time.Now())
	exportFilename := fmt.Sprintf("%d-W%02d.txt", start.Year(), weekNum)
	exportPath := filepath.Join(s.exportsDir, exportFilename)

	if err := os.WriteFile(exportPath, []byte(emailContent), 0644); err != nil {
		return err
	}

	// Mark week as exported
	weekData.Exported = true
	return s.saveWeek(weekData)
}

// ArchiveWeek moves the current week to archive (optional, for cleanup)
func (s *Store) ArchiveWeek() error {
	weekData, err := s.GetCurrentWeek()
	if err != nil {
		return err
	}

	if !weekData.Exported {
		return fmt.Errorf("cannot archive: week not yet exported")
	}

	currentFile := s.getCurrentWeekFile()
	archiveFile := filepath.Join(s.archiveDir, filepath.Base(currentFile))

	data, err := os.ReadFile(currentFile)
	if err != nil {
		return err
	}

	if err := os.WriteFile(archiveFile, data, 0644); err != nil {
		return err
	}

	return os.Remove(currentFile)
}

// ListHistory returns all archived and exported weeks
func (s *Store) ListHistory() ([]WeekData, error) {
	var weeks []WeekData

	// Check data dir
	entries, err := os.ReadDir(s.dataDir)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		data, err := os.ReadFile(filepath.Join(s.dataDir, entry.Name()))
		if err != nil {
			continue
		}

		var weekData WeekData
		if err := json.Unmarshal(data, &weekData); err != nil {
			continue
		}

		weeks = append(weeks, weekData)
	}

	// Check archive dir
	archiveEntries, err := os.ReadDir(s.archiveDir)
	if err == nil {
		for _, entry := range archiveEntries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
				continue
			}

			data, err := os.ReadFile(filepath.Join(s.archiveDir, entry.Name()))
			if err != nil {
				continue
			}

			var weekData WeekData
			if err := json.Unmarshal(data, &weekData); err != nil {
				continue
			}

			weeks = append(weeks, weekData)
		}
	}

	// Sort by date (most recent first)
	sort.Slice(weeks, func(i, j int) bool {
		return weeks[i].StartDate.After(weeks[j].StartDate)
	})

	return weeks, nil
}

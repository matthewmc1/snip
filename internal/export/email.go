package export

import (
	"fmt"
	"snip/internal/storage"
	"strings"
	"time"
)

func GenerateEmail(weekData *storage.WeekData) string {
	var sb strings.Builder

	// Email header
	sb.WriteString(fmt.Sprintf("Subject: Weekly Team Update - %s %d\n\n", weekData.Week, weekData.Year))
	sb.WriteString(fmt.Sprintf("# Weekly Team Update\n"))
	sb.WriteString(fmt.Sprintf("Week %s, %d\n\n", weekData.Week, weekData.Year))

	// Group entries by category
	categories := map[string][]storage.Entry{
		"outcomes": {},
		"code":     {},
		"project":  {},
		"blockers": {},
	}

	for _, entry := range weekData.Entries {
		cat := strings.ToLower(entry.Category)
		categories[cat] = append(categories[cat], entry)
	}

	// Outcomes section
	sb.WriteString("## 🎯 Outcomes Progressed This Week\n\n")
	if len(categories["outcomes"]) > 0 {
		for _, entry := range categories["outcomes"] {
			author := ""
			if entry.Author != "" {
				author = fmt.Sprintf(" [%s]", entry.Author)
			}
			sb.WriteString(fmt.Sprintf("- %s%s\n", entry.Text, author))
		}
	} else {
		sb.WriteString("_No outcomes recorded this week._\n")
	}
	sb.WriteString("\n")

	// Code changes section
	sb.WriteString("## 💻 Code Changes\n\n")
	if len(categories["code"]) > 0 {
		for _, entry := range categories["code"] {
			author := ""
			if entry.Author != "" {
				author = fmt.Sprintf(" [%s]", entry.Author)
			}
			sb.WriteString(fmt.Sprintf("- %s%s\n", entry.Text, author))
		}
	} else {
		sb.WriteString("_No code changes recorded this week._\n")
	}
	sb.WriteString("\n")

	// Project work section
	sb.WriteString("## 📋 Project Work\n\n")
	if len(categories["project"]) > 0 {
		for _, entry := range categories["project"] {
			author := ""
			if entry.Author != "" {
				author = fmt.Sprintf(" [%s]", entry.Author)
			}
			sb.WriteString(fmt.Sprintf("- %s%s\n", entry.Text, author))
		}
	} else {
		sb.WriteString("_No project work recorded this week._\n")
	}
	sb.WriteString("\n")

	// Blockers section
	sb.WriteString("## 🚧 Blockers & Issues\n\n")
	if len(categories["blockers"]) > 0 {
		for _, entry := range categories["blockers"] {
			author := ""
			if entry.Author != "" {
				author = fmt.Sprintf(" [%s]", entry.Author)
			}
			sb.WriteString(fmt.Sprintf("- %s%s\n", entry.Text, author))
		}
	} else {
		sb.WriteString("_No blockers reported this week._\n")
	}
	sb.WriteString("\n")

	// Footer
	sb.WriteString("---\n")
	sb.WriteString(fmt.Sprintf("_Generated on %s_\n", time.Now().Format("Monday, January 2, 2006")))

	return sb.String()
}

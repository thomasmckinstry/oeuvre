package utils

import (
	"strings"
)

const (
	HomePage int = iota
	AddPage
	WorkPage
	ConfirmPage
	PageCount
)

const ( // Order that the forms are in for workForm
	TitleForm int = iota
	YearForm
	TagsForm
	MediumForm
	StatusForm
	EnterForm
)

const ( // Table Column
	Title int = iota
	Tags
	Medium
	Status
	Released
	Id
)

var DirectoryPath string

var statusName = map[int]string{}

var statusInt = map[string]int{}

var mediumName = map[int]string{}

var mediumInt = map[string]int{}

func SetupStatuses(statuses []string) {
	for id, name := range statuses {
		statusName[id] = name
		statusInt[name] = id
	}
	DebugLog("Statuses: ", statusName)
}

func SetupMediums(mediums []string) {
	for id, name := range mediums {
		mediumName[id+1] = name
		mediumInt[name] = id + 1
	}
	DebugLog("Mediums: ", mediumName)
}

func Status_stoi(status string) int {
	return statusInt[status]
}

func Status_itos(status int) string {
	return statusName[status]
}

func Medium_stoi(medium string) int {
	return mediumInt[medium]
}

func Medium_itos(medium int) string {
	return mediumName[medium]
}

func ConvertMedium(mediums []int) string {
	builder := strings.Builder{}

	for i, val := range mediums {
		medium := Medium_itos(val)
		builder.WriteString(medium)
		if i < len(mediums)-1 {
			builder.WriteString(", ")
		}
	}

	return builder.String()
}

func GetTagsString(tags []string) string {
	builder := strings.Builder{}

	for i, tag := range tags {
		builder.WriteString(tag)
		if i < len(tags)-1 {
			builder.WriteString(", ")
		}
	}
	return builder.String()
}

// medium.com/@rohitsangamnerkar1999/understanding-string-truncation-in-go-handling-unicode-safely-7740d24fa6a6
func TruncateString(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen-3]) + "..."
}

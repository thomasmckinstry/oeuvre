package models

import (
	"charm.land/bubbletea/v2"
)

type FilterMsg [][]string

type SortMsg int

type NavMsg bool

type DeleteWorkMsg int

type NewWorkMsg []string

type ViewMsg int

type ConfirmationMsg struct {
	Function func() tea.Cmd
	Msg      string
}

type WorkDetails []string

/*
Copyright © 2025 Thomas McKinstry thomas.g.mckinstry@protonmail.com
*/

package db

import (
	"github.com/thomasmckinstry/ouevre/models"
)

type client interface {
	SetStatuses(statuses []string) bool
	SetMediums(mediums []string) bool
	WriteReview(text string, work_id int) (bool, int64)
	WriteNote(text string, work_id int) (bool, int64)
	EditReview(text string, work_id, review_id int) (bool, int64)
	EditNote(text string, work_id, note_id int) (bool, int64)
	DeleteReview(review_id int) (bool, int64)
	DeleteNote(note_id int) (bool, int64)
	DeleteWork(work_id int) bool
	UpdateWork(title, media_type, year_released, tags string, work_status, work_id int) bool
	AddWork(title, media_type, year_released, tags string, work_status int) (bool, int64)
	AddNote(content string, work_id int) (bool, int64)
	AddReview(content string, work_id int) (bool, int64)
	AddTag(tag string) bool
	GetStatuses() []string
	GetMediums() []string
	GetTitles() []string
	GetTags() []string
	GetWorks() []models.Work
	GetReviews(work_id int) []models.Review
	GetNotes(work_id int) []models.Note
}

var database_client client

func GetClient() client {
	if database_client != nil {
		return database_client
	}

	database_client = InitSqliteClient()
	return database_client
}

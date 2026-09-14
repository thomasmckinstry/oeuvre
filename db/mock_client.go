package db

import (
	"github.com/thomasmckinstry/ouevre/models"
)

type mock_client struct {
}

func (*mock_client) SetStatuses(statuses []string) bool {
	return false
}

func (*mock_client) SetMediums(mediums []string) bool {
	return false
}

func (*mock_client) WriteReview(text string, work_id int) (bool, int64) {
	return false, -1
}

func (*mock_client) WriteNote(text string, work_id int) (bool, int64) {
	return false, -1
}

func (*mock_client) EditReview(text string, work_id, review_id int) (bool, int64) {
	return false, -1
}

func (*mock_client) EditNote(text string, work_id, note_id int) (bool, int64) {
	return false, -1
}

func (*mock_client) DeleteReview(review_id int) (bool, int64) {
	return false, -1
}

func (*mock_client) DeleteNote(note_id int) (bool, int64) {
	return false, -1
}

func (*mock_client) DeleteWork(work_id int) bool {
	return false
}

func (*mock_client) UpdateWork(title, media_type, year_released, tags string, work_status, work_id int) bool {
	return false
}

func (*mock_client) AddWork(title, media_type, year_released, tags string, work_status int) bool {
	return false
}

func (*mock_client) AddTag(tag string) bool {
	return false
}

func (*mock_client) GetStatuses() []string {
	return nil
}

func (*mock_client) GetMediums() []string {
	return nil
}

func (*mock_client) GetTitles() []string {
	return nil
}

func (*mock_client) GetWorks() []models.Work {
	return nil
}

func (*mock_client) GetReviews(work_id int) []models.Review {
	return nil
}

func (*mock_client) GetNotes(work_id int) []models.Note {
	return nil
}

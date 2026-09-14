package db

import (
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
	"github.com/thomasmckinstry/ouevre/models"
	"github.com/thomasmckinstry/ouevre/utils"
	"log"
	"time"
)

type sqlite_client struct {
	db *sql.DB
}

func InitSqliteClient() client {
	if database_client != nil {
		return database_client
	}

	db, err := sql.Open("sqlite3", utils.DirectoryPath+utils.Config.Database)
	utils.DebugLog("Created new database instance", nil)
	utils.CheckError("Unable to open database:", err)
	init_db(db)

	return &sqlite_client{db: db}
}

func (client *sqlite_client) SetStatuses(statuses []string) bool {
	query, err := client.db.Prepare(`INSERT OR IGNORE INTO status_table (status_name) VALUES (?);`)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false
	}
	defer query.Close()

	for _, status := range statuses {
		_, err = query.Exec(status)
		utils.CheckError("Failed to insert status: ", err)
	}
	return true
}

func (client *sqlite_client) SetMediums(mediums []string) bool {
	query, err := client.db.Prepare(`INSERT OR IGNORE INTO media_type_table (type_name) VALUES (?);`)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false
	}
	defer query.Close()

	// TODO: Try to get this into a single query instead of running multiple queries back to back.
	// Could use strings.Builder to construct the query to insert multiple values at once.
	for _, medium := range mediums {
		_, err = query.Exec(medium)
		utils.CheckError("Failed to insert medium: ", err)
	}
	query.Close()
	return true
}

func (client *sqlite_client) WriteReview(text string, work_id int) (bool, int64) {
	query, err := client.db.Prepare(`INSERT INTO reviews (date_added, review_text, work_id) VALUES  (?, ?, ?)`)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false, -1
	}
	defer query.Close()

	date := time.Now().Format(time.DateOnly)
	result, err := query.Exec(date, text, work_id)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false, -1
	}

	id, err := result.LastInsertId()
	if err != nil {
		log.Printf("Error: %v\n", err)
		return true, -1
	}
	return true, id
}

func (client *sqlite_client) WriteNote(text string, work_id int) (bool, int64) {
	query, err := client.db.Prepare(`INSERT INTO notes (date_added, note_text, work_id) VALUES (?, ?, ?)`)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false, -1
	}
	defer query.Close()

	date := time.Now().Format(time.DateOnly)
	result, err := query.Exec(date, text, work_id)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false, -1
	}

	id, err := result.LastInsertId()
	if err != nil {
		log.Printf("Error: %v\n", err)
		return true, -1
	}
	return true, id
}

func (client *sqlite_client) EditReview(text string, work_id, review_id int) (bool, int64) {
	query, err := client.db.Prepare(`REPLACE INTO reviews (date_added, review_text, work_id, review_id) VALUES (?, ?, ?, ?)`)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false, -1
	}
	defer query.Close()

	date := time.Now().Format(time.DateOnly)
	result, err := query.Exec(date, text, work_id, review_id)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false, -1
	}

	id, err := result.LastInsertId()
	if err != nil {
		log.Printf("Error: %v\n", err)
		return true, -1
	}
	return true, id
}

func (client *sqlite_client) EditNote(text string, work_id, note_id int) (bool, int64) {
	query, err := client.db.Prepare(`REPLACE INTO notes (date_added, note_text, work_id, note_id) VALUES (?, ?, ?, ?)`)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false, -1
	}
	defer query.Close()

	date := time.Now().Format(time.DateOnly)
	result, err := query.Exec(date, text, work_id, note_id)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false, -1
	}

	id, err := result.LastInsertId()
	if err != nil {
		log.Printf("Error: %v\n", err)
		return true, -1
	}
	return true, id
}

func (client *sqlite_client) DeleteReview(review_id int) (bool, int64) {
	query, err := client.db.Prepare("DELETE FROM reviews WHERE review_id = ?")
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false, -1
	}
	defer query.Close()

	result, err := query.Exec(review_id)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false, -1
	}

	id, err := result.LastInsertId()
	if err != nil {
		log.Printf("Error: %v\n", err)
		return true, -1
	}
	return true, id
}

func (client *sqlite_client) DeleteNote(note_id int) (bool, int64) {
	query, err := client.db.Prepare("DELETE FROM notes WHERE note_id = ?")
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false, -1
	}
	defer query.Close()

	result, err := query.Exec(note_id)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false, -1
	}

	id, err := result.LastInsertId()
	if err != nil {
		log.Printf("Error: %v\n", err)
		return true, -1
	}
	return true, id
}

func (client *sqlite_client) DeleteWork(work_id int) bool {
	transaction, err := client.db.Begin()
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false
	}
	_, err = transaction.Exec(`DELETE FROM works WHERE work_id = ?;`, work_id)
	if err != nil {
		log.Printf("Error: %v\n", err)
		transaction.Rollback()
		return false
	}
	_, err = transaction.Exec(`DELETE FROM notes WHERE work_id = ?;`, work_id)
	if err != nil {
		log.Printf("Error: %v\n", err)
		transaction.Rollback()
		return false
	}
	_, err = transaction.Exec(`DELETE FROM reviews WHERE work_id = ?;`, work_id)
	if err != nil {
		log.Printf("Error: %v\n", err)
		transaction.Rollback()
		return false
	}

	err = transaction.Commit()
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false
	}

	return true
}

func (client *sqlite_client) UpdateWork(title, media_type, year_released, tags string, work_status, work_id int) bool {
	query, err := client.db.Prepare(`
					INSERT OR REPLACE INTO works (date_added, title, media_type, work_status, tags, year_released, work_id)
					VALUES (?, ?, ?, ?, ?, ?, ?)
				`)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false
	}
	defer query.Close()

	date := time.Now().Format(time.DateOnly)
	_, err = query.Exec(date, title, media_type, work_status, tags, year_released, work_id)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false
	}
	return true
}

func (client *sqlite_client) AddReview(text string, work_id int) (bool, int64) {
	query, err := client.db.Prepare(`REPLACE INTO reviews (date_added, review_text, work_id) VALUES (?, ?, ?)`)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false, -1
	}
	defer query.Close()

	date := time.Now().Format(time.DateOnly)
	result, err := query.Exec(date, text, work_id)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false, -1
	}

	id, err := result.LastInsertId()
	if err != nil {
		log.Printf("Error: %v\n", err)
		return true, -1
	}
	return true, id
}

func (client *sqlite_client) AddNote(text string, work_id int) (bool, int64) {
	query, err := client.db.Prepare(`REPLACE INTO notes (date_added, note_text, work_id) VALUES (?, ?, ?)`)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false, -1
	}
	defer query.Close()

	date := time.Now().Format(time.DateOnly)
	result, err := query.Exec(date, text, work_id)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false, -1
	}

	id, err := result.LastInsertId()
	if err != nil {
		log.Printf("Error: %v\n", err)
		return true, -1
	}
	return true, id
}

func (client *sqlite_client) AddWork(title, media_type, year_released, tags string, work_status int) (bool, int64) {
	query, err := client.db.Prepare(`
					INSERT OR REPLACE INTO works (date_added, title, media_type, work_status, tags, year_released)
					VALUES (?, ?, ?, ?, ?, ?)
				`)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false, -1
	}
	defer query.Close()

	date := time.Now().Format(time.DateOnly)
	result, err := query.Exec(date, title, media_type, work_status, tags, year_released)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false, -1
	}

	id, err := result.LastInsertId()
	if err != nil {
		log.Printf("Error: %v\n", err)
		return true, -1
	}
	return true, id
}

func (client *sqlite_client) AddTag(tag string) bool {
	query, err := client.db.Prepare(`INSERT OR REPLACE INTO tags_table (tag_name) VALUES (?)`)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false
	}
	defer query.Close()

	_, err = query.Exec(tag)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return false
	}
	return true
}

func (client *sqlite_client) GetStatuses() []string {
	var statuses []string
	row, err := client.db.Query(`SELECT status_name FROM status_table;`)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return nil
	}
	defer row.Close()

	for row.Next() {
		var name string

		err = row.Scan(&name)
		if err != nil {
			log.Printf("Error: %v\n", err)
			return nil
		}
		statuses = append(statuses, name)
	}
	return statuses
}

func (client *sqlite_client) GetTags() []string {
	var tags []string
	row, err := client.db.Query(`SELECT * FROM tags_table`)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return nil
	}
	defer row.Close()

	for row.Next() {
		var name string

		err = row.Scan(&name)
		if err != nil {
			log.Printf("Error: %v\n", err)
			return nil
		}
		tags = append(tags, name)
	}
	return tags
}

func (client *sqlite_client) GetMediums() []string {
	var mediums []string
	row, err := client.db.Query(`SELECT type_name FROM media_type_table;`)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return nil
	}
	defer row.Close()

	for row.Next() {
		var name string

		err = row.Scan(&name)
		if err != nil {
			log.Printf("Error: %v\n", err)
			return nil
		}
		mediums = append(mediums, name)
	}
	return mediums
}

func (client *sqlite_client) GetTitles() []string {
	var titles []string
	row, err := client.db.Query(`SELECT title FROM works;`)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return nil
	}
	defer row.Close()

	for row.Next() {
		var name string

		err = row.Scan(&name)
		if err != nil {
			log.Printf("Error: %v\n", err)
			return nil
		}
		titles = append(titles, name)
	}
	return titles
}

func (client *sqlite_client) GetWorks() []models.Work {
	var works []models.Work
	row, err := client.db.Query(`SELECT title, media_type, work_status, tags, year_released, work_id FROM works;`)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return nil
	}
	defer row.Close()

	for row.Next() {
		var work models.Work

		err = row.Scan(&work.Title, &work.Medium, &work.IntStatus, &work.Tags, &work.Year, &work.Id)
		if err != nil {
			log.Printf("Error: %v\n", err)
			return nil
		}
		works = append(works, work)
	}
	return works
}

func (client *sqlite_client) GetReviews(work_id int) []models.Review {
	var reviews []models.Review
	row, err := client.db.Query(`SELECT date_added, review_text, review_id FROM reviews WHERE work_id = ?;`, work_id)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return nil
	}
	defer row.Close()

	for row.Next() {
		var review models.Review

		err = row.Scan(&review.Date, &review.Content, &review.Id)
		if err != nil {
			log.Printf("Error: %v\n", err)
			return nil
		}
		reviews = append(reviews, review)
	}
	return reviews
}

func (client *sqlite_client) GetNotes(work_id int) []models.Note {
	row, err := client.db.Query(`SELECT date_added, note_text, note_id FROM notes WHERE work_id = ?;`, work_id)
	var notes []models.Note
	if err != nil {
		log.Printf("Error: %v\n", err)
		return nil
	}
	defer row.Close()

	for row.Next() {
		var note models.Note

		err = row.Scan(&note.Date, &note.Content, &note.Id)
		if err != nil {
			log.Printf("Error: %v\n", err)
			return nil
		}
		notes = append(notes, note)
	}
	return notes
}

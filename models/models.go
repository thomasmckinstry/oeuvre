package models

type Work struct {
	IntStatus int
	Title     string
	Medium    string
	Tags      string
	Year      string
	Id        string
}

type Review struct {
	Content, Date string
	Id            int
}

type Note struct {
	Content, Date string
	Id            int
}

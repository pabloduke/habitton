package data

import "time"

type ActiveWindowData struct {
	Class      string    `json:"class" bson:"class"`
	Title      string    `json:"title" bson:"title"`
	PID        int       `json:"pid" bson:"pid"`
	ActiveTime int64     `json:"active_time" bson:"active_time"`
	CreatedAt  time.Time `json:"created_at" bson:"created_at"`
}

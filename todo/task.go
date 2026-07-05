package todo

import "time"

type Task struct {
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	IsDone         bool      `json:"isDone"`
	CreatedAt   time.Time `json:"createdAt"`
	DoneAt *time.Time `json:"doneAt"`
}

func NewTask(title string, description string) Task {
	return Task {
		Title: title,
		Description: description,
		IsDone: false,
		CreatedAt: time.Now(),
		DoneAt: nil,
	}
}

func (t *Task) Done() {
	doneTime := time.Now()
	t.IsDone = true
	t.DoneAt = &doneTime
}

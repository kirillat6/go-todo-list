package todo

import "time"

type Task struct {
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	Completed         bool      `json:"completed"`
	CreatedAt   time.Time `json:"createdAt"`
	CompletedAt *time.Time `json:"completedAt"`
}

func NewTask(title string, description string) Task {
	return Task {
		Title: title,
		Description: description,
		Completed: false,
		CreatedAt: time.Now(),
		CompletedAt: nil,
	}
}

func (t *Task) Complete() {
	completeTime := time.Now()
	t.Completed = true
	t.CompletedAt = &completeTime
}

func (t *Task) Uncomplete() {
	t.Completed = false
	t.CompletedAt = nil
}

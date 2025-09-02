package job

import (
	"time"

	"github.com/google/uuid"
)

type Job struct{
	ID string
	Task Task
	Payload map[string]interface{}
	Status string
	CreatedAt time.Time
}

func NewJob(taskName string, payload map[string]interface{}){
	return &Job{
		ID uuid.New().String,
		Task Task{Name: taskNataskName},
		Payload: payload,
		Status: "pending",
		CreatedAt time.Now()
	}
}



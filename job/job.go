package job

import (
	"github.com/google/uuid"
)

type Job struct{
	ID uuid.New().String()
	Task Task
	Payload map[string]interface{}
}

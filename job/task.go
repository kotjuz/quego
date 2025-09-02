package job

import "errors"

type Task struct {
	Name string
}

type TaskList struct {
	Tasks []Task
}

func ValidateTask(task Task, taskList TaskList) error {
	for _, j := range taskList.Tasks {
		if task == j {
			return nil
		}
	}
	return errors.New("Wrong task name.")
}

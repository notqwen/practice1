package persistence

import "example.com/practice1/internal/tasks"

func Load(path string) (tasks.State, error) {
	return tasks.State{NextID: 1}, nil
}

func Save(path string, state tasks.State) error {
	return nil
}
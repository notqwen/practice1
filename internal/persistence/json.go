package persistence

import (
	"os"
	"errors"
	"fmt"
	"encoding/json"
	"bytes"
	"io"


	"example.com/practice1/internal/tasks"
)

func Load(path string) (tasks.State, error) {
	file, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return tasks.State{NextID: 1}, nil
	}

	if err != nil {
		return tasks.State{}, fmt.Errorf("ошибка чтения: %w", err)
	}

	decoder := json.NewDecoder(bytes.NewReader(file))
	decoder.DisallowUnknownFields()

	var state tasks.State
	if err := decoder.Decode(&state); err != nil {
		return tasks.State{}, fmt.Errorf("ошибка JSON: %w", err)
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return tasks.State{}, fmt.Errorf("больше одного JSON файла")
		} else {
			return tasks.State{}, fmt.Errorf("ошибка после чтения JSON фалйа: %w", err)
		}
	}

	if err := tasks.NewMemoryStore().Restore(state); err != nil {
		return tasks.State{}, fmt.Errorf("некорректные данные в JSON: %w", err)
	}
	return state, nil
}

func Save(path string, state tasks.State) error {
	return nil
}
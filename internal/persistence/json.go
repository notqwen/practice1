package persistence

import (
	"os"
	"errors"
	"fmt"
	"encoding/json"
	"bytes"
	"io"
	"path/filepath"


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
	if err := tasks.NewMemoryStore().Restore(state); err != nil {
		return fmt.Errorf("некорректные данные в JSON: %w", err)
	}

	data, err := json.MarshalIndent(state, "", " ")
	if err != nil {
		return fmt.Errorf("ошибка чтения JSON: %w", err)
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(filepath.Dir(path), ".tasks-*.tmp")
	if err != nil {
		return fmt.Errorf("ошибка создание временного файла: %w", err)
	}
	defer func() {
		tmp.Close()
		os.Remove(tmp.Name())
	}()

	if _, err := tmp.Write(data); err != nil {
		return fmt.Errorf("ошибка при записи: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("ошибка синхронизации: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("ошибка выхода из файла: %w", err)
	}

	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("замена файла: %w", err)
	}
	return nil
}
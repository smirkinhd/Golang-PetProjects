package main

import (
	"encoding/json"
	"os"
)

const fileName = "tasks.json"

func LoadTasks() ([]Task, error) {

	if _, err := os.Stat(fileName); os.IsNotExist(err) {
		os.WriteFile(fileName, []byte("[]"), 0644)
	}

	data, err := os.ReadFile(fileName)
	if err != nil {
		return nil, err
	}

	var tasks []Task
	json.Unmarshal(data, &tasks)

	return tasks, nil
}

func SaveTasks(tasks []Task) error {

	data, _ := json.MarshalIndent(tasks, "", "  ")
	return os.WriteFile(fileName, data, 0644)
}

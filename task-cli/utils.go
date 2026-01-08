package main

import (
	"fmt"
	"time"
)

func GenerateID(tasks []Task) int {

	max := 0
	for _, t := range tasks {
		if t.ID > max {
			max = t.ID
		}
	}
	return max + 1
}

func FindTask(tasks []Task, id int) *Task {

	for i := range tasks {
		if tasks[i].ID == id {
			return &tasks[i]
		}
	}
	return nil
}

func FilterByStatus(tasks []Task, status string) []Task {

	var res []Task
	for _, t := range tasks {
		if t.Status == status {
			res = append(res, t)
		}
	}
	return res
}

func PrintTasks(tasks []Task) {

	for _, t := range tasks {
		fmt.Printf("[%d] %s - %s\n", t.ID, t.Text, t.Status)
	}
}

func Now() string {
	return time.Now().Format(time.RFC3339)
}

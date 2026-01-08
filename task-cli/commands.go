package main

import (
	"fmt"
	"strconv"
	"time"
)

func AddTask(args []string) {

	if len(args) < 3 {
		fmt.Println("Task text required")
		return
	}

	tasks, _ := LoadTasks()

	id := GenerateID(tasks)

	now := time.Now().Format(time.RFC3339)

	task := Task{
		ID:        id,
		Text:      args[2],
		Status:    StatusTodo,
		CreatedAt: now,
		UpdatedAt: now,
	}

	tasks = append(tasks, task)
	SaveTasks(tasks)

	fmt.Printf("Task added successfully (ID: %d)\n", id)
}

func UpdateTask(args []string) {

	if len(args) < 4 {
		fmt.Println("Usage: update <id> \"text\"")
		return
	}

	id, _ := strconv.Atoi(args[2])
	text := args[3]

	tasks, _ := LoadTasks()

	task := FindTask(tasks, id)
	if task == nil {
		fmt.Println("Task not found")
		return
	}

	task.Text = text
	task.UpdatedAt = Now()

	SaveTasks(tasks)
	fmt.Println("Task updated")
}

func DeleteTask(args []string) {

	if len(args) < 3 {
		fmt.Println("Usage: delete <id>")
		return
	}

	id, _ := strconv.Atoi(args[2])
	tasks, _ := LoadTasks()

	newList := []Task{}
	found := false

	for _, t := range tasks {
		if t.ID != id {
			newList = append(newList, t)
		} else {
			found = true
		}
	}

	if !found {
		fmt.Println("Task not found")
		return
	}

	SaveTasks(newList)
	fmt.Println("Task deleted")
}

func MarkTask(args []string, status string) {

	if len(args) < 3 {
		fmt.Println("Usage: mark <id>")
		return
	}

	id, _ := strconv.Atoi(args[2])
	tasks, _ := LoadTasks()

	task := FindTask(tasks, id)
	if task == nil {
		fmt.Println("Task not found")
		return
	}

	task.Status = status
	task.UpdatedAt = Now()

	SaveTasks(tasks)
	fmt.Println("Task status updated")
}

func ListTasks(args []string) {

	tasks, _ := LoadTasks()

	if len(tasks) == 0 {
		fmt.Println("No tasks found")
		return
	}

	if len(args) == 2 {
		PrintTasks(tasks)
		return
	}

	status := args[2]
	filtered := FilterByStatus(tasks, status)

	PrintTasks(filtered)
}

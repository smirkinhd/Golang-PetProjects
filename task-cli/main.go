package main

import (
	"fmt"
	"os"
)

func main() {

	if len(os.Args) < 2 {
		printHelp()
		return
	}

	command := os.Args[1]

	switch command {

	case "add":
		AddTask(os.Args)

	case "update":
		UpdateTask(os.Args)

	case "delete":
		DeleteTask(os.Args)

	case "mark-in-progress":
		MarkTask(os.Args, StatusInProgress)

	case "mark-done":
		MarkTask(os.Args, StatusDone)

	case "list":
		ListTasks(os.Args)

	default:
		fmt.Println("Unknown command")
		printHelp()
	}
}

func printHelp() {
	fmt.Println("Task CLI")
	fmt.Println("Commands:")
	fmt.Println(" add \"text\"")
	fmt.Println(" update <id> \"text\"")
	fmt.Println(" delete <id>")
	fmt.Println(" mark-in-progress <id>")
	fmt.Println(" mark-done <id>")
	fmt.Println(" list")
	fmt.Println(" list done|todo|in-progress")
}

package main

import (
	"fmt"
	"os"
	"strconv"
)

const tasksFile = "tasks.json"

func main() {
	// For Testing
	/* for i, arg := range os.Args {
		fmt.Println(i, arg)
	} */

	if len(os.Args) < 2 {
		fmt.Println("usage: task <add|list|complete|delete> [title]")
		os.Exit(1)
	}

	var tasks []Task

	tasks, nextID, err := loadTasks(tasksFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "list":
		printTasks(tasks)
	case "add":
		if len(os.Args) < 3 {
			// fmt.Fprintln(os.Stderr, "error:", err)
			fmt.Println("usage: task add <title>")
			os.Exit(1)
		}

		title := os.Args[2]
		tasks, nextID = addTask(tasks, nextID, title)
		err = saveTasks(tasksFile, tasks, nextID)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error", err)
			os.Exit(1)
		}

		printTasks(tasks)

	case "complete":
		if len(os.Args) < 3 {
			fmt.Println("usage: task complete <id>")
			os.Exit(1)
		}

		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}

		err = completeTask(tasks, id)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}

		err = saveTasks(tasksFile, tasks, nextID)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}

		printTasks(tasks)
	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("usage: task delete <id>")
			os.Exit(1)
		}

		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}

		tasks, err = deleteTask(tasks, id)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}

		err = saveTasks(tasksFile, tasks, nextID)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}

		printTasks(tasks)

	default:
		fmt.Println("unknown command:", command)
		os.Exit(1)
	}
}

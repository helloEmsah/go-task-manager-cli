package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"
)

type Task struct {
	ID        int
	Title     string
	Done      bool
	CreatedAt time.Time
}

type TaskFile struct {
	NextID int
	Tasks  []Task
}

func addTask(tasks []Task, nextID int, title string) ([]Task, int) {
	task := Task{
		ID:        nextID,
		Title:     title,
		CreatedAt: time.Now(),
	}

	tasks = append(tasks, task)
	return tasks, nextID + 1
}

func printTasks(tasks []Task) {
	for _, task := range tasks {
		mark := " "
		if task.Done {
			mark = "x"
		}
		fmt.Printf("[%s] %2d. %s %s\n", mark, task.ID, task.CreatedAt.Format("02 Jan 2006"), task.Title)
	}
}

func loadTasks(filename string) ([]Task, int, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, 1, nil
		}

		return nil, 0, err
	}

	var f TaskFile

	err = json.Unmarshal(data, &f)
	if err != nil {
		return nil, 0, err
	}

	return f.Tasks, f.NextID, nil
}

func saveTasks(filename string, tasks []Task, nextID int) error {
	f := TaskFile{
		NextID: nextID,
		Tasks:  tasks,
	}

	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0o644)
}

func completeTask(tasks []Task, id int) error {
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Done = true
			return nil
		}
	}
	return fmt.Errorf("task %d not found", id)
}

func deleteTask(tasks []Task, id int) ([]Task, error) {
	for i := range tasks {
		if tasks[i].ID == id {
			return slices.Delete(tasks, i, i+1), nil
		}
	}
	return nil, fmt.Errorf("task %d not found", id)
}

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	defaultFile      = "tasks.json"
	statusTodo       = "todo"
	statusInProgress = "in-progress"
	statusDone       = "done"
)

// Task represents a single to-do item.
type Task struct {
	ID          int    `json:"id"`
	Description string `json:"description"`
	Status      string `json:"status"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

func main() {
	args := os.Args
	if len(args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := args[1]
	file := taskFilePath()

	switch cmd {
	case "add":
		if len(args) < 3 {
			fatal("usage: task-cli add \"description\"")
		}
		desc := strings.Join(args[2:], " ")
		id, err := addTask(file, desc)
		check(err)
		fmt.Printf("Task added successfully (ID: %d)\n", id)

	case "update":
		if len(args) < 4 {
			fatal("usage: task-cli update <id> \"new description\"")
		}
		id := parseID(args[2])
		desc := strings.Join(args[3:], " ")
		check(updateTask(file, id, desc))
		fmt.Println("Task updated successfully")

	case "delete":
		if len(args) < 3 {
			fatal("usage: task-cli delete <id>")
		}
		id := parseID(args[2])
		check(deleteTask(file, id))
		fmt.Println("Task deleted successfully")

	case "mark-in-progress":
		if len(args) < 3 {
			fatal("usage: task-cli mark-in-progress <id>")
		}
		id := parseID(args[2])
		check(setStatus(file, id, statusInProgress))
		fmt.Println("Task marked as in-progress")

	case "mark-done":
		if len(args) < 3 {
			fatal("usage: task-cli mark-done <id>")
		}
		id := parseID(args[2])
		check(setStatus(file, id, statusDone))
		fmt.Println("Task marked as done")

	case "list":
		filter := "all"
		if len(args) >= 3 {
			filter = args[2]
		}
		check(listTasks(file, filter))

	case "help", "-h", "--help":
		printUsage()

	default:
		fatal("unknown command: %s", cmd)
	}
}

func printUsage() {
	fmt.Println(`Task Tracker CLI\n\nUsage:\n  task-cli add "description"\n  task-cli update <id> "new description"\n  task-cli delete <id>\n  task-cli mark-in-progress <id>\n  task-cli mark-done <id>\n  task-cli list [todo|in-progress|done]\n`)
}

func taskFilePath() string {
	if p := os.Getenv("TASK_FILE"); p != "" {
		return p
	}
	// store in current working directory
	cwd, _ := os.Getwd()
	return filepath.Join(cwd, defaultFile)
}

func addTask(path, desc string) (int, error) {
	tasks, err := loadTasks(path)
	if err != nil {
		return 0, err
	}
	id := nextID(tasks)
	now := nowRFC3339()
	t := Task{ID: id, Description: strings.TrimSpace(desc), Status: statusTodo, CreatedAt: now, UpdatedAt: now}
	tasks = append(tasks, t)
	if err := saveTasks(path, tasks); err != nil {
		return 0, err
	}
	return id, nil
}

func updateTask(path string, id int, desc string) error {
	tasks, err := loadTasks(path)
	if err != nil {
		return err
	}
	i := indexOf(tasks, id)
	if i == -1 {
		return fmt.Errorf("task %d not found", id)
	}
	t := tasks[i]
	t.Description = strings.TrimSpace(desc)
	t.UpdatedAt = nowRFC3339()
	tasks[i] = t
	return saveTasks(path, tasks)
}

func deleteTask(path string, id int) error {
	tasks, err := loadTasks(path)
	if err != nil {
		return err
	}
	i := indexOf(tasks, id)
	if i == -1 {
		return fmt.Errorf("task %d not found", id)
	}
	// remove index i
	tasks = append(tasks[:i], tasks[i+1:]...)
	return saveTasks(path, tasks)
}

func setStatus(path string, id int, status string) error {
	if !isValidStatus(status) {
		return errors.New("invalid status")
	}
	tasks, err := loadTasks(path)
	if err != nil {
		return err
	}
	i := indexOf(tasks, id)
	if i == -1 {
		return fmt.Errorf("task %d not found", id)
	}
	t := tasks[i]
	t.Status = status
	t.UpdatedAt = nowRFC3339()
	tasks[i] = t
	return saveTasks(path, tasks)
}

func listTasks(path string, filter string) error {
	tasks, err := loadTasks(path)
	if err != nil {
		return err
	}
	// sort by ID asc
	sort.Slice(tasks, func(i, j int) bool { return tasks[i].ID < tasks[j].ID })

	fmtTasks := func(ts []Task) {
		if len(ts) == 0 {
			fmt.Println("(no tasks)")
			return
		}
		for _, t := range ts {
			fmt.Printf("%3d  [%-12s]  %s\n", t.ID, t.Status, t.Description)
		}
	}

	switch filter {
	case "all", "":
		fmtTasks(tasks)
	case statusTodo, statusInProgress, statusDone:
		var subset []Task
		for _, t := range tasks {
			if t.Status == filter {
				subset = append(subset, t)
			}
		}
		fmtTasks(subset)
	default:
		return fmt.Errorf("unknown list filter: %s", filter)
	}
	return nil
}

// helpers
func loadTasks(path string) ([]Task, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []Task{}, nil
		}
		return nil, err
	}
	var tasks []Task
	if len(b) == 0 {
		return []Task{}, nil
	}
	if err := json.Unmarshal(b, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func saveTasks(path string, tasks []Task) error {
	b, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	// atomic-ish write: write to temp and rename
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func nextID(tasks []Task) int {
	max := 0
	for _, t := range tasks {
		if t.ID > max {
			max = t.ID
		}
	}
	return max + 1
}

func indexOf(tasks []Task, id int) int {
	for i, t := range tasks {
		if t.ID == id {
			return i
		}
	}
	return -1
}

func isValidStatus(s string) bool {
	switch s {
	case statusTodo, statusInProgress, statusDone:
		return true
	}
	return false
}

func nowRFC3339() string { return time.Now().UTC().Format(time.RFC3339) }

func parseID(s string) int {
	id, err := strconv.Atoi(s)
	if err != nil || id <= 0 {
		fatal("invalid id: %q", s)
	}
	return id
}

func check(err error) {
	if err != nil {
		fatal(err.Error())
	}
}

func fatal(format string, a ...any) {
	msg := fmt.Sprintf(format, a...)
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}

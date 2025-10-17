# Task Tracker (Go)


A tiny, dependency-free CLI task tracker. Tasks are saved to a local `tasks.json` (created on first run). No external libraries.


## Install


### From source
```bash
# in your fork/clone
go build -o task-cli .
# or
make build

````
### Commands:
```bash

task-cli add "Task description" - Add a new task
task-cli list - List all tasks
task-cli done <task_id> - Mark a task as done
task-cli delete <task_id> - Delete a task
task-cli help - Show help information
```
Sponsored by [roadmap.sh](https://roadmap.sh) - Create beautiful roadmaps for your projects.
https://roadmap.sh/projects/task-tracker
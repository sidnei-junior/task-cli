# Task-CLI

A powerful command-line interface (CLI) tool for efficient task management built with Go.

## Features

- **Add Tasks**: Create new tasks with descriptions and optional metadata
- **Update Tasks**: Modify existing tasks and their metadata
- **Delete Tasks**: Remove tasks from your task list
- **Mark Tasks**: Update task status (In Progress, Done)
- **List Tasks**: View tasks with filtering options:
  - All tasks
  - Completed tasks
  - Pending tasks
  - Tasks in progress
- **Persistent Storage**: Tasks are stored in a JSON file for data persistence

## Technologies

- **Go**: Core programming language
- **Cobra**: CLI framework for building command-line applications
- **Viper**: Configuration management library

## Installation

### Prerequisites

- Go 1.21 or higher
- Git

### Build from Source

1. Clone the repository:

```bash
git clone https://github.com/sidnei-junior/task-cli.git
cd task-cli
```

2. Build the application:

```bash
go build -o bin/task-cli
```

3. Add to your PATH (optional):

```bash
export PATH=$PATH:$(pwd)/bin
```

## Usage

### Basic Commands

```bash
# Add a new task
./bin/task-cli add "Complete project documentation"

# List all tasks
./bin/task-cli list

# List completed tasks
./bin/task-cli list --done

# List pending tasks
./bin/task-cli list --pending

# List tasks in progress
./bin/task-cli list --in-progress

# Update a task
./bin/task-cli update <task-id> "Updated task description"

# Mark task as done
./bin/task-cli mark <task-id> --done

# Mark task as in progress
./bin/task-cli mark <task-id> --in-progress

# Delete a task
./bin/task-cli delete <task-id>
```

### Help

```bash
# Show general help
./bin/task-cli --help

# Show help for specific command
./bin/task-cli add --help
```

## Data Storage

Tasks are automatically stored in a JSON file (`tasks.json`) in the current directory, ensuring your data persists across sessions.

## Development

### Project Structure

```
task-cli/
├── cmd/           # Command implementations
│   ├── add.go     # Add task command
│   └── root.go    # Root command and CLI setup
├── bin/           # Compiled binary output
├── main.go        # Application entry point
├── go.mod         # Go module definition
└── README.md      # This file
```

### Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature-name`
3. Make your changes
4. Commit your changes: `git commit -m 'Add some feature'`
5. Push to the branch: `git push origin feature-name`
6. Submit a pull request

## License

This project is open source and available under the [MIT License](LICENSE).

## Support

If you encounter any issues or have questions, please open an issue on the GitHub repository.

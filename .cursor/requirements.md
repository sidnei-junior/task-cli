# Requirements

The application should be a command-line interface (CLI) tool that allows users to manage tasks efficiently. It should support the following functionalities:

1. **Add Tasks**: Users should be able to add new tasks with a description and optional metadata.

2. **Update Tasks**: Users should be able to update existing tasks, modifying their description or metadata.

3. **Delete Tasks**: Users should be able to remove tasks from the list.

4. **Mark Tasks**: Users should be able to mark tasks as:

   - In Progress
   - Done

5. **List Tasks**: Users should be able to list tasks based on their status:
   - All tasks
   - Tasks that are done
   - Tasks that are not done
   - Tasks that are in progress

The tasks should be stored in a JSON file to ensure persistence across sessions. The application should leverage Golang for its implementation, utilizing the Viper library for configuration management and Cobra for building the CLI interface.

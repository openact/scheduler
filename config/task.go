package config

import (
	"fmt"
	"os"
)

// Task represents a single task to be executed
type Task struct {
	Enabled    bool   `excel:"ENABLED"`     // Task enabled status
	ID         string `excel:"ID"`          // Task identifier
	TaskName   string `excel:"TASK_NAME"`   // Task name
	ExePath    string `excel:"EXE_PATH"`    // Executable path
	Args       string `excel:"ARGS"`        // Command line arguments
	WorkFile   string `excel:"WORK_FILE"`   // Working file path
	ConfigDir  string `excel:"CONFIG_DIR"`  // Configuration directory
	ConfigFile string `excel:"CONFIG_FILE"` // Configuration file
	InputDir   string `excel:"INPUT_DIR"`   // Input directory
	InputFile  string `excel:"INPUT_FILE"`  // Input file
	OutputDir  string `excel:"OUTPUT_DIR"`  // Output directory
	OutputFile string `excel:"OUTPUT_FILE"` // Output file
}

// Validate checks if task configuration is valid
func (t *Task) Validate() error {
	if t.ID == "" {
		return fmt.Errorf("task ID is required")
	}
	if t.TaskName == "" {
		return fmt.Errorf("task %s: TASK_NAME is required", t.ID)
	}
	if t.ExePath == "" {
		return fmt.Errorf("task %s: EXE_PATH is required", t.ID)
	}
	if t.OutputDir == "" {
		return fmt.Errorf("task %s: OUTPUT_DIR is required", t.ID)
	}

	// Check if exe exists
	if _, err := os.Stat(t.ExePath); os.IsNotExist(err) {
		return fmt.Errorf("task %s: exe not found: %s", t.ID, t.ExePath)
	}

	return nil
}

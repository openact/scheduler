package config

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/openact/kit/excel"
)

const configSheet = "Scheduler"   // Sheet name containing mapping configuration
const configWorkDir = "D7"        // Starting cell for mapping configuration
const configTaskListStart = "B11" // Cell for task list reference

// Config represents scheduler configuration
type Config struct {
	WorkDir string
	Tasks   []*Task
}

// LoadConfig loads configuration from Excel file (optimized)
func LoadConfig(excelPath string) (*Config, error) {
	// Open file once
	f, cleanup, err := excel.OpenExcelSafe(excelPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open Excel file: %w", err)
	}
	defer cleanup()

	// Read working directory from D7
	// hardcode
	workDir, err := f.GetCellValue(configSheet, configWorkDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read WorkDir from D7: %w", err)
	}
	workDir = strings.TrimSpace(workDir)

	// If WorkDir is empty, set it to Excel config file's directory + scheduler_YYYYMMDD
	if workDir == "" {
		workDir = filepath.Dir(excelPath)
	}

	// Append date to workDir
	//dateStr := time.Now().Format("20060102")
	//workDir = filepath.Join(workDir, "scheduler_"+dateStr)

	// Read tasks from already opened file
	// hardcode
	tasks, err := excel.ParseExcelToStructsFromFile[Task](f, configSheet, configTaskListStart)
	if err != nil {
		return nil, fmt.Errorf("failed to parse tasks: %w", err)
	}

	if len(tasks) == 0 {
		return nil, fmt.Errorf("no tasks found in Excel config")
	}

	return &Config{
		WorkDir: workDir,
		Tasks:   tasks,
	}, nil
}

// GetEnabledTasks returns only enabled tasks
func (c *Config) GetEnabledTasks() []*Task {
	var enabled []*Task
	for _, task := range c.Tasks {
		if task.Enabled {
			enabled = append(enabled, task)
		}
	}
	return enabled
}

// Validate checks all enabled tasks
func (c *Config) Validate() error {
	enabledTasks := c.GetEnabledTasks()
	if len(enabledTasks) == 0 {
		return fmt.Errorf("no enabled tasks found")
	}

	for _, task := range enabledTasks {
		if err := task.Validate(); err != nil {
			return err
		}
	}
	return nil
}

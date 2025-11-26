package executor

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/openact/scheduler/config"
)

// TaskResult holds execution result
type TaskResult struct {
	TaskID    string
	Success   bool
	Output    string
	Error     error
	StartTime time.Time
	Duration  time.Duration
}

// Executor runs tasks
type Executor struct {
	workDir string
}

// NewExecutor creates a new executor
func NewExecutor(workDir string) (*Executor, error) {
	if err := os.MkdirAll(workDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory: %w", err)
	}
	return &Executor{workDir: workDir}, nil
}

// Execute runs a single task
func (e *Executor) Execute(task *config.Task) *TaskResult {
	result := &TaskResult{
		TaskID:    task.ID,
		StartTime: time.Now(),
	}

	log.Printf("Starting task: %s", task.ID)
	fmt.Printf("\n=== Task: %s ===\n", task.ID)

	outputDir := task.OutputDir

	// Build command: exePath -excel configPath
	args := make([]string, 0)

	if task.Args != "" {
		// Clean special characters from Excel
		cleanConfig := strings.ReplaceAll(task.Args, "'", "")
		cleanConfig = strings.ReplaceAll(cleanConfig, "'", "")

		addArgs := strings.Fields(cleanConfig)
		args = append(args, addArgs...)
	}

	taskWorkDir := filepath.Join(e.workDir, task.ID+"_"+task.TaskName)
	args = append(args, "-work-dir", taskWorkDir)

	if task.WorkFile != "" {
		args = append(args, "-work-file", task.WorkFile)
	}
	if task.ConfigDir != "" {
		args = append(args, "-config-dir", task.ConfigDir)
	}
	if task.ConfigFile != "" {
		args = append(args, "-config-file", task.ConfigFile)
	}
	if task.InputDir != "" {
		args = append(args, "-input-dir", task.InputDir)
	}
	if task.InputFile != "" {
		args = append(args, "-input-file", task.InputFile)
	}
	if outputDir != "" {
		args = append(args, "-output-dir", outputDir)
	}
	if task.OutputFile != "" {
		args = append(args, "-output-file", task.OutputFile)
	}

	fmt.Println(args)
	// Wrap command with cmd /c and add 10 second delay
	// Build the full command string with proper escaping
	cmdStr := fmt.Sprintf(`"%s"`, task.ExePath)
	for _, arg := range args {
		if strings.Contains(arg, " ") {
			cmdStr += fmt.Sprintf(` "%s"`, arg)
		} else {
			cmdStr += fmt.Sprintf(` %s`, arg)
		}
	}
	cmdStr += ` && timeout /t 10`

	cmd := exec.Command(task.ExePath, args...)

	// Capture output
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Run command
	err := cmd.Run()

	result.Duration = time.Since(result.StartTime)
	result.Output = stdout.String()

	if err != nil {
		result.Success = false
		result.Error = fmt.Errorf("%w\nStderr: %s", err, stderr.String())
		log.Printf("Task %s failed: %v", task.ID, result.Error)
		fmt.Printf("❌ Failed (%.2fs): %v\n", result.Duration.Seconds(), err)
	} else {
		result.Success = true
		log.Printf("Task %s completed (%.2fs)", task.ID, result.Duration.Seconds())
		fmt.Printf("✅ Completed (%.2fs)\n", result.Duration.Seconds())
	}
	// Wait 10 seconds before continuing
	fmt.Println("Waiting 2 seconds before next task...")
	time.Sleep(2 * time.Second)
	// Save task log
	e.saveTaskLog(task.ID, result)

	return result
}

// saveTaskLog saves individual task log
func (e *Executor) saveTaskLog(taskID string, result *TaskResult) {
	logPath := filepath.Join(e.workDir, "0_scheduler", fmt.Sprintf("%s_%s.log",
		taskID, time.Now().Format("20060102_150405")))

	logContent := fmt.Sprintf(`=== Task Log ===
Task: %s
Start: %s
Duration: %.2fs
Success: %t

=== Output ===
%s

=== Error ===
%v
`, taskID, result.StartTime.Format("2006-01-02 15:04:05"),
		result.Duration.Seconds(), result.Success, result.Output, result.Error)

	os.WriteFile(logPath, []byte(logContent), 0644)
}

// ExecuteAll runs all tasks sequentially
func (e *Executor) ExecuteAll(tasks []*config.Task) []*TaskResult {
	var results []*TaskResult

	for i, task := range tasks {
		fmt.Printf("\n[%d/%d] ", i+1, len(tasks))
		result := e.Execute(task)
		results = append(results, result)
	}

	return results
}

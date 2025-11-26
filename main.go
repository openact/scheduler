package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/openact/scheduler/config"
	"github.com/openact/scheduler/executor"
)

func main() {
	// Parse command line arguments
	excelConfig := flag.String("excel", "", "Path to Excel configuration file")
	flag.Parse()

	// Validate arguments
	if *excelConfig == "" {
		fmt.Println("Usage: scheduler.exe -excel <config.xlsx>")
		fmt.Println("\nExample:")
		fmt.Println("  scheduler.exe -excel C:\\Projects\\scheduler_config.xlsx")
		os.Exit(1)
	}

	// Check if config file exists
	if _, err := os.Stat(*excelConfig); os.IsNotExist(err) {
		fmt.Printf("❌ Error: Config file not found\n")
		fmt.Printf("   Path: %s\n", *excelConfig)
		os.Exit(1)
	}

	// Load configuration from Excel
	fmt.Printf("📋 Loading configuration from: %s\n", filepath.Base(*excelConfig))
	cfg, err := config.LoadConfig(*excelConfig)
	if err != nil {
		fmt.Printf("❌ Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Display configuration summary
	fmt.Printf("✅ Configuration loaded successfully\n")
	fmt.Printf("   WorkDir: %s\n", cfg.WorkDir)
	fmt.Println()

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		fmt.Printf("❌ Invalid configuration: %v\n", err)
		os.Exit(1)
	}

	// Get enabled tasks
	enabledTasks := cfg.GetEnabledTasks()
	if len(enabledTasks) == 0 {
		fmt.Println("⚠️  No enabled tasks found in configuration")
		os.Exit(0)
	}

	fmt.Printf("📊 Found %d enabled task(s):\n", len(enabledTasks))
	for i, task := range enabledTasks {
		fmt.Printf("   %d. %s, %s\n", i+1, task.ID, task.TaskName)
	}
	fmt.Println()

	// Setup logging
	logDir := filepath.Join(cfg.WorkDir, "0_scheduler")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		fmt.Printf("⚠️  Warning: Failed to create log directory: %v\n", err)
	}

	logFile := filepath.Join(logDir, fmt.Sprintf("scheduler_%s.log",
		time.Now().Format("20060102_150405")))

	f, err := os.OpenFile(logFile, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		fmt.Printf("⚠️  Warning: Failed to create log file: %v\n", err)
	} else {
		defer f.Close()
		log.SetOutput(f)
		log.Printf("=== Scheduler Started ===")
		log.Printf("Config: %s", *excelConfig)
		log.Printf("WorkDir: %s", cfg.WorkDir)
		log.Printf("Tasks: %d enabled", len(enabledTasks))
	}

	// Create executor
	exec, err := executor.NewExecutor(cfg.WorkDir)
	if err != nil {
		fmt.Printf("❌ Failed to create executor: %v\n", err)
		log.Printf("ERROR: Failed to create executor: %v", err)
		os.Exit(1)
	}

	// Execute all tasks
	fmt.Println("🚀 Starting task execution...")
	fmt.Println(strings.Repeat("=", 60))
	startTime := time.Now()
	results := exec.ExecuteAll(enabledTasks)

	// Calculate summary
	duration := time.Since(startTime)
	successCount := 0
	failedTasks := []string{}

	for _, r := range results {
		if r.Success {
			successCount++
		} else {
			failedTasks = append(failedTasks, r.TaskID)
		}
	}

	// Display summary
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("\n📈 Execution Summary:")
	fmt.Printf("   Total Tasks:     %d\n", len(results))
	fmt.Printf("   ✅ Successful:   %d\n", successCount)
	fmt.Printf("   ❌ Failed:       %d\n", len(results)-successCount)
	fmt.Printf("   ⏱️  Duration:     %.2f seconds\n", duration.Seconds())

	if len(failedTasks) > 0 {
		fmt.Println("\n⚠️  Failed Tasks:")
		for _, taskID := range failedTasks {
			fmt.Printf("   - %s\n", taskID)
		}
	}

	// Log summary
	if f != nil {
		log.Printf("=== Execution Summary ===")
		log.Printf("Total: %d | Success: %d | Failed: %d | Duration: %.2fs",
			len(results), successCount, len(results)-successCount, duration.Seconds())
		if len(failedTasks) > 0 {
			log.Printf("Failed tasks: %v", failedTasks)
		}
		log.Printf("=== Scheduler Finished ===")
	}

	fmt.Printf("\n📝 Log file: %s\n", logFile)

	// Exit with appropriate code
	if successCount < len(results) {
		fmt.Println("\n❌ Scheduler completed with errors")
		os.Exit(1)
	}

	fmt.Println("\n✅ All tasks completed successfully")
	os.Exit(0)
}

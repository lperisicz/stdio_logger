package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
)

func relay(src io.Reader, dst io.Writer, label string, logger *log.Logger, done chan struct{}) {
	scanner := bufio.NewScanner(src)
	for scanner.Scan() {
		line := scanner.Text()
		logger.Printf("[%s] %s", label, line)
		_, err := fmt.Fprintln(dst, line)
		if err != nil {
			logger.Printf("Error writing to destination in %s: %v", label, err)
			break
		}
	}
	if err := scanner.Err(); err != nil {
		logger.Printf("Error reading from source in %s: %v", label, err)
	}
	done <- struct{}{}
}

func main() {
	// Parse flags
	logPath := flag.String("log", "", "File path for logging A↔B communication")
	flag.Parse()

	if *logPath == "" || flag.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "Usage: middleman --log <logfile> <real-command> [args...]")
		os.Exit(1)
	}

	// Open log file
	logFile, err := os.OpenFile(*logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to open log file: %v\n", err)
		os.Exit(1)
	}
	defer logFile.Close()
	logger := log.New(logFile, "", log.LstdFlags)

	// Start real command
	realCmd := exec.Command(flag.Arg(0), flag.Args()[1:]...)

	childIn, err := realCmd.StdinPipe()
	if err != nil {
		logger.Fatalf("Failed to get stdin pipe: %v", err)
	}

	childOut, err := realCmd.StdoutPipe()
	if err != nil {
		logger.Fatalf("Failed to get stdout pipe: %v", err)
	}

	realCmd.Stderr = os.Stderr // Optional: let stderr go through normally

	if err := realCmd.Start(); err != nil {
		logger.Fatalf("Failed to start command: %v", err)
	}

	// Relay with logging
	done := make(chan struct{}, 2)
	go relay(os.Stdin, childIn, "A→B", logger, done)
	go relay(childOut, os.Stdout, "B→A", logger, done)

	// Wait for both directions to finish
	<-done
	<-done

	if err := realCmd.Wait(); err != nil {
		logger.Printf("Child exited with error: %v", err)
	}
}

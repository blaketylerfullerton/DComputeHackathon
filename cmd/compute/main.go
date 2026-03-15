package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/blakefullerton/dcompute/internal/models"
	"github.com/spf13/cobra"
)

var apiURL string

func main() {
	root := &cobra.Command{
		Use:   "compute",
		Short: "DCompute CLI - submit and manage serverless compute jobs",
	}

	root.PersistentFlags().StringVar(&apiURL, "api", envOrDefault("DCOMPUTE_API", "http://localhost:8080"), "API server URL")

	root.AddCommand(submitCmd(), statusCmd(), logsCmd())

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func submitCmd() *cobra.Command {
	var filePath string
	var image string
	var command string

	cmd := &cobra.Command{
		Use:   "submit",
		Short: "Submit a compute job",
		RunE: func(cmd *cobra.Command, args []string) error {
			var code string
			if filePath != "" {
				data, err := os.ReadFile(filePath)
				if err != nil {
					return fmt.Errorf("read file: %w", err)
				}
				code = string(data)
			}

			if image == "" {
				image = "python:3.11"
			}
			if command == "" && filePath != "" {
				command = "python script"
			}

			req := models.SubmitRequest{
				Image:   image,
				Command: command,
				Code:    code,
			}

			body, _ := json.Marshal(req)
			resp, err := http.Post(apiURL+"/jobs", "application/json", bytes.NewReader(body))
			if err != nil {
				return fmt.Errorf("request failed: %w", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusCreated {
				respBody, _ := io.ReadAll(resp.Body)
				return fmt.Errorf("server returned %d: %s", resp.StatusCode, respBody)
			}

			var result models.SubmitResponse
			if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
				return fmt.Errorf("decode response: %w", err)
			}

			fmt.Printf("Job submitted: %s\n", result.JobID)
			return nil
		},
	}

	cmd.Flags().StringVarP(&filePath, "file", "f", "", "Path to code file")
	cmd.Flags().StringVarP(&image, "image", "i", "python:3.11", "Container image")
	cmd.Flags().StringVarP(&command, "command", "c", "", "Command to execute")

	return cmd
}

func statusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status [job_id]",
		Short: "Check job status",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := http.Get(apiURL + "/jobs/" + args[0])
			if err != nil {
				return fmt.Errorf("request failed: %w", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode == http.StatusNotFound {
				return fmt.Errorf("job not found")
			}

			var result models.StatusResponse
			if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
				return fmt.Errorf("decode response: %w", err)
			}

			fmt.Printf("Status: %s\n", result.Status)
			if result.Result != "" {
				fmt.Printf("Result: %s\n", result.Result)
			}
			return nil
		},
	}
}

func logsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logs [job_id]",
		Short: "Get job logs",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := http.Get(apiURL + "/jobs/" + args[0] + "/logs")
			if err != nil {
				return fmt.Errorf("request failed: %w", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode == http.StatusNotFound {
				return fmt.Errorf("job not found")
			}

			var result models.LogsResponse
			if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
				return fmt.Errorf("decode response: %w", err)
			}

			if result.Logs == "" {
				fmt.Println("(no logs yet)")
			} else {
				fmt.Print(result.Logs)
			}
			return nil
		},
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

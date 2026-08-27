package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type ScrapeError struct {
	ProductURL string `json:"product_url"`
	Reason     string `json:"reason"`
}

type RunReport struct {
	StartTime      string `json:"start_time"`
	Duration       string `json:"duration"`
	PagesFetched   int    `json:"pages_fetched"`
	CacheHits      int    `json:"cache_hits"`
	ValidRecords   int    `json:"valid_records"`
	InvalidRecords int    `json:"invalid_records"`
	FailedPages    int    `json:"failed_pages"`
}

func saveJSON(filename string, data interface{}) error {
	file, err := os.Create(filename)

	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}

	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(data); err != nil {
		return fmt.Errorf("failed to write json: %w", err)
	}

	return nil
}
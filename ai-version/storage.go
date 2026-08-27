package main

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

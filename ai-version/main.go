package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const (
	startURL     = "https://books.toscrape.com/"
	cacheDir     = "../cache"
	outputDir    = "../output/ai-version"
	userAgent    = "FlyRankInternship-A9/1.0"
	requestDelay = 500 * time.Millisecond
)

type Book struct {
	Title            string  `json:"title"`
	ProductURL       string  `json:"product_url"`
	PriceText        string  `json:"price_text"`
	PriceGBP         float64 `json:"price_gbp"`
	AvailabilityText string  `json:"availability_text"`
	RatingText       string  `json:"rating_text"`
	Description      string  `json:"description,omitempty"`
	SourcePage       string  `json:"source_page"`
	FetchedAt        string  `json:"fetched_at"`
}

type ScrapeResult struct {
	Books        []Book
	Errors       []ScrapeError
	PagesFetched int
	CacheHits    int
	FailedPages  int
	InvalidBooks int
}

func main() {
	startTime := time.Now()

	fmt.Println("starting ai scraper...")

	result := ScrapeResult{
		Books:  make([]Book, 0),
		Errors: make([]ScrapeError, 0),
	}

	currentURL := startURL
	bookSources := make(map[string]string)

	for pageNumber := 1; pageNumber <= 3; pageNumber++ {
		fmt.Println("processing catalogue page:", pageNumber)
		fmt.Println("url:", currentURL)

		doc, fromCache, err := fetchPage(currentURL)

		if fromCache {
			result.CacheHits++
		}

		if err != nil {
			fmt.Println("failed to fetch catalogue page:", err)

			result.Errors = append(result.Errors, ScrapeError{
				ProductURL: currentURL,
				Reason:     err.Error(),
			})

			result.FailedPages++
			continue
		}

		result.PagesFetched++

		doc.Find("article.product_pod h3 a").Each(
			func(index int, selection *goquery.Selection) {
				href, exists := selection.Attr("href")

				if !exists {
					return
				}

				baseURL, err := url.Parse(currentURL)

				if err != nil {
					return
				}

				bookURL, err := baseURL.Parse(href)

				if err != nil {
					return
				}

				bookSources[bookURL.String()] = currentURL
			},
		)

		nextURL, exists := findNextPage(doc, currentURL)

		if !exists {
			break
		}

		currentURL = nextURL
	}

	fmt.Println()
	fmt.Println("catalogue pages:", result.PagesFetched)
	fmt.Println("unique books:", len(bookSources))
	fmt.Println()
	fmt.Println("starting book extraction...")

	for productURL, sourcePage := range bookSources {
		fmt.Println("scraping:", productURL)

		doc, fromCache, err := fetchPage(productURL)

		if fromCache {
			result.CacheHits++
		}

		if err != nil {
			fmt.Println("failed:", err)

			result.Errors = append(result.Errors, ScrapeError{
				ProductURL: productURL,
				Reason:     err.Error(),
			})

			result.FailedPages++
			continue
		}

		book := extractBook(doc, productURL, sourcePage)

		if err := validateBook(book); err != nil {
			fmt.Println("invalid book:", err)

			result.Errors = append(result.Errors, ScrapeError{
				ProductURL: productURL,
				Reason:     err.Error(),
			})

			result.InvalidBooks++
			continue
		}

		result.Books = append(result.Books, book)
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		fmt.Println("failed to create output directory:", err)
		return
	}

	if err := saveJSON(
		filepath.Join(outputDir, "books.json"),
		result.Books,
	); err != nil {
		fmt.Println("failed to save books:", err)
		return
	}

	if err := saveJSON(
		filepath.Join(outputDir, "errors.json"),
		result.Errors,
	); err != nil {
		fmt.Println("failed to save errors:", err)
		return
	}

	report := RunReport{
		StartTime:      startTime.UTC().Format(time.RFC3339),
		Duration:       time.Since(startTime).String(),
		PagesFetched:   result.PagesFetched,
		CacheHits:      result.CacheHits,
		ValidRecords:   len(result.Books),
		InvalidRecords: result.InvalidBooks,
		FailedPages:    result.FailedPages,
	}

	if err := saveJSON(
		filepath.Join(outputDir, "run-report.json"),
		report,
	); err != nil {
		fmt.Println("failed to save report:", err)
		return
	}

	fmt.Println()
	fmt.Println("valid records:", len(result.Books))
	fmt.Println("invalid records:", result.InvalidBooks)
	fmt.Println("failed pages:", result.FailedPages)
	fmt.Println("ai scraper finished")
}

func fetchPage(pageURL string) (*goquery.Document, bool, error) {
	cacheFile := cachePath(pageURL)

	if file, err := os.Open(cacheFile); err == nil {
		defer file.Close()

		doc, err := goquery.NewDocumentFromReader(file)

		if err != nil {
			return nil, true, err
		}

		return doc, true, nil
	}

	doc, err := requestPage(pageURL)

	if err != nil {
		return nil, false, err
	}

	if err := savePageToCache(pageURL, doc); err != nil {
		return doc, false, nil
	}

	return doc, false, nil
}

func requestPage(pageURL string) (*goquery.Document, error) {
	var lastErr error

	for attempt := 1; attempt <= 2; attempt++ {
		if attempt > 1 {
			time.Sleep(time.Second)
		}

		if attempt == 1 {
			time.Sleep(requestDelay)
		}

		client := &http.Client{
			Timeout: 10 * time.Second,
		}

		request, err := http.NewRequest(
			http.MethodGet,
			pageURL,
			nil,
		)

		if err != nil {
			return nil, err
		}

		request.Header.Set("User-Agent", userAgent)

		response, err := client.Do(request)

		if err != nil {
			lastErr = err
			continue
		}

		body, readErr := io.ReadAll(response.Body)
		response.Body.Close()

		if readErr != nil {
			lastErr = readErr
			continue
		}

		if response.StatusCode == http.StatusForbidden ||
			response.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf(
				"unexpected status: %s",
				response.Status,
			)
		}

		if response.StatusCode >= 500 && response.StatusCode <= 599 {
			lastErr = fmt.Errorf(
				"server error: %s",
				response.Status,
			)
			continue
		}

		if response.StatusCode != http.StatusOK {
			return nil, fmt.Errorf(
				"unexpected status: %s",
				response.Status,
			)
		}

		doc, err := goquery.NewDocumentFromReader(
			strings.NewReader(string(body)),
		)

		if err != nil {
			return nil, err
		}

		return doc, nil
	}

	return nil, lastErr
}

func savePageToCache(pageURL string, doc *goquery.Document) error {
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return err
	}

	filename := cachePath(pageURL)

	html, err := goquery.OuterHtml(doc.Selection)
	if err != nil {
		return err
	}

	return os.WriteFile(
		filename,
		[]byte(html),
		0644,
	)
}

func cachePath(pageURL string) string {
	parsed, err := url.Parse(pageURL)

	if err != nil {
		return filepath.Join(cacheDir, "invalid.html")
	}

	name := strings.Trim(parsed.Path, "/")
	name = strings.ReplaceAll(name, "/", "-")

	if name == "" {
		name = "catalogue-page-1"
	}

	return filepath.Join(cacheDir, name+".html")
}

func findNextPage(
	doc *goquery.Document,
	currentURL string,
) (string, bool) {
	nextLink := doc.Find("li.next a").First()

	href, exists := nextLink.Attr("href")

	if !exists {
		return "", false
	}

	baseURL, err := url.Parse(currentURL)

	if err != nil {
		return "", false
	}

	nextURL, err := baseURL.Parse(href)

	if err != nil {
		return "", false
	}

	return nextURL.String(), true
}

func extractBook(
	doc *goquery.Document,
	productURL string,
	sourcePage string,
) Book {
	title := strings.TrimSpace(
		doc.Find("div.product_main h1").Text(),
	)

	priceText := strings.TrimSpace(
		doc.Find("div.product_main p.price_color").Text(),
	)

	priceGBP, _ := parsePrice(priceText)

	availability := strings.TrimSpace(
		doc.Find("div.product_main p.availability").Text(),
	)

	rating := ""

	ratingClass, exists := doc.Find(
		"div.product_main p.star-rating",
	).Attr("class")

	if exists {
		parts := strings.Fields(ratingClass)

		if len(parts) > 1 {
			rating = parts[1]
		}
	}

	description := strings.TrimSpace(
		doc.Find("#product_description").Next().Text(),
	)

	return Book{
		Title:            title,
		ProductURL:       productURL,
		PriceText:        priceText,
		PriceGBP:         priceGBP,
		AvailabilityText: availability,
		RatingText:       rating,
		Description:      description,
		SourcePage:       sourcePage,
		FetchedAt:        time.Now().UTC().Format(time.RFC3339),
	}
}

func parsePrice(priceText string) (float64, error) {
	priceText = strings.TrimSpace(priceText)
	priceText = strings.TrimPrefix(priceText, "£")

	return strconv.ParseFloat(priceText, 64)
}

func validateBook(book Book) error {
	if strings.TrimSpace(book.Title) == "" {
		return fmt.Errorf("title is required")
	}

	if strings.TrimSpace(book.ProductURL) == "" {
		return fmt.Errorf("product_url is required")
	}

	parsedURL, err := url.Parse(book.ProductURL)

	if err != nil {
		return fmt.Errorf("invalid product_url")
	}

	if parsedURL.Scheme != "https" {
		return fmt.Errorf("product_url must start with https://")
	}

	if strings.TrimSpace(book.PriceText) == "" {
		return fmt.Errorf("price_text is required")
	}

	if book.PriceGBP < 0 {
		return fmt.Errorf("price_gbp cannot be negative")
	}

	if strings.TrimSpace(book.AvailabilityText) == "" {
		return fmt.Errorf("availability_text is required")
	}

	if strings.TrimSpace(book.RatingText) == "" {
		return fmt.Errorf("rating_text is required")
	}

	if strings.TrimSpace(book.SourcePage) == "" {
		return fmt.Errorf("source_page is required")
	}

	if strings.TrimSpace(book.FetchedAt) == "" {
		return fmt.Errorf("fetched_at is required")
	}

	return nil
}

func saveJSON(filename string, data interface{}) error {
	file, err := os.Create(filename)

	if err != nil {
		return err
	}

	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	return encoder.Encode(data)
}

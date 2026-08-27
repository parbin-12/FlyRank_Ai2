package main

import (
	
	"fmt"
	"net/http"
	"net/url"

	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const (
	startURL = "https://books.toscrape.com/"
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



func main() {
	startTime := time.Now()

	fmt.Println("Starting catalogue discovery...")

	currentURL := startURL

	pages := make([]string, 0)
	bookSources := make(map[string]string)

	failedPages := 0

	for pageNumber := 1; pageNumber <= 3; pageNumber++ {

		fmt.Println("Processing catalogue page:", pageNumber)
		fmt.Println("URL:", currentURL)

		doc, err := fetchPage(currentURL)

		if err != nil {
			fmt.Println("Failed to fetch page:", err)
			failedPages++
			continue
		}

		pages = append(pages, currentURL)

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

		time.Sleep(500 * time.Millisecond)
	}

	fmt.Println()
	fmt.Println("Catalogue pages discovered:", len(pages))
	fmt.Println("Unique book URLs discovered:", len(bookSources))

	fmt.Println()
	fmt.Println("Starting book extraction...")

	books := make([]Book, 0, len(bookSources))
	errorsFound := make([]ScrapeError, 0)

	for productURL, sourcePage := range bookSources {

		fmt.Println("Scraping:", productURL)

		doc, err := fetchPage(productURL)

		if err != nil {
			fmt.Println("Failed to fetch book:", err)

			errorsFound = append(errorsFound, ScrapeError{
				ProductURL: productURL,
				Reason:     err.Error(),
			})

			failedPages++
			continue
		}

		book := extractBook(
			doc,
			productURL,
			sourcePage,
		)

		err = validateBook(book)

		if err != nil {
			fmt.Println("Invalid book:", err)

			errorsFound = append(errorsFound, ScrapeError{
				ProductURL: productURL,
				Reason:     err.Error(),
			})

			continue
		}

		books = append(books, book)

		fmt.Println("Title:", book.Title)
		fmt.Println("Price:", book.PriceText)
		fmt.Println("Price GBP:", book.PriceGBP)
		fmt.Println("Rating:", book.RatingText)
		fmt.Println()

		time.Sleep(500 * time.Millisecond)
	}

	fmt.Println()
	fmt.Println("Books extracted:", len(books))
	fmt.Println("Invalid books:", len(errorsFound))

	err := saveJSON("output/books.json", books)

	if err != nil {
		fmt.Println("Failed to save books:", err)
		return
	}

	err = saveJSON("output/errors.json", errorsFound)

	if err != nil {
		fmt.Println("Failed to save errors:", err)
		return
	}

	report := RunReport{
		StartTime:      startTime.UTC().Format(time.RFC3339),
		Duration:       time.Since(startTime).String(),
		PagesFetched:   len(pages),
		CacheHits:      0,
		ValidRecords:   len(books),
		InvalidRecords: len(errorsFound),
		FailedPages:    failedPages,
	}

	err = saveJSON("output/run-report.json", report)

	if err != nil {
		fmt.Println("Failed to save run report:", err)
		return
	}

	fmt.Println()
	fmt.Println("Books saved to output/books.json")
	fmt.Println("Errors saved to output/errors.json")
	fmt.Println("Run report saved to output/run-report.json")
}

func fetchPage(pageURL string) (*goquery.Document, error) {

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	for attempt := 1; attempt <= 2; attempt++ {

		request, err := http.NewRequest(
			http.MethodGet,
			pageURL,
			nil,
		)

		if err != nil {
			return nil, err
		}

		request.Header.Set(
			"User-Agent",
			"FlyRankInternship-A9/1.0",
		)

		response, err := client.Do(request)

		if err != nil {

			if attempt == 1 {
				fmt.Println("Request failed, retrying:", pageURL)
				time.Sleep(1 * time.Second)
				continue
			}

			return nil, err
		}

		if response.StatusCode == http.StatusForbidden ||
			response.StatusCode == http.StatusNotFound {

			response.Body.Close()

			return nil, fmt.Errorf(
				"unexpected status: %s",
				response.Status,
			)
		}

		if response.StatusCode >= 500 &&
			response.StatusCode <= 599 {

			response.Body.Close()

			if attempt == 1 {
				fmt.Println("Server error, retrying:", pageURL)
				time.Sleep(1 * time.Second)
				continue
			}

			return nil, fmt.Errorf(
				"unexpected status: %s",
				response.Status,
			)
		}

		if response.StatusCode != http.StatusOK {

			response.Body.Close()

			return nil, fmt.Errorf(
				"unexpected status: %s",
				response.Status,
			)
		}

		doc, err := goquery.NewDocumentFromReader(response.Body)

		response.Body.Close()

		if err != nil {
			return nil, err
		}

		return doc, nil
	}

	return nil, fmt.Errorf("request failed after retry")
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

	price := strings.TrimSpace(
		doc.Find("div.product_main p.price_color").Text(),
	)

	priceGBP, err := parsePrice(price)

	if err != nil {
		priceGBP = -1
	}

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
		PriceText:        price,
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

	return nil
}


# ai rematch prompt

build a web scraper in go for books.toscrape.com.

the scraper should process only the first three catalogue pages by following
the catalogue's own next links. it should not hardcode the 60 book urls.

the scraper should discover every book link from the catalogue pages and
convert relative links into absolute urls using Go's net/url package.

for every discovered book, open its detail page and collect these raw fields:

- title
- product_url
- price_text
- availability_text
- rating_text
- description
- source_page
- fetched_at

keep price_text exactly as it appears on the page, but also create a numeric
price_gbp field as a float64.

use the absolute product_url as the identity of a book. duplicate product
urls must not create duplicate records.

create a schema for the cleaned record and validate every record before
storing it.

the required fields are:

- title: string
- product_url: string
- price_text: string
- price_gbp: number
- availability_text: string
- rating_text: string
- source_page: string
- fetched_at: string

description is optional.

product_url must be an absolute https url.

price_gbp must be a valid non-negative number.

if a record fails validation, do not store it in books.json. store the failed
record's url and the reason in errors.json.

valid records must be written to output/books.json.

running the scraper multiple times must not create duplicate records.
books.json must contain exactly 60 unique books after every normal run.

the scraper must use a local cache for downloaded html pages.

if a page exists in the cache, read the cached html instead of making a real
request.

cached pages must not require the network delay.

every real request must:

- use an identifying user-agent
- have a 10 second timeout
- check the http status code
- wait at least 500 milliseconds between real requests

if a request times out or returns a 5xx response, wait and retry once.

do not retry 403 responses.

do not retry 404 responses.

if one book page fails, log the failure and continue processing the remaining
books.

one broken book page must not stop the complete scraper.

create output/run-report.json containing:

- start_time
- duration
- pages_fetched
- cache_hits
- valid_records
- invalid_records
- failed_pages

the scraper should finish successfully even if one book page fails.

the implementation should be written in Go and should be easy to understand.

keep the scraping code separate from storage and validation code where useful.

the program should be runnable with:

go run ./src

do not use a browser or javascript rendering. the required data is already
present in the html returned by the server.

do not bypass authentication, paywalls, robots restrictions, or access
controls.

use only the information needed for the assignment.
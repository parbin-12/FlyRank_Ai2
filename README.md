# books scraper

a small web scraper written in go for collecting book information from books.toscrape.com.

## target classification

target type: static public website

target: https://books.toscrape.com/

the scraper processes exactly the first three catalogue pages.

the catalogue pages are discovered by following the website's own next link.

expected result:

- 3 catalogue pages
- 60 unique book urls
- 60 valid book records

## language

the scraper is written in go.

## how to run

from the project root:

```bash
go run ./src
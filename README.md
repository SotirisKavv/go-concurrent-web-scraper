# Concurrent Web Scraper — Worker pools and HTML parsing in Go

A high-performance web scraper using Go's concurrency primitives to fetch and analyze multiple web pages simultaneously. Demonstrates advanced goroutine patterns, worker pools, and concurrent data processing.

Quick links:
- Entrypoint: `scraper.go`
- URL samples: `urls/urls.txt`

---

## 🚀 What is this?

A concurrent web scraper that extracts HTML titles from multiple URLs using worker pools and channels. Showcases Go's concurrency model with controlled parallelism, error handling, and efficient resource management.

---

## ✨ Features

- **Concurrent Processing:** Worker pool pattern with configurable concurrency (5 workers)
- **HTML Parsing:** Title extraction from web pages using `golang.org/x/net/html`
- **Batch Processing:** Process URLs from command line or file input
- **Retry Logic:** Exponential backoff for failed requests
- **Resource Management:** Controlled goroutines and proper cleanup

---

## 🦄 Go Skills Demonstrated

- **Worker Pool Pattern:** Fixed number of worker goroutines for controlled concurrency
- **Channels:** Job distribution and result collection with buffered channels
- **WaitGroups:** Synchronization of concurrent operations
- **HTTP Clients:** Concurrent web requests with timeouts
- **HTML Parsing:** DOM traversal and content extraction
- **Error Handling:** Graceful failures and retry mechanisms

---

## 🎯 Learning Objectives

This project demonstrates:
- **Advanced Concurrency:** Worker pools and channel-based communication
- **Performance Optimization:** Controlled parallelism for high-throughput processing
- **Web Scraping:** HTTP client usage and HTML parsing techniques
- **Resource Management:** Goroutine lifecycle and proper synchronization
---

## 🛠️ Usage

```powershell
# Scrape individual URLs
go run scraper.go example.com golang.org github.com

# Scrape URLs from file (one URL per line)
go run scraper.go urls.txt

# Example output:
# [+] https://golang.org - The Go Programming Language
# [+] https://github.com - GitHub: Let's build from here
# [-] https://invalid.url - dial tcp: lookup invalid.url: no such host
```

---

## Folder map

- `scraper.go`: Worker pool, HTTP fetch, HTML parsing
- `urls/urls.txt`: Example URLs list


## Next steps (ideas)

- Respect robots.txt and rate limiting
- Add output formats (CSV/JSON) for scraped metadata
- Add retries with jitter and user‑agent rotation


**Author:** IAmSotiris

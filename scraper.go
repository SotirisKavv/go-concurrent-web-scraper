package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"strings"

	"sync"
	"time"

	"golang.org/x/net/html"
)

const (
	requestTimeout = 5 * time.Second
	maxRetries     = 3
	workers        = 5
	delay          = 500 * time.Millisecond
	initBackoff    = 500 * time.Millisecond
)

type Result struct {
	Url   string
	Title string
	Error error
}

func main() {

	if len(os.Args) < 2 {
		fmt.Println("Usage:\n\tgo run scraper.go <file.txt>\n\tor\n\tgo run scraper.go [url.com...]")
		os.Exit(0)
	}

	args := os.Args[1:]

	urls, err := parseArguments(args)
	if err != nil {
		fmt.Printf("Error: %v", err)
		os.Exit(0)
	}

	jobs := make(chan string)
	results := make(chan Result)
	var wg sync.WaitGroup

	for range workers {
		wg.Add(1)
		//	Worker Goroutine
		go worker(jobs, results, &wg)
	}

	//	Job Feeder Goroutine
	go func() {
		for _, url := range urls {
			jobs <- url
		}
		close(jobs)
	}()

	//	Result Handler Goroutine
	go func() {
		for result := range results {
			handleResult(result)
		}
	}()

	wg.Wait()
	close(results)
}

func parseArguments(args []string) ([]string, error) {
	var urls []string
	for _, arg := range args {
		if _, err := os.Stat(arg); err == nil {
			fileUrls, err := readFromFile(arg)
			if err != nil {
				return nil, err
			}
			urls = append(urls, fileUrls...)
		} else {
			urls = append(urls, arg)
		}
	}

	return urls, nil
}

func readFromFile(file string) ([]string, error) {
	var urls []string
	f, err := os.Open(file)
	if err != nil {
		return nil, fmt.Errorf("Error opening file %s\n", file)
	}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		urls = append(urls, scanner.Text())
	}

	if len(urls) == 0 {
		return nil, fmt.Errorf("No URLs were found in the file %s\n", file)
	}

	return urls, nil
}

func worker(jobs <-chan string, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	client := &http.Client{Timeout: requestTimeout}

	for job := range jobs {
		time.Sleep(delay)
		results <- scrapeTitle(client, job)
	}
}

func scrapeTitle(client *http.Client, url string) Result {
	var err error
	backoff := initBackoff
	for range maxRetries {
		res := fetchTitle(client, url)
		err = res.Error
		if err == nil {
			return res
		}
		time.Sleep(backoff)
		backoff *= 2
	}

	return Result{Url: url, Error: fmt.Errorf("failed after retries: %w", err)}
}

func fetchTitle(client *http.Client, url string) Result {

	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = "https://" + url
	}

	resp, err := client.Get(url)
	if err != nil {
		return Result{
			Url:   url,
			Error: err,
		}
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Result{
			Url:   url,
			Error: fmt.Errorf("Error: Status code %d", resp.StatusCode),
		}
	}

	doc, err := html.Parse(resp.Body)
	if err != nil {
		return Result{
			Url:   url,
			Error: err,
		}
	}

	title := extractTitle(doc)
	return Result{
		Url:   url,
		Title: title,
	}
}

func extractTitle(doc *html.Node) string {
	var title string
	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "title" {
			if n.FirstChild != nil {
				title = n.FirstChild.Data
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(doc)
	if title == "" {
		title = "<no title found>"
	}
	return title
}

func handleResult(result Result) {
	if result.Error != nil {
		fmt.Printf("[-] %s - %v\n", result.Url, result.Error)
	} else {
		fmt.Printf("[+] %s - %v\n", result.Url, result.Title)
	}
}

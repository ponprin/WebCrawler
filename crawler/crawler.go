package crawler

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
)

var mtx sync.Mutex
var visitedURLs sync.Map

func Parse(baseUrl string) (string, error) {
	newUrl, err := url.Parse(baseUrl)
	if err != nil {
		return "", err
	}
	baseUrl = newUrl.String()
	return baseUrl, nil
}
func Crawl(baseUrl string, url string, currentDepth int, maxDepth int) error {
	if currentDepth > maxDepth {
		return nil
	}
	if _, loaded := visitedURLs.LoadOrStore(url, true); loaded {
		return nil
	}
	baseUrl, err := Parse(baseUrl)
	if err != nil {
		fmt.Println("cant parse url into string")
	}
	fmt.Printf("%sCrawling: %s (depth %d/%d)\n", strings.Repeat("  ", currentDepth), url, currentDepth, maxDepth)
	links, err := extractLinks(baseUrl, url)
	if err != nil {
		return err
	}
	linkCount := 0
	maxConcurrent := 3
	//fmt.Printf("%sFound %d links\n", strings.Repeat("  ", currentDepth), len(links))
	fmt.Printf("Found %d links\n", len(links))
	var wg sync.WaitGroup
	for text, link := range links {
		if linkCount >= maxConcurrent {
			fmt.Println("...", len(links)-linkCount, " more")
			break
		}
		linkCount++
		fmt.Print(text, "		", link, "\n")
		wg.Add(1)
		go func(l string) {
			defer wg.Done()
			time.Sleep(100 * time.Millisecond)
			Crawl(baseUrl, l, currentDepth+1, maxDepth)
		}(link)

	}
	wg.Wait()
	return nil
}
func extractLinks(baseURL string, url string) (map[string]string, error) {
	doc, err := fetchHTML(url)
	if err != nil {
		return nil, err
	}
	links := make(map[string]string)

	doc.Find("a").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if exists {
			href = normalizeURL(href, baseURL)
			text := strings.TrimSpace(s.Text())
			text = strings.ReplaceAll(text, "\n", "")
			if isValidLink(href) {
				links[text] = href
			}
		}
	})
	return links, nil
	// htmlContent, err := io.ReadAll(resp.Body)
	// if err != nil {
	// 	fmt.Println("cant read resp body")
	// }
	// html.Parse()
}

func toAbsoluteURL(url string, link string) string {
	if strings.HasPrefix(link, "https://") {
		return link
	}
	if strings.HasPrefix(link, "/") {
		link = url + link[0:]
	}
	if strings.Contains(link, "../") {
		link = strings.ReplaceAll(link, "../", "")
		link = url + link
	}
	if !strings.HasPrefix(link, "https://") && !strings.Contains(link, "../") && !strings.Contains(link, "../") {
		link = url + link
	}
	return link
}
func normalizeURL(href, base string) string {
	parsed, err := url.Parse(href)
	if err != nil {
		return ""
	}

	baseParsed, err := url.Parse(base)
	if err != nil {
		return ""
	}
	absoluteURL := baseParsed.ResolveReference(parsed)
	if absoluteURL.Scheme != "http" && absoluteURL.Scheme != "https" {
		return ""
	}

	return absoluteURL.String()
}
func fetchHTML(url string) (*goquery.Document, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("status code error: %d %s", resp.StatusCode, resp.Status)
	}
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}
	return doc, nil
}

func isValidLink(href string) bool {
	if strings.HasPrefix(href, "https://") {
		return true
	}
	if href == "" {
		return false
	}
	if href == "#" || strings.HasPrefix(href, "#") {
		return false
	}
	if strings.HasPrefix(href, "javascript:") {
		return false
	}
	if strings.HasPrefix(href, "mailto:") || strings.HasPrefix(href, "tel:") {
		return false
	}
	if strings.HasPrefix(href, "data:") {
		return false
	}

	return true
}

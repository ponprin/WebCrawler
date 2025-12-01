package main

import (
	"flag"
	"fmt"
	"web-crawler/crawler"
)

func main() {
	url := flag.String("url", "https://books.toscrape.com/index.html", "URL для начала обхода")
	depth := flag.Int("depth", 2, "Глубина обхода")
	flag.Parse()

	if err := crawler.Crawl(*url, *url, 0, *depth); err != nil {
		fmt.Println(err)
	}
	//link := "https://books.toscrape.com/"
	//crawler.Crawl("https://example.com/", 0, 2)
}

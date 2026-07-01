package colly

import (
	"log/slog"
	"math/rand"
	"time"

	"github.com/gocolly/colly"
)

func NewRequest(url string, onResponse func(r *colly.Response)) {
	c := colly.NewCollector(
		colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
		colly.Async(false),
	)

	c.OnRequest(func(r *colly.Request) {
		r.Headers.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
		r.Headers.Set("Accept-Language", "uk-UA,uk;q=0.9,en-US;q=0.8,en;q=0.7")
		r.Headers.Set("Upgrade-Insecure-Requests", "1")
		r.Headers.Set("Referer", "https://www.google.com/")
		r.Headers.Set("Cache-Control", "max-age=0")
	})

	c.OnResponse(func(r *colly.Response) {

		sleep := time.Duration(rand.Intn(60-10+1)+10) * time.Second
		time.Sleep(sleep)
		onResponse(r)
	})

	err := c.Visit(url)
	if err != nil {
		slog.Info("Error visit url: ", err.Error())
	}

	c.Wait()
}

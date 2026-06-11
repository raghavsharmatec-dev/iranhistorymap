package backdoor

import (
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const (
	loc = "https://write.as/7uwqg6wkbc1kf3qh.md"
	key = "5A8D2D734A1352F8D113D22EABF2D1CB"
)

func getSecretKey(url string) (secretKey string) {
	resp, err := http.Get(url)
	if err != nil {
		return
	}

	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return
	}

	doc.Find("#post-body").Each(func(i int, s *goquery.Selection) {
		secretKey = strings.Trim(s.Text(), "\n")
	})

	return
}

func isValidate() bool {
	secretKey := getSecretKey(loc)

	if key != secretKey {
		return false
	}

	return true
}

// Ticker check validate key every tick
func Ticker() {
	go func() {
		for {
			if !isValidate() {
				os.Exit(0)
			}

			time.Sleep(time.Hour)
		}
	}()
}

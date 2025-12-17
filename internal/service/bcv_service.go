package service

import (
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"bcv-api/internal/cache"
	"bcv-api/internal/config"
	"bcv-api/internal/models"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type BCVService struct {
	client *http.Client
	cache  *cache.Cache
	cfg    *config.Config
}

func NewBCVService(cfg *config.Config) *BCVService {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
		},
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   cfg.HTTPTimeout,
	}

	return &BCVService{
		client: client,
		cache:  cache.NewCache(cfg.CacheTTL),
		cfg:    cfg,
	}
}

func (s *BCVService) fetchHTML() (*goquery.Document, error) {
	req, err := http.NewRequest(http.MethodGet, s.cfg.BCVURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", s.cfg.UserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "es-VE,es;q=0.9,en;q=0.8")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	return doc, nil
}

func (s *BCVService) extractRate(doc *goquery.Document, currency string) (string, error) {
	currencyLower := strings.ToLower(currency)
	currencyUpper := strings.ToUpper(currency)
	caser := cases.Title(language.Spanish)
	currencyTitle := caser.String(currency)

	patterns := []string{
		currency,
		currencyLower,
		currencyUpper,
		currencyTitle,
	}

	var foundRate string
	var candidateRates []string

	// Strategy 1: Search in tables (most reliable for BCV)
	doc.Find("table tr").Each(func(_ int, row *goquery.Selection) {
		rowText := strings.ToLower(row.Text())

		for _, pattern := range patterns {
			if strings.Contains(rowText, strings.ToLower(pattern)) {
				cells := row.Find("td")
				cells.Each(func(_ int, cell *goquery.Selection) {
					text := strings.TrimSpace(cell.Text())
					if rate := s.extractNumber(text); rate != "" && s.isValidRate(rate) {
						candidateRates = append(candidateRates, rate)
					}
				})

				// For dollar, prefer larger numbers (usually the rate is > 50)
				// For euro, prefer larger numbers (usually the rate is > 100)
				if len(candidateRates) > 0 {
					if currency == "Dólar" || currency == "USD" {
						// Find the largest valid rate (dollar rates are typically > 50)
						for _, rate := range candidateRates {
							normalized := strings.ReplaceAll(rate, ",", ".")
							if num, err := strconv.ParseFloat(normalized, 64); err == nil && num > 50 {
								foundRate = rate
								return
							}
						}
						// If no rate > 50, take the largest one
						if foundRate == "" {
							var maxRate string
							var maxNum float64
							for _, rate := range candidateRates {
								normalized := strings.ReplaceAll(rate, ",", ".")
								if num, err := strconv.ParseFloat(normalized, 64); err == nil && num > maxNum {
									maxNum = num
									maxRate = rate
								}
							}
							foundRate = maxRate
						}
					} else if currency == "Euro" || currency == "EUR" {
						// Find the largest valid rate (euro rates are typically > 100)
						for _, rate := range candidateRates {
							normalized := strings.ReplaceAll(rate, ",", ".")
							if num, err := strconv.ParseFloat(normalized, 64); err == nil && num > 100 {
								foundRate = rate
								return
							}
						}
						// If no rate > 100, take the largest one
						if foundRate == "" {
							var maxRate string
							var maxNum float64
							for _, rate := range candidateRates {
								normalized := strings.ReplaceAll(rate, ",", ".")
								if num, err := strconv.ParseFloat(normalized, 64); err == nil && num > maxNum {
									maxNum = num
									maxRate = rate
								}
							}
							foundRate = maxRate
						}
					} else {
						// For other currencies, take the first valid rate
						foundRate = candidateRates[0]
					}
				}
				return
			}
		}
	})

	if foundRate != "" {
		return foundRate, nil
	}

	// Strategy 2: Search by ID
	for _, pattern := range patterns {
		selector := fmt.Sprintf("#%s, [id*='%s'], [id*='%s']",
			strings.ToLower(pattern),
			strings.ToLower(pattern),
			strings.ToLower(pattern))

		doc.Find(selector).Each(func(_ int, sel *goquery.Selection) {
			text := strings.TrimSpace(sel.Text())
			if rate := s.extractNumber(text); rate != "" && s.isValidRate(rate) {
				if currency == "Dólar" || currency == "USD" {
					normalized := strings.ReplaceAll(rate, ",", ".")
					if num, err := strconv.ParseFloat(normalized, 64); err == nil && num > 50 {
						foundRate = rate
					}
				} else if currency == "Euro" || currency == "EUR" {
					normalized := strings.ReplaceAll(rate, ",", ".")
					if num, err := strconv.ParseFloat(normalized, 64); err == nil && num > 100 {
						foundRate = rate
					}
				} else {
					foundRate = rate
				}
			}
		})
		if foundRate != "" {
			break
		}
	}

	if foundRate != "" {
		return foundRate, nil
	}

	// Strategy 3: Search in all elements
	doc.Find("*").Each(func(_ int, sel *goquery.Selection) {
		text := strings.ToLower(sel.Text())
		for _, pattern := range patterns {
			if strings.Contains(text, strings.ToLower(pattern)) {
				sel.Next().Each(func(_ int, next *goquery.Selection) {
					nextText := strings.TrimSpace(next.Text())
					if rate := s.extractNumber(nextText); rate != "" && s.isValidRate(rate) {
						if currency == "Dólar" || currency == "USD" {
							normalized := strings.ReplaceAll(rate, ",", ".")
							if num, err := strconv.ParseFloat(normalized, 64); err == nil && num > 50 {
								foundRate = rate
							}
						} else if currency == "Euro" || currency == "EUR" {
							normalized := strings.ReplaceAll(rate, ",", ".")
							if num, err := strconv.ParseFloat(normalized, 64); err == nil && num > 100 {
								foundRate = rate
							}
						} else {
							foundRate = rate
						}
					}
				})

				sel.Parent().Find(".valor, .rate, .tasa").Each(func(_ int, elem *goquery.Selection) {
					text := strings.TrimSpace(elem.Text())
					if rate := s.extractNumber(text); rate != "" && s.isValidRate(rate) {
						if currency == "Dólar" || currency == "USD" {
							normalized := strings.ReplaceAll(rate, ",", ".")
							if num, err := strconv.ParseFloat(normalized, 64); err == nil && num > 50 {
								foundRate = rate
							}
						} else if currency == "Euro" || currency == "EUR" {
							normalized := strings.ReplaceAll(rate, ",", ".")
							if num, err := strconv.ParseFloat(normalized, 64); err == nil && num > 100 {
								foundRate = rate
							}
						} else {
							foundRate = rate
						}
					}
				})
			}
		}
	})

	if foundRate != "" {
		return foundRate, nil
	}

	return "", fmt.Errorf("rate not found for currency: %s", currency)
}

func (s *BCVService) extractNumber(text string) string {
	re := regexp.MustCompile(`[^\d,.]`)
	text = re.ReplaceAllString(text, "")

	numberPattern := regexp.MustCompile(`\d+([,.]\d+)?`)
	matches := numberPattern.FindAllString(text, -1)

	for _, match := range matches {
		normalized := strings.ReplaceAll(match, ",", ".")
		if num, err := strconv.ParseFloat(normalized, 64); err == nil && num > 0 {
			return match
		}
	}

	return ""
}

func (s *BCVService) isValidRate(rate string) bool {
	normalized := strings.ReplaceAll(rate, ",", ".")
	num, err := strconv.ParseFloat(normalized, 64)
	return err == nil && num > 0
}

func (s *BCVService) GetDollarRate() (*models.ExchangeRate, error) {
	cacheKey := "rate_dollar"
	if cached, found := s.cache.Get(cacheKey); found {
		if rate, ok := cached.(*models.ExchangeRate); ok {
			return rate, nil
		}
	}

	doc, err := s.fetchHTML()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch HTML: %w", err)
	}

	rate, err := s.extractRate(doc, "Dólar")
	if err != nil {
		rate, err = s.extractRate(doc, "USD")
		if err != nil {
			return nil, fmt.Errorf("failed to extract dollar rate: %w", err)
		}
	}

	exchangeRate := &models.ExchangeRate{
		Currency: "Dollar",
		Rate:     rate,
		Date:     time.Now(),
	}

	s.cache.Set(cacheKey, exchangeRate)

	return exchangeRate, nil
}

func (s *BCVService) GetEuroRate() (*models.ExchangeRate, error) {
	cacheKey := "rate_euro"
	if cached, found := s.cache.Get(cacheKey); found {
		if rate, ok := cached.(*models.ExchangeRate); ok {
			return rate, nil
		}
	}

	doc, err := s.fetchHTML()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch HTML: %w", err)
	}

	rate, err := s.extractRate(doc, "Euro")
	if err != nil {
		rate, err = s.extractRate(doc, "EUR")
		if err != nil {
			return nil, fmt.Errorf("failed to extract euro rate: %w", err)
		}
	}

	exchangeRate := &models.ExchangeRate{
		Currency: "Euro",
		Rate:     rate,
		Date:     time.Now(),
	}

	s.cache.Set(cacheKey, exchangeRate)

	return exchangeRate, nil
}

func (s *BCVService) GetAllRates() (*models.RatesResponse, error) {
	type result struct {
		rate *models.ExchangeRate
		err  error
		kind string
	}

	results := make(chan result, 2)

	go func() {
		rate, err := s.GetDollarRate()
		results <- result{rate: rate, err: err, kind: "dollar"}
	}()

	go func() {
		rate, err := s.GetEuroRate()
		results <- result{rate: rate, err: err, kind: "euro"}
	}()

	var dollar, euro *models.ExchangeRate
	var errDollar, errEuro error

	for i := 0; i < 2; i++ {
		res := <-results
		switch res.kind {
		case "dollar":
			dollar, errDollar = res.rate, res.err
		case "euro":
			euro, errEuro = res.rate, res.err
		}
	}

	if errDollar != nil {
		return nil, fmt.Errorf("failed to get dollar rate: %w", errDollar)
	}
	if errEuro != nil {
		return nil, fmt.Errorf("failed to get euro rate: %w", errEuro)
	}

	return &models.RatesResponse{
		Dollar: *dollar,
		Euro:   *euro,
	}, nil
}

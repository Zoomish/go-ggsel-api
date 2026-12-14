package ggsel

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestExchangeRates(t *testing.T) {
	const body = `{
	  "retval": 0,
	  "retdesc": null,
	  "errors": null,
	  "content": [
	    {
	      "base_currency": "EUR",
	      "currencies": [
	        {
	          "currency": "USD",
	          "rate": 1.0944,
	          "bank": "MR",
	          "complement": 0.00,
	          "official_rate": 1.090406
	        }
	      ]
	    }
	  ]
	}`
	var auth, query string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "apilogin") {
			_, _ = io.WriteString(w, `{"retval":0,"token":"tok","valid_thru":"2026-01-02T05:04:05Z"}`)
			return
		}
		auth = r.Header.Get("Authorization")
		query = r.URL.RawQuery
		if r.URL.Path != "/api/sellers/currency" {
			t.Errorf("path = %s", r.URL.Path)
		}
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	prev := exchangeRateOrigin
	exchangeRateOrigin = srv.URL
	t.Cleanup(func() { exchangeRateOrigin = prev })
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	c := newTestClient(t, "https://seller.ggsel.com", Options{
		APIKey:   "secret",
		SellerID: 4,
		Clock:    func() time.Time { return now },
		HTTPClient: &http.Client{
			Timeout: 5 * time.Second,
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				target := r.URL.String()
				if strings.Contains(r.URL.Path, "apilogin") {
					target = srv.URL + "/api_sellers/api/apilogin"
				} else if !strings.HasPrefix(r.URL.String(), srv.URL) {
					t.Errorf("rate request left the digiseller host: %s", r.URL.String())
				}
				req, err := http.NewRequest(r.Method, target, r.Body)
				if err != nil {
					return nil, err
				}
				req.Header = r.Header.Clone()
				return http.DefaultClient.Do(req)
			}),
		},
	})
	base := ExchangeBaseUSD
	rates, err := c.ExchangeRates(context.Background(), &base)
	if err != nil {
		t.Fatal(err)
	}
	if auth != "" || !strings.Contains(query, "token=tok") || !strings.Contains(query, "base_currency=USD") {
		t.Fatalf("auth=%q query=%s", auth, query)
	}
	if len(rates) != 1 || rates[0].BaseCurrency != ExchangeBaseEUR || len(rates[0].Currencies) != 1 {
		t.Fatalf("rates = %+v", rates)
	}
	item := rates[0].Currencies[0]
	wantOfficial, err := ParseDecimal("1.090406")
	if err != nil {
		t.Fatal(err)
	}
	wantRate, err := ParseDecimal("1.0944")
	if err != nil {
		t.Fatal(err)
	}
	if item.Currency != ExchangeCurrencyUSD || item.Bank != ExchangeBankMR || !item.Rate.Equal(wantRate) || !item.OfficialRate.Equal(wantOfficial) {
		t.Fatalf("item = %+v official=%s", item, item.OfficialRate)
	}
	if item.OfficialRate.String() != "1.090406" {
		t.Fatalf("official = %s", item.OfficialRate)
	}
	if item.Complement.String() != "0" {
		t.Fatalf("complement = %s", item.Complement)
	}
}

func TestExchangeRatesRetval(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "apilogin") {
			_, _ = io.WriteString(w, `{"retval":0,"token":"tok","valid_thru":"2026-01-02T05:04:05Z"}`)
			return
		}
		_, _ = io.WriteString(w, `{"retval":1,"retdesc":null,"errors":[{"code":"denied","message":"no view"}],"content":null}`)
	}))
	t.Cleanup(srv.Close)
	prev := exchangeRateOrigin
	exchangeRateOrigin = srv.URL
	t.Cleanup(func() { exchangeRateOrigin = prev })
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	c := newTestClient(t, srv.URL, Options{APIKey: "secret", SellerID: 4, Clock: func() time.Time { return now }})
	_, err := c.ExchangeRates(context.Background(), nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.RetVal == nil || *apiErr.RetVal != 1 || apiErr.StatusCode != http.StatusOK {
		t.Fatalf("err = %v", err)
	}
	if len(apiErr.Errors) != 1 || apiErr.Errors[0].Code != "denied" || apiErr.Errors[0].Message != "no view" {
		t.Fatalf("errors = %+v", apiErr.Errors)
	}
	if strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "tok") {
		t.Fatalf("error text leaks: %s", err.Error())
	}
	if strings.Contains(err.Error(), "base_currency") {
		t.Fatalf("error path leaked query: %s", err.Error())
	}
	bad := ExchangeBase("GBP")
	if _, err := c.ExchangeRates(context.Background(), &bad); err == nil {
		t.Fatal("bad base passed")
	}
}

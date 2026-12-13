package ggsel

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAdvertisingAndChats(t *testing.T) {
	t.Parallel()
	var calcBody, bidBody, chatQuery, messageLocale string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/api_sellers/v2/advertising/bid_cost_calculations" && r.Method == http.MethodPost:
			buf, _ := io.ReadAll(r.Body)
			calcBody = string(buf)
			if r.Header.Get("locale") != "en" {
				t.Errorf("calc locale = %s", r.Header.Get("locale"))
			}
			_, _ = io.WriteString(w, `{"data":{"currency":"USD","daily_total":"0.8","period_total":"2.4","days":3}}`)
		case r.URL.Path == "/api_sellers/v2/advertising/bids" && r.Method == http.MethodPost:
			buf, _ := io.ReadAll(r.Body)
			bidBody = string(buf)
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"success":true}`)
		case r.URL.Path == "/api_sellers/v2/chats" && r.Method == http.MethodGet:
			chatQuery = r.URL.RawQuery
			_, _ = io.WriteString(w, `{"data":[{"id":7,"is_unread":true,"unread_count":2,"buyer":{"email":"a@b.c"},"last_message":{"author":"buyer","has_image":false,"id":3,"text":"hi"}}],"pagination":{"has_next_page":false,"limit":50,"unread_chats_count":1,"next_filter":null}}`)
		case r.URL.Path == "/api_sellers/v2/chats/9/messages":
			messageLocale = r.Header.Get("locale")
			_, _ = io.WriteString(w, `{"data":[{"id":3,"text":null,"author":"buyer","is_read":false,"created_at":"2026-01-01T00:00:00Z","attachments":[]}],"pagination":{"has_newer_messages":false,"has_older_messages":true,"limit":50}}`)
		default:
			t.Errorf("%s %s", r.Method, r.URL.Path)
		}
	}))
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv.URL, Options{APIKey: "k", Locale: "en"})
	cost, err := c.CalculateAdBid(context.Background(), AdBidQuote{
		DailyTotal: testDecimal(t, "0.4"),
		Period:     AdBidPeriod{From: "2026-10-01", To: "2026-10-07"},
		Source:     AdBidSource{Type: AdBidSourceProducts, Items: []AdBidOffer{{OfferID: 15}}},
	})
	if err != nil || cost.DailyTotal != "0.8" || cost.Days != 3 || strings.Contains(calcBody, `"0.4"`) || !strings.Contains(calcBody, "0.4") {
		t.Fatalf("cost=%+v body=%s err=%v", cost, calcBody, err)
	}
	sum := testDecimal(t, "1.5")
	if err := c.CreateAdBids(context.Background(), AdBidOrder{
		OfferIDs: []int64{15},
		Period:   AdBidPeriod{From: "2026-10-01", To: "2026-10-07"},
		Sum:      &sum,
	}); err != nil || !strings.Contains(bidBody, `"sum":1.5`) || strings.Contains(bidBody, "template_id") {
		t.Fatalf("bids body=%s err=%v", bidBody, err)
	}
	if err := c.CreateAdBids(context.Background(), AdBidOrder{
		OfferIDs: []int64{15},
		Period:   AdBidPeriod{From: "2026-10-01", To: "2026-10-07"},
	}); err == nil {
		t.Fatal("bids without sum passed")
	}
	unread := true
	page, err := c.ListBuyerChats(context.Background(), ListBuyerChatsParams{Unread: &unread})
	if err != nil || len(page.Chats) != 1 || page.Chats[0].LastMessage == nil || page.Chats[0].LastMessage.Author != ChatAuthorBuyer || page.UnreadChats != 1 {
		t.Fatalf("chats=%+v err=%v query=%s", page, err, chatQuery)
	}
	if !strings.Contains(chatQuery, "filter%5Bis_unread%5D=true") && !strings.Contains(chatQuery, "filter[is_unread]=true") {
		t.Fatalf("query = %s", chatQuery)
	}
	messages, err := c.ListBuyerChatMessages(context.Background(), 9, ListBuyerChatMessagesParams{})
	if err != nil || !messages.HasOlder || messages.Messages[0].Text != nil || messageLocale != "" {
		t.Fatalf("messages=%+v locale=%q err=%v", messages, messageLocale, err)
	}
	if _, err := c.CalculateAdBid(context.Background(), AdBidQuote{}); err == nil {
		t.Fatal("empty quote passed")
	}
}

func TestSendBuyerChatMessage(t *testing.T) {
	t.Parallel()
	var body, key, locale string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf, _ := io.ReadAll(r.Body)
		body = string(buf)
		key = r.Header.Get("Idempotency-Key")
		locale = r.Header.Get("locale")
		if r.URL.Path != "/api_sellers/v2/chats/4/messages" || r.Method != http.MethodPost {
			t.Errorf("%s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Idempotent-Replayed", "true")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"data":{"id":8,"text":" hi ","author":"seller","is_read":null,"created_at":"2026-01-01T00:00:00Z","attachments":[{"id":1,"type":"image","url":"https://cdn.example/a","expires_at":"2026-01-01T01:00:00Z"}]}}`)
	}))
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv.URL, Options{APIKey: "k", Locale: "ru"})
	text := " hi "
	image := "data:image/png;base64,aGVsbG8="
	idem := "msg-1"
	sent, err := c.SendBuyerChatMessage(context.Background(), 4, BuyerChatPost{Text: &text, Image: &image, Key: &idem})
	if err != nil || !sent.Replayed || sent.Message.ID != 8 || sent.Message.Text == nil || *sent.Message.Text != " hi " {
		t.Fatalf("sent=%+v err=%v", sent, err)
	}
	if body != `{"text":" hi ","image":"data:image/png;base64,aGVsbG8="}` || key != "msg-1" || locale != "ru" {
		t.Fatalf("body=%s key=%s locale=%s", body, key, locale)
	}
	if _, err := c.SendBuyerChatMessage(context.Background(), 4, BuyerChatPost{Text: Ptr("   ")}); err == nil {
		t.Fatal("blank text passed")
	}
	long := strings.Repeat("я", 4001)
	if _, err := c.SendBuyerChatMessage(context.Background(), 4, BuyerChatPost{Text: &long}); err == nil {
		t.Fatal("long text passed")
	}
}

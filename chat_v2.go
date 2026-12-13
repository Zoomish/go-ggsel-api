package ggsel

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ChatAuthor — кто написал сообщение.
type ChatAuthor string

const (
	ChatAuthorSeller        ChatAuthor = "seller"
	ChatAuthorBuyer         ChatAuthor = "buyer"
	ChatAuthorSupport       ChatAuthor = "support"
	ChatAuthorNotifications ChatAuthor = "notifications"
)

// SystemChatKind — системный чат.
type SystemChatKind string

const (
	SystemChatSupport       SystemChatKind = "support"
	SystemChatNotifications SystemChatKind = "notifications"
)

// ChatAttachmentType — вложение. В снимке это только image.
type ChatAttachmentType string

const (
	ChatAttachmentImage ChatAttachmentType = "image"
)

// BuyerChatPreview — последнее сообщение в списке чатов.
type BuyerChatPreview struct {
	Author    ChatAuthor `json:"author"`
	CreatedAt *string    `json:"created_at"`
	HasImage  bool       `json:"has_image"`
	ID        int64      `json:"id"`
	Text      *string    `json:"text"`
}

// BuyerChatOffer — товар, к которому привязан чат.
type BuyerChatOffer struct {
	ID    int64   `json:"id"`
	Title *string `json:"title"`
}

// BuyerChatBuyer — покупатель чата.
type BuyerChatBuyer struct {
	Email *string `json:"email"`
}

// BuyerChat — чат с покупателем. Системные чаты этим списком не приходят.
type BuyerChat struct {
	Buyer         BuyerChatBuyer    `json:"buyer"`
	CreatedAt     *string           `json:"created_at"`
	ID            int64             `json:"id"`
	Unread        bool              `json:"is_unread"`
	LastMessage   *BuyerChatPreview `json:"last_message"`
	LastMessageAt *string           `json:"last_message_at"`
	Offer         *BuyerChatOffer   `json:"offer"`
	OrderID       *int64            `json:"order_id"`
	UnreadCount   int64             `json:"unread_count"`
}

// BuyerChatCursor — курсор следующей страницы. Это не page/limit.
type BuyerChatCursor struct {
	AfterID           int64  `json:"after_id"`
	LastMessageAtFrom string `json:"last_message_at_from"`
}

// BuyerChatPage — страница чатов с покупателями.
type BuyerChatPage struct {
	Chats       []BuyerChat
	HasNextPage bool
	Limit       int64
	Next        *BuyerChatCursor
	UnreadChats int64
}

// ListBuyerChatsParams — фильтр чатов. Нулевые указатели в запрос не попадают.
type ListBuyerChatsParams struct {
	Limit             *int64
	LastMessageAtFrom *string
	AfterID           *int64
	Unread            *bool
	OfferIDs          *string
	OrderIDs          *string
	BuyerEmail        *string
}

// SystemChat — чат поддержки или уведомлений.
type SystemChat struct {
	CreatedAt     *string           `json:"created_at"`
	ID            int64             `json:"id"`
	ReadOnly      bool              `json:"is_read_only"`
	Unread        bool              `json:"is_unread"`
	Kind          SystemChatKind    `json:"kind"`
	LastMessage   *BuyerChatPreview `json:"last_message"`
	LastMessageAt *string           `json:"last_message_at"`
	UnreadCount   int64             `json:"unread_count"`
}

// ChatAttachment — файл сообщения. URL подписан и перестаёт работать в ExpiresAt.
type ChatAttachment struct {
	ExpiresAt string             `json:"expires_at"`
	ID        int64              `json:"id"`
	Type      ChatAttachmentType `json:"type"`
	URL       string             `json:"url"`
}

// BuyerChatMessage — сообщение чата v2.
type BuyerChatMessage struct {
	Attachments []ChatAttachment `json:"attachments"`
	Author      ChatAuthor       `json:"author"`
	CreatedAt   *string          `json:"created_at"`
	ID          int64            `json:"id"`
	IsRead      *bool            `json:"is_read"`
	Text        *string          `json:"text"`
}

// BuyerChatMessagePage — окно сообщений. Дальше листают before_id и after_id, не номер страницы.
type BuyerChatMessagePage struct {
	Messages []BuyerChatMessage
	HasNewer bool
	HasOlder bool
	Limit    int64
}

// ListBuyerChatMessagesParams — окно сообщений.
type ListBuyerChatMessagesParams struct {
	Limit    *int64
	BeforeID *int64
	AfterID  *int64
}

// ChatRead — результат отметки чата прочитанным.
type ChatRead struct {
	Success     bool  `json:"success"`
	UnreadCount int64 `json:"unread_count"`
}

// ListBuyerChats возвращает чаты с покупателями от старых к новым.
func (c *Client) ListBuyerChats(ctx context.Context, params ListBuyerChatsParams) (BuyerChatPage, error) {
	q := url.Values{}
	setInt(q, "limit", params.Limit)
	setString(q, "filter[last_message_at_from]", params.LastMessageAtFrom)
	setInt(q, "filter[after_id]", params.AfterID)
	if params.Unread != nil {
		q.Set("filter[is_unread]", strconv.FormatBool(*params.Unread))
	}
	setString(q, "filter[offer_ids]", params.OfferIDs)
	setString(q, "filter[order_ids]", params.OrderIDs)
	setString(q, "filter[buyer_email]", params.BuyerEmail)
	var env struct {
		Data []BuyerChat `json:"data"`
		Page struct {
			HasNextPage bool             `json:"has_next_page"`
			Limit       int64            `json:"limit"`
			Next        *BuyerChatCursor `json:"next_filter"`
			UnreadChats int64            `json:"unread_chats_count"`
		} `json:"pagination"`
	}
	if err := c.do(ctx, call{
		method: http.MethodGet,
		path:   "/api_sellers/v2/chats",
		query:  q,
		header: c.localeHeader(),
		dest:   &env,
		auth:   authV2,
		retry:  true,
	}); err != nil {
		return BuyerChatPage{}, err
	}
	if env.Data == nil {
		env.Data = []BuyerChat{}
	}
	return BuyerChatPage{
		Chats:       env.Data,
		HasNextPage: env.Page.HasNextPage,
		Limit:       env.Page.Limit,
		Next:        env.Page.Next,
		UnreadChats: env.Page.UnreadChats,
	}, nil
}

// ListSystemChats возвращает чаты поддержки и уведомлений.
func (c *Client) ListSystemChats(ctx context.Context) ([]SystemChat, error) {
	var env struct {
		Data []SystemChat `json:"data"`
	}
	if err := c.do(ctx, call{
		method: http.MethodGet,
		path:   "/api_sellers/v2/chats/system",
		header: c.localeHeader(),
		dest:   &env,
		auth:   authV2,
		retry:  true,
	}); err != nil {
		return nil, err
	}
	if env.Data == nil {
		env.Data = []SystemChat{}
	}
	return env.Data, nil
}

// ListBuyerChatMessages возвращает сообщения чата v2.
func (c *Client) ListBuyerChatMessages(ctx context.Context, chatID int64, params ListBuyerChatMessagesParams) (BuyerChatMessagePage, error) {
	if err := requireID("list buyer chat messages", chatID); err != nil {
		return BuyerChatMessagePage{}, err
	}
	q := url.Values{}
	setInt(q, "limit", params.Limit)
	setInt(q, "before_id", params.BeforeID)
	setInt(q, "after_id", params.AfterID)
	var env struct {
		Data []BuyerChatMessage `json:"data"`
		Page struct {
			HasNewer bool  `json:"has_newer_messages"`
			HasOlder bool  `json:"has_older_messages"`
			Limit    int64 `json:"limit"`
		} `json:"pagination"`
	}
	if err := c.do(ctx, call{
		method: http.MethodGet,
		path:   "/api_sellers/v2/chats/" + strconv.FormatInt(chatID, 10) + "/messages",
		query:  q,
		dest:   &env,
		auth:   authV2,
		retry:  true,
	}); err != nil {
		return BuyerChatMessagePage{}, err
	}
	if env.Data == nil {
		env.Data = []BuyerChatMessage{}
	}
	for i := range env.Data {
		if env.Data[i].Attachments == nil {
			env.Data[i].Attachments = []ChatAttachment{}
		}
	}
	return BuyerChatMessagePage{
		Messages: env.Data,
		HasNewer: env.Page.HasNewer,
		HasOlder: env.Page.HasOlder,
		Limit:    env.Page.Limit,
	}, nil
}

// MarkChatRead отмечает чат прочитанным до lastMessageID. Ноль значит не передавать id.
func (c *Client) MarkChatRead(ctx context.Context, chatID int64, lastMessageID *int64) (ChatRead, error) {
	if err := requireID("mark chat read", chatID); err != nil {
		return ChatRead{}, err
	}
	if lastMessageID != nil && *lastMessageID <= 0 {
		return ChatRead{}, fmt.Errorf("ggsel: mark chat read: id must be positive")
	}
	var body struct {
		LastMessageID *int64 `json:"last_message_id,omitempty"`
	}
	body.LastMessageID = lastMessageID
	var env struct {
		Data ChatRead `json:"data"`
	}
	if err := c.do(ctx, call{
		method: http.MethodPost,
		path:   "/api_sellers/v2/chats/" + strconv.FormatInt(chatID, 10) + "/read",
		body:   body,
		dest:   &env,
		auth:   authV2,
	}); err != nil {
		return ChatRead{}, err
	}
	return env.Data, nil
}

// BuyerChatPost — текст, картинка или оба. Пробельный текст считается пустым.
// Image — data URI JPEG, PNG или WebP. Key — Idempotency-Key, 1–64 видимых ASCII.
type BuyerChatPost struct {
	Text  *string
	Image *string
	Key   *string
}

// SentBuyerChatMessage — созданное сообщение. Replayed значит повтор с тем же Idempotency-Key.
type SentBuyerChatMessage struct {
	Message  BuyerChatMessage
	Replayed bool
}

// SendBuyerChatMessage отправляет сообщение в чат v2. Повтор POST не выполняется.
// Чат уведомлений это отклоняет. Отправка не помечает входящие прочитанными.
func (c *Client) SendBuyerChatMessage(ctx context.Context, chatID int64, post BuyerChatPost) (SentBuyerChatMessage, error) {
	if err := requireID("send buyer chat message", chatID); err != nil {
		return SentBuyerChatMessage{}, err
	}
	body, key, err := post.body()
	if err != nil {
		return SentBuyerChatMessage{}, err
	}
	header := c.localeHeader()
	if key != "" {
		header.Set("Idempotency-Key", key)
	}
	var replayed bool
	var env struct {
		Data BuyerChatMessage `json:"data"`
	}
	if err := c.do(ctx, call{
		method: http.MethodPost,
		path:   "/api_sellers/v2/chats/" + strconv.FormatInt(chatID, 10) + "/messages",
		header: header,
		body:   body,
		dest:   &env,
		auth:   authV2,
		onSuccess: func(resp *http.Response) {
			replayed = resp.Header.Get("Idempotent-Replayed") == "true"
		},
	}); err != nil {
		return SentBuyerChatMessage{}, err
	}
	if env.Data.Attachments == nil {
		env.Data.Attachments = []ChatAttachment{}
	}
	return SentBuyerChatMessage{Message: env.Data, Replayed: replayed}, nil
}

func (p BuyerChatPost) body() (any, string, error) {
	var text, image string
	if p.Text != nil {
		text = *p.Text
	}
	if p.Image != nil {
		image = *p.Image
	}
	if strings.TrimSpace(text) == "" && strings.TrimSpace(image) == "" {
		return nil, "", fmt.Errorf("ggsel: send buyer chat message: text or image is required")
	}
	if strings.TrimSpace(text) != "" && utf8.RuneCountInString(text) > 4000 {
		return nil, "", fmt.Errorf("ggsel: send buyer chat message: text is longer than 4000 characters")
	}
	payload := struct {
		Text  *string `json:"text,omitempty"`
		Image *string `json:"image,omitempty"`
	}{}
	if strings.TrimSpace(text) != "" {
		payload.Text = &text
	}
	if strings.TrimSpace(image) != "" {
		payload.Image = &image
	}
	if p.Key == nil {
		return payload, "", nil
	}
	if !visibleASCIIKey(*p.Key) {
		return nil, "", fmt.Errorf("ggsel: send buyer chat message: idempotency key must be 1-64 visible ascii characters")
	}
	return payload, *p.Key, nil
}

func visibleASCIIKey(key string) bool {
	if key == "" || len(key) > 64 {
		return false
	}
	for i := 0; i < len(key); i++ {
		if key[i] < 0x20 || key[i] > 0x7e {
			return false
		}
	}
	return true
}

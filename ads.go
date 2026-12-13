package ggsel

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// AdBidSourceType — чей расход считается.
type AdBidSourceType string

const (
	AdBidSourceProducts AdBidSourceType = "products"
	AdBidSourceTemplate AdBidSourceType = "template_summpay"
)

// AdTemplateStatus — статус шаблона рекламы. В снимке это только active.
type AdTemplateStatus string

const (
	AdTemplateActive AdTemplateStatus = "active"
)

// AdTemplateItemKind — какие позиции шаблона вернуть.
type AdTemplateItemKind string

const (
	AdTemplateItemSaved AdTemplateItemKind = "saved"
)

// AdBidPeriod — даты ставок. В снимке это строки format date.
type AdBidPeriod struct {
	From string `json:"date_from"`
	To   string `json:"date_to"`
}

// AdBidOffer — товар в расчёте ставки. offer_id — публичный id товара.
type AdBidOffer struct {
	OfferID int64 `json:"offer_id"`
}

// AdBidSource — товары или шаблон, для которых считается ставка.
type AdBidSource struct {
	Type       AdBidSourceType `json:"type"`
	Items      []AdBidOffer    `json:"items,omitempty"`
	TemplateID *int64          `json:"template_summpay_id,omitempty"`
}

// AdBidQuote — запрос расчёта. daily_total для шаблона сервер не использует.
// В снимке у этого метода locale по умолчанию en. Клиент всё равно шлёт Options.Locale.
type AdBidQuote struct {
	DailyTotal Decimal     `json:"daily_total"`
	Period     AdBidPeriod `json:"period"`
	Source     AdBidSource `json:"source"`
}

// AdBidCost — результат расчёта. Суммы в ответе строки, не Decimal.
type AdBidCost struct {
	Currency    string `json:"currency"`
	DailyTotal  string `json:"daily_total"`
	PeriodTotal string `json:"period_total"`
	Days        int64  `json:"days"`
}

// AdBidSeller — продавец в строке ставок.
type AdBidSeller struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// AdBid — одна ставка на дату.
type AdBid struct {
	Date    string      `json:"date"`
	IsOwn   bool        `json:"is_own"`
	OfferID int64       `json:"offer_id"`
	Seller  AdBidSeller `json:"seller"`
	Sum     Decimal     `json:"sum"`
}

// AdBidPage — страница ставок. polling_required есть только у этого списка.
type AdBidPage struct {
	Bids            []AdBid
	Page            int64
	Limit           int64
	HasNextPage     bool
	HasPreviousPage bool
	TotalPages      int64
	TotalCount      *int64
	PollingRequired bool
}

// ListAdBidsParams — фильтр ставок. Нулевые указатели в запрос не попадают.
type ListAdBidsParams struct {
	Date       *string
	CategoryID *int64
	Page       *int64
	Limit      *int64
}

// AdBidOrder — создание ставок. Нужны товары или шаблон.
type AdBidOrder struct {
	OfferIDs   []int64     `json:"offer_ids,omitempty"`
	Period     AdBidPeriod `json:"period"`
	Sum        *Decimal    `json:"sum,omitempty"`
	TemplateID *int64      `json:"template_id,omitempty"`
}

// AdTemplate — шаблон рекламы без списка товаров.
type AdTemplate struct {
	ID         int64            `json:"id"`
	ItemsCount int64            `json:"items_count"`
	Name       string           `json:"name"`
	Status     AdTemplateStatus `json:"status"`
}

// AdTemplateItemWrite — товар и ставка при создании или правке шаблона.
type AdTemplateItemWrite struct {
	Bid     Decimal `json:"bid"`
	OfferID int64   `json:"offer_id"`
}

// AdTemplateDetail — шаблон вместе с товарами.
type AdTemplateDetail struct {
	AdTemplate
	Items []AdTemplateItemWrite `json:"items"`
}

// AdTemplatePage — страница шаблонов.
type AdTemplatePage struct {
	Templates       []AdTemplate
	Page            int64
	Limit           int64
	HasNextPage     bool
	HasPreviousPage bool
	TotalPages      int64
	TotalCount      *int64
}

// ListAdTemplatesParams — страница шаблонов.
type ListAdTemplatesParams struct {
	Page  *int64
	Limit *int64
}

// AdTemplateOffer — сохранённая позиция шаблона. Ставка здесь строка.
type AdTemplateOffer struct {
	Bid         string             `json:"bid"`
	Kind        AdTemplateItemKind `json:"kind"`
	OfferID     int64              `json:"offer_id"`
	OfferStatus string             `json:"offer_status"`
	OfferTitle  string             `json:"offer_title"`
}

// AdTemplateOfferPage — страница позиций шаблона.
type AdTemplateOfferPage struct {
	Items           []AdTemplateOffer
	Page            int64
	Limit           int64
	HasNextPage     bool
	HasPreviousPage bool
	TotalPages      int64
	TotalCount      *int64
}

// ListAdTemplateOffersParams — фильтр позиций. Kind в снимке только saved.
type ListAdTemplateOffersParams struct {
	Page  *int64
	Limit *int64
	Kind  *AdTemplateItemKind
}

// AdTemplateSkip — товар, который не попал в шаблон.
type AdTemplateSkip struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	OfferID int64  `json:"offer_id"`
}

// AdTemplateAdd — результат добавления товаров.
type AdTemplateAdd struct {
	Added   []int64          `json:"added_offer_ids"`
	Skipped []AdTemplateSkip `json:"skipped"`
}

// AdTemplateBidError — ставка, которую сервер не принял.
type AdTemplateBidError struct {
	Message string `json:"message"`
	OfferID int64  `json:"offer_id"`
}

// AdTemplateBidUpdate — результат правки ставок.
type AdTemplateBidUpdate struct {
	Errors  []AdTemplateBidError `json:"errors_by_offer"`
	Updated []int64              `json:"updated_offer_ids"`
}

// CalculateAdBid считает расход ставки. Повтор POST не выполняется.
func (c *Client) CalculateAdBid(ctx context.Context, quote AdBidQuote) (AdBidCost, error) {
	if err := quote.validate(); err != nil {
		return AdBidCost{}, err
	}
	var env struct {
		Data AdBidCost `json:"data"`
	}
	if err := c.do(ctx, call{
		method: http.MethodPost,
		path:   "/api_sellers/v2/advertising/bid_cost_calculations",
		header: c.localeHeader(),
		body:   quote,
		dest:   &env,
		auth:   authV2,
	}); err != nil {
		return AdBidCost{}, err
	}
	return env.Data, nil
}

// ListAdBids возвращает страницу ставок.
func (c *Client) ListAdBids(ctx context.Context, params ListAdBidsParams) (AdBidPage, error) {
	q := url.Values{}
	setString(q, "date", params.Date)
	setInt(q, "category_id", params.CategoryID)
	setInt(q, "page", params.Page)
	setInt(q, "limit", params.Limit)
	var env struct {
		Data []AdBid `json:"data"`
		Page struct {
			HasNextPage     bool   `json:"has_next_page"`
			HasPreviousPage bool   `json:"has_previous_page"`
			Limit           int64  `json:"limit"`
			Page            int64  `json:"page"`
			PollingRequired bool   `json:"polling_required"`
			TotalCount      *int64 `json:"total_count"`
			TotalPages      int64  `json:"total_pages"`
		} `json:"pagination"`
	}
	if err := c.do(ctx, call{
		method: http.MethodGet,
		path:   "/api_sellers/v2/advertising/bids",
		query:  q,
		header: c.localeHeader(),
		dest:   &env,
		auth:   authV2,
		retry:  true,
	}); err != nil {
		return AdBidPage{}, err
	}
	if env.Data == nil {
		env.Data = []AdBid{}
	}
	return AdBidPage{
		Bids:            env.Data,
		Page:            env.Page.Page,
		Limit:           env.Page.Limit,
		HasNextPage:     env.Page.HasNextPage,
		HasPreviousPage: env.Page.HasPreviousPage,
		TotalPages:      env.Page.TotalPages,
		TotalCount:      env.Page.TotalCount,
		PollingRequired: env.Page.PollingRequired,
	}, nil
}

// CreateAdBids создаёт ставки. Повтор POST не выполняется.
func (c *Client) CreateAdBids(ctx context.Context, order AdBidOrder) error {
	if err := order.validate(); err != nil {
		return err
	}
	var env struct {
		Success bool `json:"success"`
	}
	if err := c.do(ctx, call{
		method: http.MethodPost,
		path:   "/api_sellers/v2/advertising/bids",
		header: c.localeHeader(),
		body:   order,
		dest:   &env,
		auth:   authV2,
	}); err != nil {
		return err
	}
	if !env.Success {
		return fmt.Errorf("ggsel: create ad bids: success is false")
	}
	return nil
}

// DeleteAdTemplates удаляет шаблоны.
func (c *Client) DeleteAdTemplates(ctx context.Context, ids []int64) error {
	if err := requireIDs("delete ad templates", ids, 500); err != nil {
		return err
	}
	var env struct {
		Success bool `json:"success"`
	}
	if err := c.do(ctx, call{
		method: http.MethodDelete,
		path:   "/api_sellers/v2/advertising/templates",
		header: c.localeHeader(),
		body: struct {
			IDs []int64 `json:"ids"`
		}{IDs: ids},
		dest: &env,
		auth: authV2,
	}); err != nil {
		return err
	}
	if !env.Success {
		return fmt.Errorf("ggsel: delete ad templates: success is false")
	}
	return nil
}

// ListAdTemplates возвращает страницу шаблонов.
func (c *Client) ListAdTemplates(ctx context.Context, params ListAdTemplatesParams) (AdTemplatePage, error) {
	q := url.Values{}
	setInt(q, "page", params.Page)
	setInt(q, "limit", params.Limit)
	var env struct {
		Data []AdTemplate `json:"data"`
		Page struct {
			HasNextPage     bool   `json:"has_next_page"`
			HasPreviousPage bool   `json:"has_previous_page"`
			Limit           int64  `json:"limit"`
			Page            int64  `json:"page"`
			TotalCount      *int64 `json:"total_count"`
			TotalPages      int64  `json:"total_pages"`
		} `json:"pagination"`
	}
	if err := c.do(ctx, call{
		method: http.MethodGet,
		path:   "/api_sellers/v2/advertising/templates",
		query:  q,
		header: c.localeHeader(),
		dest:   &env,
		auth:   authV2,
		retry:  true,
	}); err != nil {
		return AdTemplatePage{}, err
	}
	if env.Data == nil {
		env.Data = []AdTemplate{}
	}
	return AdTemplatePage{
		Templates:       env.Data,
		Page:            env.Page.Page,
		Limit:           env.Page.Limit,
		HasNextPage:     env.Page.HasNextPage,
		HasPreviousPage: env.Page.HasPreviousPage,
		TotalPages:      env.Page.TotalPages,
		TotalCount:      env.Page.TotalCount,
	}, nil
}

// CreateAdTemplate создаёт шаблон. Повтор POST не выполняется.
func (c *Client) CreateAdTemplate(ctx context.Context, name string, items []AdTemplateItemWrite) (AdTemplate, error) {
	if name == "" {
		return AdTemplate{}, fmt.Errorf("ggsel: create ad template: name is required")
	}
	if err := validateAdItems("create ad template", items); err != nil {
		return AdTemplate{}, err
	}
	var env struct {
		Data AdTemplate `json:"data"`
	}
	if err := c.do(ctx, call{
		method: http.MethodPost,
		path:   "/api_sellers/v2/advertising/templates",
		header: c.localeHeader(),
		body: struct {
			Items []AdTemplateItemWrite `json:"items"`
			Name  string                `json:"name"`
		}{Items: items, Name: name},
		dest: &env,
		auth: authV2,
	}); err != nil {
		return AdTemplate{}, err
	}
	return env.Data, nil
}

// GetAdTemplate возвращает шаблон и его товары.
func (c *Client) GetAdTemplate(ctx context.Context, id int64) (AdTemplateDetail, error) {
	if err := requireID("get ad template", id); err != nil {
		return AdTemplateDetail{}, err
	}
	var env struct {
		Data AdTemplateDetail `json:"data"`
	}
	if err := c.do(ctx, call{
		method: http.MethodGet,
		path:   "/api_sellers/v2/advertising/templates/" + strconv.FormatInt(id, 10),
		header: c.localeHeader(),
		dest:   &env,
		auth:   authV2,
		retry:  true,
	}); err != nil {
		return AdTemplateDetail{}, err
	}
	if env.Data.Items == nil {
		env.Data.Items = []AdTemplateItemWrite{}
	}
	return env.Data, nil
}

// RenameAdTemplate меняет имя шаблона.
func (c *Client) RenameAdTemplate(ctx context.Context, id int64, name string) (AdTemplate, error) {
	if err := requireID("rename ad template", id); err != nil {
		return AdTemplate{}, err
	}
	if name == "" {
		return AdTemplate{}, fmt.Errorf("ggsel: rename ad template: name is required")
	}
	var env struct {
		Data AdTemplate `json:"data"`
	}
	if err := c.do(ctx, call{
		method: http.MethodPatch,
		path:   "/api_sellers/v2/advertising/templates/" + strconv.FormatInt(id, 10),
		header: c.localeHeader(),
		body: struct {
			Name string `json:"name"`
		}{Name: name},
		dest: &env,
		auth: authV2,
	}); err != nil {
		return AdTemplate{}, err
	}
	return env.Data, nil
}

// RemoveAdTemplateOffers убирает товары из шаблона.
func (c *Client) RemoveAdTemplateOffers(ctx context.Context, templateID int64, offerIDs []int64) ([]int64, error) {
	if err := requireID("remove ad template offers", templateID); err != nil {
		return nil, err
	}
	if err := requireIDs("remove ad template offers", offerIDs, 500); err != nil {
		return nil, err
	}
	var env struct {
		Data struct {
			Removed []int64 `json:"removed_offer_ids"`
		} `json:"data"`
	}
	if err := c.do(ctx, call{
		method: http.MethodDelete,
		path:   adTemplateItemsPath(templateID),
		header: c.localeHeader(),
		body: struct {
			OfferIDs []int64 `json:"offer_ids"`
		}{OfferIDs: offerIDs},
		dest: &env,
		auth: authV2,
	}); err != nil {
		return nil, err
	}
	if env.Data.Removed == nil {
		env.Data.Removed = []int64{}
	}
	return env.Data.Removed, nil
}

// ListAdTemplateOffers возвращает страницу позиций шаблона.
func (c *Client) ListAdTemplateOffers(ctx context.Context, templateID int64, params ListAdTemplateOffersParams) (AdTemplateOfferPage, error) {
	if err := requireID("list ad template offers", templateID); err != nil {
		return AdTemplateOfferPage{}, err
	}
	if params.Kind != nil && !known(*params.Kind, AdTemplateItemSaved) {
		return AdTemplateOfferPage{}, fmt.Errorf("ggsel: list ad template offers: invalid kind %q", *params.Kind)
	}
	q := url.Values{}
	setInt(q, "page", params.Page)
	setInt(q, "limit", params.Limit)
	if params.Kind != nil {
		q.Set("kind", string(*params.Kind))
	}
	var env struct {
		Data []AdTemplateOffer `json:"data"`
		Page struct {
			HasNextPage     bool   `json:"has_next_page"`
			HasPreviousPage bool   `json:"has_previous_page"`
			Limit           int64  `json:"limit"`
			Page            int64  `json:"page"`
			TotalCount      *int64 `json:"total_count"`
			TotalPages      int64  `json:"total_pages"`
		} `json:"pagination"`
	}
	if err := c.do(ctx, call{
		method: http.MethodGet,
		path:   adTemplateItemsPath(templateID),
		query:  q,
		header: c.localeHeader(),
		dest:   &env,
		auth:   authV2,
		retry:  true,
	}); err != nil {
		return AdTemplateOfferPage{}, err
	}
	if env.Data == nil {
		env.Data = []AdTemplateOffer{}
	}
	return AdTemplateOfferPage{
		Items:           env.Data,
		Page:            env.Page.Page,
		Limit:           env.Page.Limit,
		HasNextPage:     env.Page.HasNextPage,
		HasPreviousPage: env.Page.HasPreviousPage,
		TotalPages:      env.Page.TotalPages,
		TotalCount:      env.Page.TotalCount,
	}, nil
}

// AddAdTemplateOffers добавляет товары в шаблон.
func (c *Client) AddAdTemplateOffers(ctx context.Context, templateID int64, offerIDs []int64) (AdTemplateAdd, error) {
	if err := requireID("add ad template offers", templateID); err != nil {
		return AdTemplateAdd{}, err
	}
	if err := requireIDs("add ad template offers", offerIDs, 500); err != nil {
		return AdTemplateAdd{}, err
	}
	var env struct {
		Data AdTemplateAdd `json:"data"`
	}
	if err := c.do(ctx, call{
		method: http.MethodPost,
		path:   adTemplateItemsPath(templateID),
		header: c.localeHeader(),
		body: struct {
			OfferIDs []int64 `json:"offer_ids"`
		}{OfferIDs: offerIDs},
		dest: &env,
		auth: authV2,
	}); err != nil {
		return AdTemplateAdd{}, err
	}
	if env.Data.Added == nil {
		env.Data.Added = []int64{}
	}
	if env.Data.Skipped == nil {
		env.Data.Skipped = []AdTemplateSkip{}
	}
	return env.Data, nil
}

// UpdateAdTemplateBids меняет ставки товаров в шаблоне.
func (c *Client) UpdateAdTemplateBids(ctx context.Context, templateID int64, items []AdTemplateItemWrite) (AdTemplateBidUpdate, error) {
	if err := requireID("update ad template bids", templateID); err != nil {
		return AdTemplateBidUpdate{}, err
	}
	if err := validateAdItems("update ad template bids", items); err != nil {
		return AdTemplateBidUpdate{}, err
	}
	var env struct {
		Data AdTemplateBidUpdate `json:"data"`
	}
	if err := c.do(ctx, call{
		method: http.MethodPut,
		path:   adTemplateItemsPath(templateID),
		header: c.localeHeader(),
		body: struct {
			Items []AdTemplateItemWrite `json:"items"`
		}{Items: items},
		dest: &env,
		auth: authV2,
	}); err != nil {
		return AdTemplateBidUpdate{}, err
	}
	if env.Data.Errors == nil {
		env.Data.Errors = []AdTemplateBidError{}
	}
	if env.Data.Updated == nil {
		env.Data.Updated = []int64{}
	}
	return env.Data, nil
}

func adTemplateItemsPath(templateID int64) string {
	return "/api_sellers/v2/advertising/templates/" + strconv.FormatInt(templateID, 10) + "/items"
}

func (q AdBidQuote) validate() error {
	if !known(q.Source.Type, AdBidSourceProducts, AdBidSourceTemplate) {
		return fmt.Errorf("ggsel: calculate ad bid: invalid source %q", q.Source.Type)
	}
	if q.Period.From == "" || q.Period.To == "" {
		return fmt.Errorf("ggsel: calculate ad bid: period is required")
	}
	for _, item := range q.Source.Items {
		if item.OfferID <= 0 {
			return fmt.Errorf("ggsel: calculate ad bid: id must be positive")
		}
	}
	if q.Source.TemplateID != nil && *q.Source.TemplateID <= 0 {
		return fmt.Errorf("ggsel: calculate ad bid: id must be positive")
	}
	return nil
}

func (o AdBidOrder) validate() error {
	if o.Period.From == "" || o.Period.To == "" {
		return fmt.Errorf("ggsel: create ad bids: period is required")
	}
	hasOffers := len(o.OfferIDs) > 0
	hasTemplate := o.TemplateID != nil
	if hasOffers && hasTemplate {
		return fmt.Errorf("ggsel: create ad bids: offer_ids and template_id are mutually exclusive")
	}
	if !hasOffers && !hasTemplate {
		return fmt.Errorf("ggsel: create ad bids: offer_ids or template_id is required")
	}
	if hasOffers && o.Sum == nil {
		return fmt.Errorf("ggsel: create ad bids: sum is required")
	}
	if len(o.OfferIDs) > 250 {
		return fmt.Errorf("ggsel: create ad bids: at most 250 ids")
	}
	for _, id := range o.OfferIDs {
		if id <= 0 {
			return fmt.Errorf("ggsel: create ad bids: id must be positive")
		}
	}
	if o.TemplateID != nil && *o.TemplateID <= 0 {
		return fmt.Errorf("ggsel: create ad bids: id must be positive")
	}
	return nil
}

func validateAdItems(op string, items []AdTemplateItemWrite) error {
	if len(items) == 0 {
		return fmt.Errorf("ggsel: %s: items are required", op)
	}
	if len(items) > 500 {
		return fmt.Errorf("ggsel: %s: at most 500 items", op)
	}
	for _, item := range items {
		if item.OfferID <= 0 {
			return fmt.Errorf("ggsel: %s: id must be positive", op)
		}
	}
	return nil
}

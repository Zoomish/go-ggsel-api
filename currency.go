package ggsel

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

var exchangeRateOrigin = "https://api.digiseller.com"

// ExchangeBase — валюта, для которой указан курс.
// На странице Digiseller это USD, RUB, EUR и UAH.
type ExchangeBase string

const (
	ExchangeBaseUSD ExchangeBase = "USD"
	ExchangeBaseRUB ExchangeBase = "RUB"
	ExchangeBaseEUR ExchangeBase = "EUR"
	ExchangeBaseUAH ExchangeBase = "UAH"
)

// ExchangeCurrency — валюта, в которую конвертируется база.
// На странице это USD, RUB, EUR, mBTC и mLTC. UAH там база, не цель.
type ExchangeCurrency string

const (
	ExchangeCurrencyUSD  ExchangeCurrency = "USD"
	ExchangeCurrencyRUB  ExchangeCurrency = "RUB"
	ExchangeCurrencyEUR  ExchangeCurrency = "EUR"
	ExchangeCurrencyMBTC ExchangeCurrency = "mBTC"
	ExchangeCurrencyMLTC ExchangeCurrency = "mLTC"
)

// ExchangeBank — способ расчёта курса.
// MR — свой курс, доступен для всех валют.
// NBU — курс НБУ, недоступен для mBTC и mLTC.
// CBR — курс ЦБ РФ, недоступен для mBTC и mLTC.
// BTC — средний курс, только для mBTC.
// LTC — средний курс, только для mLTC.
type ExchangeBank string

const (
	ExchangeBankMR  ExchangeBank = "MR"
	ExchangeBankNBU ExchangeBank = "NBU"
	ExchangeBankCBR ExchangeBank = "CBR"
	ExchangeBankBTC ExchangeBank = "BTC"
	ExchangeBankLTC ExchangeBank = "LTC"
)

// ExchangeRate — курсы одной базовой валюты.
// BaseCurrency — валюта, для которой указан курс.
type ExchangeRate struct {
	BaseCurrency ExchangeBase       `json:"base_currency"`
	Currencies   []ExchangeRateItem `json:"currencies"`
}

// ExchangeRateItem — курс одной цели.
// Currency — во что конвертируется база. В ответе GET поле называется currency.
// Rate — курс, который задал продавец.
// Complement — процент, добавленный к базовому курсу.
// OfficialRate — официальный курс. Это JSON-число и ggsel.Decimal, не float64:
// в примере Digiseller official_rate равен 1.090406, и float64 эту дробь не сохраняет.
// null в значении Decimal — ошибка разбора. null в *Decimal оставляет указатель пустым.
// В JSON уходит число, не строка.
type ExchangeRateItem struct {
	Currency     ExchangeCurrency `json:"currency"`
	Rate         Decimal          `json:"rate"`
	Bank         ExchangeBank     `json:"bank"`
	Complement   Decimal          `json:"complement"`
	OfficialRate Decimal          `json:"official_rate"`
}

// ExchangeRates читает курс кабинета.
// Запрос идёт на https://api.digiseller.com/api/sellers/currency, не на базу клиента seller.ggsel.com.
// token подставляется в query. Это тот же token v1, который клиент получает сам через POST /api_sellers/api/apilogin
// (seller_id, timestamp, sign = SHA256(api_key + timestamp)). Вызывающий token не передаёт и не видит.
// Секрет тот же: ключ API и id продавца. Нового ключа нет. Заголовка Authorization нет.
// Минимальное право token: [ Exchange rates ]: View.
// base необязателен. Допустимые значения: USD, RUB, EUR, UAH. Nil означает все базы.
// Ответ — конверт v1. retval 0 — успех, content — массив, не объект.
// retval не 0 — *APIError. Подробности в errors: code и message, оба строки. content при ошибке может быть null.
// Это безопасный GET, его можно повторять. 401 и отказ apilogin не повторяются.
// Error() не содержит ключ, sign и token.
// Страница Digiseller описывает и изменение курса через POST на тот же путь. Клиент POST не вызывает.
// complement на странице назван процентом, добавленным к базовому курсу. Как его применять, страница не задаёт.
func (c *Client) ExchangeRates(ctx context.Context, base *ExchangeBase) ([]ExchangeRate, error) {
	q := url.Values{}
	if base != nil {
		if !known(*base, ExchangeBaseUSD, ExchangeBaseRUB, ExchangeBaseEUR, ExchangeBaseUAH) {
			return nil, fmt.Errorf("ggsel: exchange rates: invalid base currency %q", *base)
		}
		q.Set("base_currency", string(*base))
	}
	var env struct {
		Content []ExchangeRate `json:"content"`
	}
	if err := c.do(ctx, call{
		method:    http.MethodGet,
		origin:    exchangeRateOrigin,
		path:      "/api/sellers/currency",
		query:     q,
		dest:      &env,
		auth:      authV1,
		retry:     true,
		errorPath: "/api/sellers/currency",
	}); err != nil {
		return nil, err
	}
	if env.Content == nil {
		env.Content = []ExchangeRate{}
	}
	for i := range env.Content {
		if env.Content[i].Currencies == nil {
			env.Content[i].Currencies = []ExchangeRateItem{}
		}
	}
	return env.Content, nil
}

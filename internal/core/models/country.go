package models

type Country struct {
	Id               int      `json:"id"`
	Name             string   `json:"country_name"`
	Code             string   `json:"country_code"`
	CodeAlpha3       string   `json:"country_code_alpha3"`
	Currency         string   `json:"country_currency"`
	CurrencyCode     string   `json:"country_currency_code"`
	CurrencyCodeList []string `json:"country_code_list"`
}

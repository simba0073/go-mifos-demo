package dto

type SavingsResponse struct {
	ID             int64   `json:"id"`
	AccountNo      string  `json:"accountNo"`
	AccountBalance float64 `json:"accountBalance"`
}

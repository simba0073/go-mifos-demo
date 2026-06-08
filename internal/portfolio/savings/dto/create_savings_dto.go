package dto

type CreateSavingsRequest struct {
	ClientID                          int64   `json:"clientId"`
	ProductID                         int64   `json:"productId"`
	SubmittedOnDate                   string  `json:"submittedOnDate"`
	FieldOfficerID                    string  `json:"fieldOfficerId"`
	ExternalID                        string  `json:"externalId"`
	NominalAnnualInterestRate         float64 `json:"nominalAnnualInterestRate"`
	InterestCompoundingPeriodType     int     `json:"interestCompoundingPeriodType"`
	InterestPostingPeriodType         int     `json:"interestPostingPeriodType"`
	InterestCalculationType           int     `json:"interestCalculationType"`
	InterestCalculationDaysInYearType int     `json:"interestCalculationDaysInYearType"`
	WithdrawalFeeForTransfers         bool    `json:"withdrawalFeeForTransfers"`
	LockinPeriodFrequency             int     `json:"lockinPeriodFrequency"`
	LockinPeriodFrequencyType         int     `json:"lockinPeriodFrequencyType"`
	AllowOverdraft                    bool    `json:"allowOverdraft"`
	EnforceMinRequiredBalance         bool    `json:"enforceMinRequiredBalance"`
	MinRequiredBalance                int64   `json:"minRequiredBalance"`
	DateFormat                        string  `json:"dateFormat"`
	MonthDayFormat                    string  `json:"monthDayFormat"`
	Locale                            string  `json:"locale"`
}

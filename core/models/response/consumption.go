package core_response

type ConsumptionResponse struct {
	MaxConsumptions            int  `json:"max_consumptions,omitempty"`
	TotalConsumptions          int  `json:"total_consumptions,omitempty"`
	AllowOverages              bool `json:"allow_overages,omitempty"`
	MaxOverages                int  `json:"max_overages,omitempty"`
	AllowUnlimitedConsumptions bool `json:"allow_unlimited_consumptions,omitempty"`
	AllowNegativeConsumptions  bool `json:"allow_negative_consumptions,omitempty"`
}

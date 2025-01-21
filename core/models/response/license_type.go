package core_response

type LicenseType string

func (LicenseType) Perpetual() LicenseType {
	return "perpetual"
}

func (LicenseType) Subscription() LicenseType {
	return "subscription"
}

func (LicenseType) TimeLimited() LicenseType {
	return "time-limited"
}

func (LicenseType) Consumption() LicenseType {
	return "consumption"
}

func (LicenseType) Unknown() LicenseType {
	return "unknown"
}

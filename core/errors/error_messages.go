package errors

func LicenseClientInitiateFail() Error {
	return Error{Message: "failed to initiate license client config"}
}

func LicenseManagerMalConfigured() Error {
	return Error{Message: "License Manager is not fully configured"}
}

func LicenseActivationFail() Error {
	return Error{Message: "license activation failed"}
}

func LicenseDataCreationFailed() Error {
	return Error{Message: "license data creation failed"}
}

func LicenseDataStorageFailed() Error {
	return Error{Message: "license data stroage failed"}
}

func LicenseDeActivationFail() Error {
	return Error{Message: "license deactivation failed"}
}

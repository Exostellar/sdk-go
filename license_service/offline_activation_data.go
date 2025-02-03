package license_service

import "time"

type OfflineActivationData struct {
	Data                   string
	OfflineActivationGuard OfflineActivationGuard
	IsActivation           bool
	UseGuard               bool
}

func (o OfflineActivationData) SetData()                   {}
func (o OfflineActivationData) SetUseGuard()               {}
func (o OfflineActivationData) SetOfflineActivationGuard() {}
func (o OfflineActivationData) SetIsActivation()           {}

type OfflineActivationGuard struct {
	// OfflineActivationGuard Id, not license Id, etc
	Id          string
	DeviceId    string
	DateCreated time.Time
}

func (g OfflineActivationGuard) IsValid() {}
func (g OfflineActivationGuard) IsEmpty() {}
func (g OfflineActivationGuard) Reset()   {}

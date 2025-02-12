package objects

import "time"

type OfflineActivationData struct {
	Data                   string
	OfflineActivationGuard OfflineActivationGuard
	IsActivation           bool
	UseGuard               bool
}

type OfflineActivationGuard struct {
	// OfflineActivationGuard Id, not license Id, etc
	Id          string
	DeviceId    string
	DateCreated time.Time
}

func (g OfflineActivationGuard) IsValid() bool {
	if g.Id == "" || g.DeviceId == "" {
		return false
	}
	// creation time must be in the past
	return time.Now().UTC().After(g.DateCreated)
}
func (g *OfflineActivationGuard) Reset() {
	g.Id = ""
}

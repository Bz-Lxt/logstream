package types

const (
	StatusQueued    = "queued"
	StatusSent      = "sent"
	StatusDeferred  = "deferred"
	StatusBounced   = "bounced"
	StatusAppended  = "appended"
)

func KnownStatus(s string) bool {
	switch s {
	case StatusQueued, StatusSent, StatusDeferred, StatusBounced, StatusAppended:
		return true
	default:
		return false
	}
}

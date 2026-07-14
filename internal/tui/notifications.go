package tui

import "time"

type NotifyType int

const (
	NotifyNone NotifyType = iota
	NotifyInfo
	NotifySuccess
	NotifyWarning
	NotifyError
)

type Notification struct {
	id       int
	message  string
	kind     NotifyType
	duration time.Duration
	sticky   bool
}

var notificationID int

func NewNotification(message string, kind NotifyType) Notification {
	if message == "" {
		return Notification{}
	}
	notificationID++
	sticky := kind == NotifyError
	return Notification{id: notificationID, message: message, kind: kind, duration: 4 * time.Second, sticky: sticky}
}

func (m *Model) setNotification(message string, kind NotifyType) {
	m.notify = NewNotification(message, kind)
}

func now() time.Time { return time.Now() }

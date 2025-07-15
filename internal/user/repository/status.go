package repository

import "errors"

var ErrUnknownStatus = errors.New("unknown status")

type UserStatus string

// Константы для статусов
const (
	Approved  UserStatus = "Approved"
	Denied    UserStatus = "Denied"
	Pending   UserStatus = "Pending"
	Requested UserStatus = "Requested"
	Granted   UserStatus = "Granted"
	Blocked   UserStatus = "Blocked"
)

func (s UserStatus) toStr() (string, error) {
	switch s {
	case Approved:
		return "Approved", nil
	case Pending:
		return "Pending", nil
	case Denied:
		return "Denied", nil
	case Requested:
		return "Access requested", nil
	case Granted:
		return "Access granted", nil
	case Blocked:
		return "Access blocked", nil
	default:
		return "", ErrUnknownStatus
	}
}

package keenetic

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
)

var (
	ErrMissRealm     = errors.New("missing realm")
	ErrMissChallenge = errors.New("missing challenge")
)

type Client struct {
	baseURL string
	client  *http.Client

	auth Auth
}

type Error struct {
	Message    string
	StatusCode int
	Statuses   []Status
}

type Status struct {
	Status  string `json:"status"`
	Code    string `json:"code"`
	Ident   string `json:"ident"`
	Message string `json:"message"`
}

func (e *Error) Error() string {
	if len(e.Statuses) > 0 {
		messages := make([]string, 0, len(e.Statuses))
		for _, s := range e.Statuses {
			if s.Message != "" {
				messages = append(messages, s.Message)
			}
		}
		if len(messages) > 0 {
			return fmt.Sprintf("keenetic HTTP %d: %s", e.StatusCode, strings.Join(messages, "; "))
		}
	}
	return fmt.Sprintf("keenetic: HTTP %d: %s", e.StatusCode, e.Message)
}

func (e *Error) IsError() bool {
	return slices.ContainsFunc(e.Statuses, func(s Status) bool {
		return s.Status == "error"
	})
}

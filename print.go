package vpndetectionhttp

import (
	"fmt"
	"net/http"

	"github.com/vpndetection-io/sdk-go/v6/middleware"
)

// Format prints OnBlocked and OnError beside the embedded options, which hide
// APIKey and a user and password in BaseURL as they print themselves. fmt cannot
// call a method through an unexported field, so a struct holding Options in one
// still prints them whole.
func (o Options) Format(state fmt.State, verb rune) {
	// Named fields: a type made from Options itself would keep the embedded
	// Format, which prints the embedded options alone.
	type options struct {
		Options   middleware.Options[*http.Request]
		OnBlocked func(w http.ResponseWriter, r *http.Request, lookup *middleware.Lookup)
		OnError   func(w http.ResponseWriter, r *http.Request, err error)
	}
	_, _ = fmt.Fprintf(state, fmt.FormatString(state, verb),
		options{Options: o.Options, OnBlocked: o.OnBlocked, OnError: o.OnError})
}

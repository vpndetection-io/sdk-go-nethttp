package vpndetectionhttp_test

import (
	"net/http"
	"slices"
	"testing"

	vpndetectionhttp "github.com/vpndetection-io/sdk-go-nethttp/v3"
	"github.com/vpndetection-io/sdk-go/v6/middleware"
)

// Some proxies write the visitor's address with its port.
func TestAForwardedAddressWithItsPortIsRefused(t *testing.T) {
	api := newAPI(t, "")
	call := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client:         api.client(t),
		IPSelector:     vpndetectionhttp.XFFIPSelector(1),
		BlockCondition: middleware.Conditions{{"is_vpn": true}},
	}})
	status, _ := call(map[string]string{"X-Forwarded-For": publicIP + ":51234"})
	if status != http.StatusForbidden {
		t.Errorf("status = %d, want 403", status)
	}
	if asked := api.addresses(); !slices.Equal(asked, []string{publicIP}) {
		t.Errorf("asked about %q, want %s without its port", asked, publicIP)
	}
}

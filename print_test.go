package vpndetectionhttp_test

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	vpndetectionhttp "github.com/vpndetection-io/sdk-go-nethttp/v3"
	"github.com/vpndetection-io/sdk-go/v6/middleware"
)

// Options are what an app logs at startup: they hold the key, and the adapter's
// own handlers beside the embedded options.
func TestPrintedOptionsShowEveryFieldAndNoKey(t *testing.T) {
	options := vpndetectionhttp.Options{
		Options: middleware.Options[*http.Request]{
			APIKey:  "s3cretkey",
			BaseURL: "https://alice:s3cretpw@api.example.test/v",
		},
		OnBlocked: func(http.ResponseWriter, *http.Request, *middleware.Lookup) {},
		OnError:   func(http.ResponseWriter, *http.Request, error) {},
	}
	type holding struct{ Middleware vpndetectionhttp.Options }
	for _, value := range []any{options, &options, holding{options}} {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q"} {
			if said := fmt.Sprintf(verb, value); strings.Contains(said, "s3cret") {
				t.Errorf("%s printed %s", verb, said)
			}
		}
	}

	printed := fmt.Sprintf("%+v", options)
	fields := reflect.TypeOf(options)
	for n := range fields.NumField() {
		if name := fields.Field(n).Name; !strings.Contains(printed, name+":") {
			t.Errorf("printed %s, which leaves %s out", printed, name)
		}
	}
	for _, want := range []string{"APIKey:[redacted]", "BaseURL:https://api.example.test/v", "OnBlocked:0x",
		"OnError:0x"} {
		if !strings.Contains(printed, want) {
			t.Errorf("printed %s, want it to say %s", printed, want)
		}
	}
}

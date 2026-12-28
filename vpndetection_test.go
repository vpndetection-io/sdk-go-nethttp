// The adapter, against a real http.Server on a real socket, with a real
// httptest.Server standing in for the API.
//
// A test server answers on the loopback, so the socket peer is a bogon and is
// answered locally without a request. Anything that needs a served answer
// therefore has to arrive wearing a public address, through a selector.

package vpndetectionhttp_test

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	vpndetectionhttp "github.com/vpndetection-io/sdk-go-nethttp/v3"
	vpndetection "github.com/vpndetection-io/sdk-go/v6"
	"github.com/vpndetection-io/sdk-go/v6/middleware"
)

const publicIP = "45.83.91.1"

type answer struct {
	IP       string `json:"ip"`
	IsVpn    bool   `json:"is_vpn"`
	IsBogon  bool   `json:"is_bogon"`
	Err      string `json:"err"`
	Attached bool   `json:"attached"`
	// Whether the lookup carries an answer: a failed one, a capped one included,
	// carries none.
	Answered bool `json:"answered"`
}

// A stand-in API that answers every lookup the same way and records the
// addresses it was asked about, which is what the client-address tests assert
// on rather than assume.
type fakeAPI struct {
	mu     sync.Mutex
	asked  []string
	body   string
	status int
	// What an error status answers with, and the Retry-After it carries, if any.
	errorBody  string
	retryAfter string
	hang       bool
	server     *httptest.Server
}

func newAPI(t *testing.T, body string) *fakeAPI {
	t.Helper()
	api := &fakeAPI{body: body}
	api.server = httptest.NewServer(http.HandlerFunc(api.serve))
	t.Cleanup(api.server.Close)
	return api
}

func (a *fakeAPI) serve(w http.ResponseWriter, r *http.Request) {
	if a.hang {
		<-r.Context().Done()
		return
	}
	ip := strings.TrimPrefix(r.URL.Path, "/")
	a.mu.Lock()
	a.asked = append(a.asked, ip)
	a.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	if a.status != 0 {
		if a.retryAfter != "" {
			w.Header().Set("Retry-After", a.retryAfter)
		}
		w.WriteHeader(a.status)
		if a.errorBody == "" {
			fmt.Fprint(w, `{"error":"boom"}`)
			return
		}
		fmt.Fprint(w, a.errorBody)
		return
	}
	body := a.body
	if body == "" {
		body = `"is_vpn":true,"vpn":{"provider":"nordvpn"}`
	}
	fmt.Fprintf(w, `{"ip":%q,%s}`, ip, body)
}

func (a *fakeAPI) addresses() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.asked...)
}

func (a *fakeAPI) client(t *testing.T, extra ...vpndetection.Option) *vpndetection.Client {
	t.Helper()
	options := append([]vpndetection.Option{
		vpndetection.WithBaseURL(a.server.URL),
		vpndetection.WithoutCache(),
		vpndetection.WithRetries(0),
	}, extra...)
	client, err := vpndetection.New(options...)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return client
}

func fixedIP(*http.Request) string { return publicIP }

// Stands up the middleware in front of a handler that reports what reached it.
func serve(t *testing.T, options vpndetectionhttp.Options) func(headers map[string]string) (int, answer) {
	t.Helper()
	mw, err := vpndetectionhttp.New(options)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lookup := vpndetectionhttp.FromContext(r.Context())
		out := answer{Attached: lookup != nil}
		if lookup != nil {
			out.IP = lookup.IP
			if lookup.Result != nil {
				out.Answered = true
				out.IsVpn = vpndetection.BoolValue(lookup.Result.IsVpn)
				out.IsBogon = lookup.Result.IsBogon
			}
			if lookup.Err != nil {
				out.Err = lookup.Err.Error()
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(out)
	}))
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return func(headers map[string]string) (int, answer) {
		request, err := http.NewRequest(http.MethodGet, server.URL+"/", nil)
		if err != nil {
			t.Fatalf("NewRequest: %v", err)
		}
		for name, value := range headers {
			request.Header.Set(name, value)
		}
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatalf("Do: %v", err)
		}
		defer response.Body.Close()
		raw, _ := io.ReadAll(response.Body)
		var out answer
		// Checked, not swallowed: when a middleware writes a refusal and then
		// lets the handler run anyway, both bodies land and the result is two
		// concatenated JSON documents. Ignoring the error turns that into a
		// zero-valued answer that looks exactly like a correct refusal.
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatalf("response body is not one JSON document (%v): %s", err, raw)
		}
		return response.StatusCode, out
	}
}

func TestEnrichesTheRequestAndLeavesTheDecisionToTheApp(t *testing.T) {
	api := newAPI(t, "")
	call := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client: api.client(t), IPSelector: fixedIP,
	}})

	status, out := call(nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	if !out.Attached || !out.IsVpn || out.IP != publicIP {
		t.Errorf("answer = %+v, want an attached VPN answer for %s", out, publicIP)
	}
	if got := api.addresses(); len(got) != 1 || got[0] != publicIP {
		t.Errorf("asked about %v, want [%s]", got, publicIP)
	}
}

func TestBlocksWhenTheConditionMatches(t *testing.T) {
	api := newAPI(t, "")
	call := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client:         api.client(t),
		IPSelector:     fixedIP,
		BlockCondition: middleware.Conditions{{"is_vpn": true}},
	}})
	if status, _ := call(nil); status != http.StatusForbidden {
		t.Errorf("status = %d, want 403", status)
	}

	clean := newAPI(t, `"is_vpn":false,"vpn":{}`)
	allowed := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client:         clean.client(t),
		IPSelector:     fixedIP,
		BlockCondition: middleware.Conditions{{"is_vpn": true}},
	}})
	if status, _ := allowed(nil); status != http.StatusOK {
		t.Errorf("status = %d, want 200 for a clean address", status)
	}
}

// is_bot is a paid plan's: a condition on it blocks a bot's address from a
// public peer and lets another address through.
func TestAnIsBotConditionBlocksABotsAddress(t *testing.T) {
	for body, want := range map[string]int{
		`"is_vpn":false,"is_bot":true`:  http.StatusForbidden,
		`"is_vpn":false,"is_bot":false`: http.StatusOK,
	} {
		api := newAPI(t, body)
		call := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
			Client:         api.client(t),
			IPSelector:     fixedIP,
			BlockCondition: middleware.Conditions{{"is_bot": true}},
		}})
		if status, _ := call(nil); status != want {
			t.Errorf("%s: status = %d, want %d", body, status, want)
		}
		if got := api.addresses(); len(got) != 1 || got[0] != publicIP {
			t.Errorf("%s: the API was asked about %v, want [%s]", body, got, publicIP)
		}
	}
}

// The handler must not run for a blocked request. Asserting only the status
// would pass even if it did, because the refusal is written first.
func TestABlockedRequestNeverReachesTheHandler(t *testing.T) {
	api := newAPI(t, "")
	call := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client:         api.client(t),
		IPSelector:     fixedIP,
		BlockCondition: middleware.Conditions{{"is_vpn": true}},
	}})
	status, out := call(nil)
	if status != http.StatusForbidden || out.Attached {
		t.Errorf("status = %d, attached = %v; the handler answered a blocked request",
			status, out.Attached)
	}
}

func TestAConditionReachesTheEvidenceFields(t *testing.T) {
	nord := newAPI(t, `"is_vpn":true,"vpn":{"provider":"nordvpn"}`)
	call := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client:     nord.client(t),
		IPSelector: fixedIP,
		BlockCondition: middleware.Conditions{
			{"vpn": middleware.BlockCondition{"provider": "mullvad"}},
		},
	}})
	if status, _ := call(nil); status != http.StatusOK {
		t.Errorf("status = %d, want 200; a different provider must not match", status)
	}

	mullvad := newAPI(t, `"is_vpn":true,"vpn":{"provider":"MULLVAD"}`)
	call2 := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client:     mullvad.client(t),
		IPSelector: fixedIP,
		BlockCondition: middleware.Conditions{
			{"vpn": middleware.BlockCondition{"provider": "mullvad"}},
		},
	}})
	if status, _ := call2(nil); status != http.StatusForbidden {
		t.Errorf("status = %d, want 403; a provider must compare without case", status)
	}
}

func TestOnBlockedReplacesTheRefusal(t *testing.T) {
	api := newAPI(t, "")
	call := serve(t, vpndetectionhttp.Options{
		Options: middleware.Options[*http.Request]{
			Client:         api.client(t),
			IPSelector:     fixedIP,
			BlockCondition: middleware.Conditions{{"is_vpn": true}},
		},
		OnBlocked: func(w http.ResponseWriter, _ *http.Request, lookup *middleware.Lookup) {
			w.WriteHeader(http.StatusTeapot)
			fmt.Fprintf(w, `{"why":%q}`, *lookup.Result.Vpn.Provider)
		},
	})
	status, _ := call(nil)
	if status != http.StatusTeapot {
		t.Errorf("status = %d, want 418", status)
	}
}

// Skip claims a request and no other: the one it claims passes unlooked, and the
// next, from the same public address, is classified and refused.
func TestSkipLeavesTheRequestUntouched(t *testing.T) {
	api := newAPI(t, "")
	call := serve(t, vpndetectionhttp.Options{
		Options: middleware.Options[*http.Request]{
			Client:         api.client(t),
			IPSelector:     fixedIP,
			BlockCondition: middleware.Conditions{{"is_vpn": true}},
			Skip:           func(r *http.Request) bool { return r.Header.Get("X-Health-Check") != "" },
		},
		// Answers with what is attached to the request it refuses.
		OnBlocked: func(w http.ResponseWriter, r *http.Request, _ *middleware.Lookup) {
			lookup := vpndetectionhttp.FromContext(r.Context())
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(answer{
				Attached: true, IP: lookup.IP, IsVpn: vpndetection.BoolValue(lookup.Result.IsVpn),
			})
		},
	})
	status, out := call(map[string]string{"X-Health-Check": "1"})
	if status != http.StatusOK || out.Attached {
		t.Errorf("status = %d, attached = %v; skip should claim the request", status, out.Attached)
	}
	if got := api.addresses(); len(got) != 0 {
		t.Errorf("asked about %v, want nothing", got)
	}

	status, out = call(nil)
	if status != http.StatusForbidden || !out.Attached || !out.IsVpn || out.IP != publicIP {
		t.Errorf("status = %d, answer = %+v; want the VPN answer for %s attached and refused", status, out, publicIP)
	}
	if got := api.addresses(); len(got) != 1 || got[0] != publicIP {
		t.Errorf("asked about %v, want [%s]", got, publicIP)
	}
}

func TestAFailingLookupLetsTheVisitorThrough(t *testing.T) {
	api := newAPI(t, "")
	api.status = http.StatusInternalServerError
	call := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client:         api.client(t),
		IPSelector:     fixedIP,
		BlockCondition: middleware.Conditions{{"is_vpn": true}},
	}})
	status, out := call(nil)
	if status != http.StatusOK {
		t.Errorf("status = %d, want 200; our outage must not become the customer's", status)
	}
	if out.Err == "" {
		t.Error("the reason should be on the context")
	}
}

func TestFailClosedBlocksOnAFailedLookup(t *testing.T) {
	api := newAPI(t, "")
	api.status = http.StatusInternalServerError
	call := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client:         api.client(t),
		IPSelector:     fixedIP,
		BlockCondition: middleware.Conditions{{"is_vpn": true}},
		FailClosed:     true,
	}})
	if status, _ := call(nil); status != http.StatusForbidden {
		t.Errorf("status = %d, want 403", status)
	}
}

// An answer without a key leaves out the AS's type, which is nil there: a
// condition on it, an empty string included, never matches, and the member is reported by its path, said once as a warning and
// as a 500 under OnMissingField error. Served, the same condition blocks.
func TestAConditionOnTheASsTypeIsReportedMissingAndNeverMatchedWithoutAKey(t *testing.T) {
	const asn = `"is_vpn":false,"asn":{"asn":9009,"name":"M247 Europe SRL","domain":"m247global.com",%s` +
		`"prefix":"146.70.116.0/24","country":"US","rpki_status":"valid"}`
	condition := middleware.Conditions{{"asn": middleware.BlockCondition{"type": middleware.AnyOf("hosting", "")}}}

	keyless := newAPI(t, fmt.Sprintf(asn, ""))
	warnings := &recorder{}
	call := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client:         keyless.client(t),
		IPSelector:     fixedIP,
		BlockCondition: condition,
		Logger:         slog.New(warnings),
	}})
	for range 2 {
		if status, _ := call(nil); status != http.StatusOK {
			t.Errorf("status = %d, want 200: the type is not in the answer", status)
		}
	}
	if got := warnings.seen(); len(got) != 1 || !strings.Contains(got[0], "asn.type") {
		t.Errorf("warned %q, want one warning naming asn.type", got)
	}

	failing := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client:         newAPI(t, fmt.Sprintf(asn, "")).client(t),
		IPSelector:     fixedIP,
		BlockCondition: condition,
		OnMissingField: middleware.MissingFieldError,
	}})
	if status, _ := failing(nil); status != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500 for a condition on a member the answer left out", status)
	}

	served := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client:         newAPI(t, fmt.Sprintf(asn, `"type":"hosting",`)).client(t),
		IPSelector:     fixedIP,
		BlockCondition: condition,
	}})
	if status, _ := served(nil); status != http.StatusForbidden {
		t.Errorf("status = %d, want 403 for a hosting network", status)
	}
}

// An answer with no is_vpn holds nil there: a condition on it never matches,
// and is reported as a plan gap, said once as a warning and as a 500 under
// OnMissingField error, while the handler still gets the answer. Served, the
// same condition blocks.
func TestAConditionOnIsVpnIsReportedMissingAndNeverMatchedWhereTheAnswerLeavesItOut(t *testing.T) {
	const basics = `"is_relay":false,"is_tor":false`
	condition := middleware.Conditions{{"is_vpn": true}}

	spent := newAPI(t, basics)
	warnings := &recorder{}
	call := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client:         spent.client(t),
		IPSelector:     fixedIP,
		BlockCondition: condition,
		Logger:         slog.New(warnings),
	}})
	for range 2 {
		status, out := call(nil)
		if status != http.StatusOK || !out.Attached || out.IsVpn {
			t.Errorf("status = %d, attached = %v, IsVpn = %v, want 200 with the answer attached and no VPN read",
				status, out.Attached, out.IsVpn)
		}
	}
	if got := warnings.seen(); len(got) != 1 || !strings.Contains(got[0], "is_vpn") {
		t.Errorf("warned %q, want one warning naming is_vpn", got)
	}

	failing := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client:         newAPI(t, basics).client(t),
		IPSelector:     fixedIP,
		BlockCondition: condition,
		OnMissingField: middleware.MissingFieldError,
	}})
	if status, _ := failing(nil); status != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500 for a condition on a member the answer left out", status)
	}

	served := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client:         newAPI(t, `"is_vpn":true,`+basics).client(t),
		IPSelector:     fixedIP,
		BlockCondition: condition,
	}})
	if status, _ := served(nil); status != http.StatusForbidden {
		t.Errorf("status = %d, want 403 for a VPN address", status)
	}
}

func TestOnMissingFieldErrorBecomesA500(t *testing.T) {
	free := newAPI(t, `"is_vpn":true`)
	call := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client:         free.client(t),
		IPSelector:     fixedIP,
		BlockCondition: middleware.Conditions{{"is_hosting": true}},
		OnMissingField: middleware.MissingFieldError,
	}})
	if status, _ := call(nil); status != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", status)
	}
}

// The test that matters. Every other assertion here would pass whether or not
// the selector is right, because a direct connection has nothing to confuse.
func TestAForgedXForwardedForIsIgnoredByDefault(t *testing.T) {
	forgery := map[string]string{"X-Forwarded-For": publicIP}

	plain := newAPI(t, "")
	untrusting := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client: plain.client(t),
	}})
	_, direct := untrusting(forgery)
	if direct.IP != "127.0.0.1" {
		t.Errorf("resolved %q, want the socket peer; the header is a forgery", direct.IP)
	}
	if got := plain.addresses(); len(got) != 0 {
		t.Errorf("asked about %v; a bogon is answered locally", got)
	}

	explicit := newAPI(t, "")
	viaSelector := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client:     explicit.client(t),
		IPSelector: vpndetectionhttp.XFFIPSelector(0),
	}})
	if _, out := viaSelector(forgery); out.IP != publicIP {
		t.Errorf("resolved %q, want %q", out.IP, publicIP)
	}
}

func TestAHeaderSelectorReadsTheEdgeThatWritesIt(t *testing.T) {
	api := newAPI(t, "")
	call := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client:     api.client(t),
		IPSelector: vpndetectionhttp.HeaderIPSelector("CF-Connecting-IP"),
	}})
	if _, out := call(map[string]string{"CF-Connecting-IP": "45.83.91.9"}); out.IP != "45.83.91.9" {
		t.Errorf("resolved %q, want 45.83.91.9", out.IP)
	}
	if _, out := call(nil); out.IP != "127.0.0.1" {
		t.Errorf("resolved %q, want the socket peer when the edge wrote no header", out.IP)
	}
}

func TestDepthCountsTrustedHopsFromTheRight(t *testing.T) {
	api := newAPI(t, "")
	call := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client:     api.client(t),
		IPSelector: vpndetectionhttp.XFFIPSelector(1),
	}})
	call(map[string]string{
		"X-Forwarded-For": publicIP + ", 70.41.3.18, 150.172.238.178",
	})
	if got := api.addresses(); len(got) != 1 || got[0] != "150.172.238.178" {
		t.Errorf("asked about %v, want [150.172.238.178]", got)
	}
}

// A proxy that adds a line of its own rather than appending to the visitor's
// leaves two X-Forwarded-For lines, which are one list (RFC 9110 section 5.3):
// the visitor's forged first line is not the trusted hop. Header.Get returns
// the first line alone, so through v3.0.1 the forgery was the address looked up.
func TestARepeatedXForwardedForReadsAsOneList(t *testing.T) {
	api := newAPI(t, "")
	guard := vpndetectionhttp.Must(vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client:     api.client(t),
		IPSelector: vpndetectionhttp.XFFIPSelector(1),
	}})
	handler := guard(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Add("X-Forwarded-For", "146.70.116.130")
	request.Header.Add("X-Forwarded-For", publicIP)
	handler.ServeHTTP(httptest.NewRecorder(), request)

	if got := api.addresses(); len(got) != 1 || got[0] != publicIP {
		t.Errorf("asked about %v, want [%s], the proxy's line", got, publicIP)
	}
}

// r.RemoteAddr carries a port, and an unstripped one reaches a lookup as a
// malformed address rather than as the client.
func TestTheDefaultSelectorStripsThePort(t *testing.T) {
	api := newAPI(t, "")
	call := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client: api.client(t), IPSelector: vpndetectionhttp.DefaultIPSelector,
	}})
	if _, out := call(nil); out.IP != "127.0.0.1" {
		t.Errorf("resolved %q, want a bare 127.0.0.1", out.IP)
	}
}

func TestAPrivateClientAddressIsAnsweredLocallyAndNeverBlocks(t *testing.T) {
	api := newAPI(t, "")
	call := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client:         api.client(t),
		BlockCondition: middleware.Conditions{{"is_vpn": true}},
	}})
	status, out := call(nil)
	if status != http.StatusOK {
		t.Errorf("status = %d; local development must not lock you out of your own app", status)
	}
	if !out.IsBogon {
		t.Error("a loopback address should be answered locally")
	}
	if got := api.addresses(); len(got) != 0 {
		t.Errorf("asked about %v, want nothing", got)
	}
}

func TestTheDeadlineBoundsTheRequest(t *testing.T) {
	api := newAPI(t, "")
	api.hang = true
	call := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		Client:         api.client(t),
		IPSelector:     fixedIP,
		Timeout:        150 * time.Millisecond,
		BlockCondition: middleware.Conditions{{"is_vpn": true}},
	}})
	started := time.Now()
	status, out := call(nil)
	if status != http.StatusOK || out.Err == "" {
		t.Errorf("status = %d, err = %q; want a fail-open with the reason recorded", status, out.Err)
	}
	if elapsed := time.Since(started); elapsed > 3*time.Second {
		t.Errorf("the visitor was held %v, past the budget", elapsed)
	}
}

func TestAConditionThatConstrainsNothingIsRefused(t *testing.T) {
	for _, condition := range []middleware.Conditions{
		{{"is_vpn": false}},
		{{}},
	} {
		if _, err := vpndetectionhttp.New(vpndetectionhttp.Options{
			Options: middleware.Options[*http.Request]{BlockCondition: condition},
		}); err == nil {
			t.Errorf("New accepted %v, which would block every request", condition)
		}
	}
}

// A list of terms is any-of from a public peer, and a term no answer can match is
// refused where the middleware is built, rather than blocking nobody.
func TestAListOfTermsIsAnyOfAndATermNoAnswerMatchesIsRefused(t *testing.T) {
	condition := middleware.Conditions{
		{"vpn": middleware.BlockCondition{"provider": []string{"mullvad", "nordvpn"}}},
	}
	for provider, want := range map[string]int{"NordVPN": http.StatusForbidden, "proton": http.StatusOK} {
		api := newAPI(t, fmt.Sprintf(`"is_vpn":true,"vpn":{"provider":%q}`, provider))
		call := serve(t, vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
			Client:         api.client(t),
			IPSelector:     fixedIP,
			BlockCondition: condition,
		}})
		status, out := call(nil)
		if status != want {
			t.Errorf("%s: status = %d, want %d", provider, status, want)
		}
		if want == http.StatusOK && (!out.Attached || !out.IsVpn) {
			t.Errorf("%s: the handler saw attached %v and is_vpn %v, want the answer",
				provider, out.Attached, out.IsVpn)
		}
		if got := api.addresses(); len(got) != 1 || got[0] != publicIP {
			t.Errorf("%s: the API was asked about %v, want [%s]", provider, got, publicIP)
		}
	}

	provider := "nordvpn"
	for name, term := range map[string]any{"a pointer": &provider, "a Bound with no limit": middleware.Bound{}} {
		_, err := vpndetectionhttp.New(vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
			BlockCondition: middleware.Conditions{{"vpn": middleware.BlockCondition{"provider": term}}},
		}})
		if err == nil {
			t.Errorf("New accepted %s, which no answer matches", name)
		}
	}
}

// The README's own setup, an APIKey and nothing else. Through sdk-go v5.5.0 New
// refused it, and Must panicked, because the core passed the unset BaseURL on.
// The README's app as written: the middleware built from an API key alone, so
// the client, the base URL and the transport are the SDK's defaults, around its
// mux. The default transport answers for the API's host alone, which is why this
// test swaps a global and never runs in parallel. A recorder rather than a
// socket, since only a request built here can come from a public peer.
func TestTheREADMEsAppLooksUpTheVisitorWithOnlyAnAPIKey(t *testing.T) {
	for _, key := range []string{"key", ""} {
		t.Run("key "+map[bool]string{true: "set", false: "unset"}[key != ""], func(t *testing.T) {
			api := &apiHost{}
			saved := http.DefaultTransport
			http.DefaultTransport = api
			t.Cleanup(func() { http.DefaultTransport = saved })

			var options vpndetectionhttp.Options
			options.APIKey = key
			options.BlockCondition = vpndetectionhttp.Conditions{{"is_tor": true}}
			check := vpndetectionhttp.Must(options)
			mux := http.NewServeMux()
			mux.Handle("POST /files", check(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				visitor := vpndetectionhttp.FromContext(r.Context())
				if visitor != nil && visitor.Result != nil && vpndetection.BoolValue(visitor.Result.IsVpn) {
					http.Error(w, "Confirm your email address, then send the file again.", http.StatusForbidden)
					return
				}
				w.WriteHeader(http.StatusCreated)
			})))

			// The socket peer is the visitor, and a forged header names nobody.
			request := httptest.NewRequest(http.MethodPost, "/files", nil)
			request.RemoteAddr = publicIP + ":4567"
			request.Header.Set("X-Forwarded-For", "45.83.91.9")
			recorder := httptest.NewRecorder()
			mux.ServeHTTP(recorder, request)
			if body := recorder.Body.String(); !strings.HasPrefix(body, "Confirm your email address") {
				t.Errorf("answered %d %q, want the VPN visitor asked for an email", recorder.Code, body)
			}
			if got := api.last(); got.path != "/"+publicIP || got.auth != map[bool]string{true: "Bearer key"}[key != ""] {
				t.Errorf("asked %+v, want /%s with the key only when one is set", got, publicIP)
			}
		})
	}
}

// The API's host, answering every lookup as a VPN visitor and recording what it
// was asked. Any other host is refused, so nothing leaves the test.
type apiHost struct {
	mu   sync.Mutex
	sent []apiRequest
}

type apiRequest struct{ path, auth string }

func (a *apiHost) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.URL.Host != "api.vpndetection.io" {
		return nil, fmt.Errorf("unexpected host %q", request.URL.Host)
	}
	a.mu.Lock()
	a.sent = append(a.sent, apiRequest{path: request.URL.Path, auth: request.Header.Get("Authorization")})
	a.mu.Unlock()
	ip := strings.TrimPrefix(request.URL.Path, "/")
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(fmt.Sprintf(`{"ip":%q,"is_vpn":true}`, ip))),
		Request:    request,
	}, nil
}

func (a *apiHost) last() apiRequest {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.sent) == 0 {
		return apiRequest{}
	}
	return a.sent[len(a.sent)-1]
}

// The options embed the middleware's, which hides the key when printed, so
// logging these gives it away no more than logging those.
func TestPrintedOptionsHoldNoKey(t *testing.T) {
	options := vpndetectionhttp.Options{Options: middleware.Options[*http.Request]{
		APIKey: "s3cretkey", BaseURL: "https://alice:s3cretpw@api.example.test",
	}}
	for _, verb := range []string{"%v", "%+v", "%#v"} {
		for _, value := range []any{options, &options} {
			if said := fmt.Sprintf(verb, value); strings.Contains(said, "s3cret") {
				t.Errorf("%s printed %s", verb, said)
			}
		}
	}
}

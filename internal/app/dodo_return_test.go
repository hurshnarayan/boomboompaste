package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDodoReturnStatus(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "succeeded", want: "succeeded"},
		{input: "pending", want: "pending"},
		{input: "processing", want: "pending"},
		{input: "failed", want: "error"},
		{input: "expired", want: "error"},
		{input: "CANCELED", want: "cancelled"},
	}
	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			if got := dodoReturnStatus(test.input); got != test.want {
				t.Fatalf("dodoReturnStatus(%q) = %q, want %q", test.input, got, test.want)
			}
		})
	}
}

func TestDodoReturnPageRendersStatusAndPolling(t *testing.T) {
	recorder := httptest.NewRecorder()
	(&App{}).writeDodoReturnPage(recorder, "pending", dodoReturnMessage("pending"))

	body := recorder.Body.String()
	for _, want := range []string{
		`data-status="pending"`,
		"Confirming your payment…",
		`fetch("/billing/status" + window.location.search`,
		`throw new Error("Payment status request failed");`,
		`id="checkAgain"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("return page is missing %q", want)
		}
	}
	if got := recorder.Header().Get("Content-Security-Policy"); !strings.Contains(got, "connect-src 'self'") {
		t.Errorf("return page CSP does not allow same-origin status checks: %q", got)
	}
}

func TestDodoReturnShowsVerificationError(t *testing.T) {
	app := &App{
		dodo: &dodoPayments{
			pending: make(map[string]*pendingDodoCheckout),
		},
	}
	request := httptest.NewRequest(http.MethodGet, "/billing/return?state=missing&subscription_id=sub_test123", nil)
	recorder := httptest.NewRecorder()

	app.handleDodoReturn(recorder, request)

	body := recorder.Body.String()
	for _, want := range []string{
		`id="checkoutStatus" data-status="error"`,
		"We couldn&#39;t verify your payment. Please return to Sizzie and check your billing status before trying again.",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("return page is missing %q", want)
		}
	}
}

func TestDodoReturnDoesNotShowProviderErrorDetails(t *testing.T) {
	const stateID = "state_provider_error"
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"message":"This API key requires customers:write permission."}`))
	}))
	defer api.Close()

	app := &App{
		dodo: &dodoPayments{
			apiKey:  "dodo_test_secret",
			mode:    "test",
			baseURL: api.URL,
			client:  api.Client(),
			pending: map[string]*pendingDodoCheckout{
				stateID: {
					state:     stateID,
					sessionID: "cks_provider_error",
					plan:      "pro",
					productID: "pdt_pro",
					email:     "buyer@example.com",
					status:    "pending",
					createdAt: time.Now(),
				},
			},
		},
	}
	request := httptest.NewRequest(http.MethodGet, "/billing/return?state="+stateID, nil)
	recorder := httptest.NewRecorder()

	app.handleDodoReturn(recorder, request)

	body := recorder.Body.String()
	if !strings.Contains(body, "We couldn&#39;t verify your payment.") {
		t.Fatal("return page did not show a plain-language payment error")
	}
	for _, technicalDetail := range []string{"403", "customers:write", "API key requires"} {
		if strings.Contains(body, technicalDetail) {
			t.Errorf("return page exposed provider detail %q", technicalDetail)
		}
	}
}

func TestDodoReturnReportsAnnualFailureBeforeSubscriptionLookup(t *testing.T) {
	const (
		stateID   = "state_failed_annual"
		sessionID = "cks_failed_annual"
	)
	subscriptionRequests := 0
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/checkouts/" + sessionID:
			_ = json.NewEncoder(w).Encode(dodoCheckoutSessionStatus{
				ID:            sessionID,
				PaymentStatus: stringPointer("failed"),
			})
		default:
			subscriptionRequests++
			http.NotFound(w, r)
		}
	}))
	defer api.Close()

	app := &App{
		account: AccountState{Plan: "free"},
		dodo: &dodoPayments{
			apiKey:  "dodo_test_secret",
			mode:    "test",
			baseURL: api.URL,
			client:  api.Client(),
			pending: map[string]*pendingDodoCheckout{
				stateID: {
					state:     stateID,
					sessionID: sessionID,
					plan:      "pro",
					productID: "pdt_pro_annual",
					email:     "buyer@example.com",
					status:    "pending",
					createdAt: time.Now(),
				},
			},
		},
	}
	request := httptest.NewRequest(http.MethodGet,
		"/billing/return?state="+stateID+"&subscription_id=sub_failed_annual", nil)
	recorder := httptest.NewRecorder()

	app.handleDodoReturn(recorder, request)

	body := recorder.Body.String()
	if !strings.Contains(body, "We couldn&#39;t confirm this payment") {
		t.Fatal("return page did not report the failed annual payment")
	}
	if subscriptionRequests != 0 {
		t.Fatalf("made %d subscription requests for a failed payment", subscriptionRequests)
	}
}

func TestDodoReturnConfirmsSavedSessionWithoutPaymentIDQuery(t *testing.T) {
	const (
		stateID   = "state_for_return"
		sessionID = "cks_return123"
		paymentID = "pay_return123"
	)
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/checkouts/" + sessionID:
			_ = json.NewEncoder(w).Encode(dodoCheckoutSessionStatus{
				ID:            sessionID,
				PaymentID:     stringPointer(paymentID),
				PaymentStatus: stringPointer("succeeded"),
			})
		case "/payments/" + paymentID:
			_ = json.NewEncoder(w).Encode(dodoPaymentResponse{
				PaymentID:         paymentID,
				CheckoutSessionID: stringPointer(sessionID),
				Status:            "succeeded",
				Customer:          dodoCustomer{Email: "buyer@example.com"},
				ProductCart:       []dodoProductItem{{ProductID: "pdt_lifetime", Quantity: 1}},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer api.Close()

	app := &App{
		configDir: t.TempDir(),
		account:   AccountState{SignedIn: true, Email: "buyer@example.com", Plan: "free"},
		dodo: &dodoPayments{
			apiKey:  "dodo_test_secret",
			mode:    "test",
			baseURL: api.URL,
			client:  api.Client(),
			pending: map[string]*pendingDodoCheckout{
				stateID: {
					state:     stateID,
					sessionID: sessionID,
					plan:      "lifetime",
					productID: "pdt_lifetime",
					email:     "buyer@example.com",
					status:    "pending",
					createdAt: time.Now(),
				},
			},
		},
	}
	request := httptest.NewRequest(http.MethodGet, "/billing/return?state="+stateID, nil)
	recorder := httptest.NewRecorder()

	app.handleDodoReturn(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("return handler status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if !strings.Contains(recorder.Body.String(), `id="checkoutStatus" data-status="succeeded"`) {
		t.Fatal("return page did not render the confirmed status")
	}
	if app.account.PlanStatus != "active" {
		t.Fatalf("plan status = %q, want active", app.account.PlanStatus)
	}
}

func TestDodoReturnUsesPaymentIDWhenSessionHasNotCaughtUp(t *testing.T) {
	const (
		stateID   = "state_callback_payment"
		sessionID = "cks_callback123"
		paymentID = "pay_callback123"
	)
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/checkouts/" + sessionID:
			_ = json.NewEncoder(w).Encode(dodoCheckoutSessionStatus{ID: sessionID})
		case "/payments/" + paymentID:
			_ = json.NewEncoder(w).Encode(dodoPaymentResponse{
				PaymentID:         paymentID,
				CheckoutSessionID: stringPointer(sessionID),
				Status:            "succeeded",
				Customer:          dodoCustomer{Email: "buyer@example.com"},
				ProductCart:       []dodoProductItem{{ProductID: "pdt_lifetime", Quantity: 1}},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer api.Close()

	app := &App{
		configDir: t.TempDir(),
		account:   AccountState{SignedIn: true, Email: "buyer@example.com", Plan: "free"},
		dodo: &dodoPayments{
			apiKey:  "dodo_test_secret",
			mode:    "test",
			baseURL: api.URL,
			client:  api.Client(),
			pending: map[string]*pendingDodoCheckout{
				stateID: {
					state:     stateID,
					sessionID: sessionID,
					plan:      "lifetime",
					productID: "pdt_lifetime",
					email:     "buyer@example.com",
					status:    "pending",
					createdAt: time.Now(),
				},
			},
		},
	}
	request := httptest.NewRequest(http.MethodGet,
		"/billing/return?state="+stateID+"&payment_id="+paymentID, nil)
	recorder := httptest.NewRecorder()

	app.handleDodoReturn(recorder, request)

	if !strings.Contains(recorder.Body.String(), `id="checkoutStatus" data-status="succeeded"`) {
		t.Fatal("return page did not confirm payment using the callback payment ID")
	}
	if app.account.PlanStatus != "active" {
		t.Fatalf("plan status = %q, want active", app.account.PlanStatus)
	}
}

func TestDodoReturnRecoversAnnualPaymentButWaitsForSubscription(t *testing.T) {
	const (
		stateID   = "state_recovered_annual"
		sessionID = "cks_recovered_annual"
		paymentID = "pay_recovered_annual"
		productID = "pdt_annual_test"
	)
	paidAt := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/checkouts/" + sessionID:
			_ = json.NewEncoder(w).Encode(dodoCheckoutSessionStatus{
				ID:            sessionID,
				PaymentID:     stringPointer(paymentID),
				PaymentStatus: stringPointer("succeeded"),
			})
		case "/payments/" + paymentID:
			_ = json.NewEncoder(w).Encode(dodoPaymentResponse{
				PaymentID:         paymentID,
				CheckoutSessionID: stringPointer(sessionID),
				Status:            "succeeded",
				CreatedAt:         paidAt,
				Customer:          dodoCustomer{Email: "buyer@example.com"},
				Metadata: map[string]string{
					"sizzie_plan":  "pro",
					"sizzie_state": stateID,
				},
				ProductCart: []dodoProductItem{{ProductID: productID, Quantity: 1}},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer api.Close()

	app := &App{
		configDir: t.TempDir(),
		account:   AccountState{SignedIn: true, Email: "buyer@example.com", Plan: "free"},
		dodo: &dodoPayments{
			apiKey:             "dodo_test_secret",
			mode:               "test",
			baseURL:            api.URL,
			proAnnualProduct:   productID,
			proLifetimeProduct: "pdt_lifetime_test",
			client:             api.Client(),
			pending:            make(map[string]*pendingDodoCheckout),
		},
	}
	request := httptest.NewRequest(http.MethodGet,
		"/billing/return?state="+stateID+"&payment_id="+paymentID+"&status=succeeded", nil)
	recorder := httptest.NewRecorder()

	app.handleDodoReturn(recorder, request)

	if !strings.Contains(recorder.Body.String(), `id="checkoutStatus" data-status="pending"`) {
		t.Fatal("return page should keep an annual payment pending until its subscription is verified")
	}
	account := app.GetAccountState()
	if account.Plan != "free" || account.PlanStatus == "active" {
		t.Fatalf("annual payment without a subscription must not activate Pro: %#v", account)
	}
	pending := app.dodo.pending[stateID]
	if pending == nil || pending.paymentID != paymentID || pending.sessionID != sessionID {
		t.Fatalf("annual checkout was not recovered for later subscription verification: %#v", pending)
	}
}

func TestDodoReturnRecoversSubscriptionWithoutPaymentProductCart(t *testing.T) {
	const (
		stateID        = "state_recovered_subscription"
		sessionID      = "cks_recovered_subscription"
		paymentID      = "pay_recovered_subscription"
		subscriptionID = "sub_recovered_subscription"
		productID      = "pdt_annual_test"
	)
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/checkouts/" + sessionID:
			_ = json.NewEncoder(w).Encode(dodoCheckoutSessionStatus{
				ID:            sessionID,
				PaymentID:     stringPointer(paymentID),
				PaymentStatus: stringPointer("succeeded"),
			})
		case "/payments/" + paymentID:
			_ = json.NewEncoder(w).Encode(dodoPaymentResponse{
				PaymentID:         paymentID,
				CheckoutSessionID: stringPointer(sessionID),
				SubscriptionID:    subscriptionID,
				Status:            "succeeded",
				Customer:          dodoCustomer{Email: "buyer@example.com"},
				Metadata: map[string]string{
					"sizzie_plan":  "pro",
					"sizzie_state": stateID,
				},
			})
		case "/subscriptions/" + subscriptionID:
			_ = json.NewEncoder(w).Encode(dodoSubscriptionResponse{
				SubscriptionID:             subscriptionID,
				ProductID:                  productID,
				Status:                     "active",
				PaymentFrequencyCount:      1,
				PaymentFrequencyInterval:   "year",
				SubscriptionPeriodCount:    20,
				SubscriptionPeriodInterval: "year",
				Customer:                   dodoCustomer{Email: "buyer@example.com"},
				Metadata: map[string]string{
					"sizzie_plan":  "pro",
					"sizzie_state": stateID,
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer api.Close()

	app := &App{
		configDir: t.TempDir(),
		account:   AccountState{SignedIn: true, Email: "buyer@example.com", Plan: "free"},
		dodo: &dodoPayments{
			apiKey:             "dodo_test_secret",
			mode:               "test",
			baseURL:            api.URL,
			proAnnualProduct:   productID,
			proLifetimeProduct: "pdt_lifetime_test",
			client:             api.Client(),
			pending:            make(map[string]*pendingDodoCheckout),
		},
	}
	request := httptest.NewRequest(http.MethodGet,
		"/billing/return?state="+stateID+"&payment_id="+paymentID, nil)
	recorder := httptest.NewRecorder()

	app.handleDodoReturn(recorder, request)

	if !strings.Contains(recorder.Body.String(), `id="checkoutStatus" data-status="succeeded"`) {
		t.Fatal("return page did not confirm the recovered subscription payment")
	}
	account := app.GetAccountState()
	if account.Plan != "pro" || account.SubscriptionID != subscriptionID ||
		account.BillingCycle != "year" {
		t.Fatalf("expected a verified recurring Pro plan, got %#v", account)
	}
}

func TestDodoPaymentAPIReportsFinalAndNonFinalStatuses(t *testing.T) {
	for _, test := range []struct {
		name          string
		paymentStatus string
		notFound      bool
		want          string
	}{
		{name: "processing", paymentStatus: "processing", want: "pending"},
		{name: "failed", paymentStatus: "failed", want: "failed"},
		{name: "payment lookup not ready", notFound: true, want: "pending"},
	} {
		t.Run(test.name, func(t *testing.T) {
			const (
				stateID   = "state_payment_pending"
				sessionID = "cks_payment_pending"
				paymentID = "pay_payment_pending"
			)
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/checkouts/" + sessionID:
					_ = json.NewEncoder(w).Encode(dodoCheckoutSessionStatus{ID: sessionID})
				case "/payments/" + paymentID:
					if test.notFound {
						http.NotFound(w, r)
						return
					}
					_ = json.NewEncoder(w).Encode(dodoPaymentResponse{
						PaymentID:         paymentID,
						CheckoutSessionID: stringPointer(sessionID),
						Status:            test.paymentStatus,
						Customer:          dodoCustomer{Email: "buyer@example.com"},
						ProductCart:       []dodoProductItem{{ProductID: "pdt_lifetime", Quantity: 1}},
					})
				default:
					http.NotFound(w, r)
				}
			}))
			defer api.Close()

			app := &App{
				account: AccountState{Plan: "free"},
				dodo: &dodoPayments{
					apiKey:  "dodo_test_secret",
					mode:    "test",
					baseURL: api.URL,
					client:  api.Client(),
					pending: map[string]*pendingDodoCheckout{
						stateID: {
							state:     stateID,
							sessionID: sessionID,
							plan:      "lifetime",
							productID: "pdt_lifetime",
							email:     "buyer@example.com",
							status:    "pending",
							createdAt: time.Now(),
						},
					},
				},
			}

			got, err := app.resolveDodoReturn(t.Context(), stateID, "", paymentID)
			if err != nil {
				t.Fatalf("resolveDodoReturn: %v", err)
			}
			if got.Status != test.want || app.account.Plan != "free" {
				t.Fatalf("status = %q, want %q; account %#v", got.Status, test.want, app.account)
			}
		})
	}
}

func TestDodoCheckoutStatusReportsTerminalResultWithoutPaymentID(t *testing.T) {
	tests := []struct {
		name          string
		plan          string
		paymentStatus string
		want          string
	}{
		{name: "failed annual payment before subscription verification", plan: "pro", paymentStatus: "failed", want: "failed"},
		{name: "declined lifetime payment", plan: "lifetime", paymentStatus: "declined", want: "failed"},
		{name: "payment method can still be retried", plan: "lifetime", paymentStatus: "requires_payment_method", want: "pending"},
		{name: "processing remains pending", plan: "lifetime", paymentStatus: "processing", want: "pending"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			const (
				stateID   = "state_for_status"
				sessionID = "cks_status123"
			)
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/checkouts/"+sessionID {
					http.NotFound(w, r)
					return
				}
				_ = json.NewEncoder(w).Encode(dodoCheckoutSessionStatus{
					ID:            sessionID,
					PaymentStatus: stringPointer(test.paymentStatus),
				})
			}))
			defer api.Close()

			app := &App{
				account: AccountState{Plan: "free"},
				dodo: &dodoPayments{
					apiKey:  "dodo_test_secret",
					mode:    "test",
					baseURL: api.URL,
					client:  api.Client(),
					pending: map[string]*pendingDodoCheckout{
						stateID: {
							state:     stateID,
							sessionID: sessionID,
							plan:      test.plan,
							productID: "pdt_test",
							email:     "buyer@example.com",
							status:    "pending",
							createdAt: time.Now(),
						},
					},
				},
			}

			got, err := app.getDodoCheckoutStatus(t.Context(), stateID)
			if err != nil {
				t.Fatalf("getDodoCheckoutStatus: %v", err)
			}
			if got.Status != test.want {
				t.Fatalf("status = %q, want %q", got.Status, test.want)
			}
		})
	}
}

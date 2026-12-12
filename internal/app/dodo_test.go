package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDodoCheckoutStatusActivatesOnlyVerifiedPayment(t *testing.T) {
	const (
		sessionID = "cks_test123"
		paymentID = "pay_test123"
	)
	var received dodoCheckoutSessionRequest
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer dodo_test_secret" {
			t.Errorf("unexpected authorization header: %q", r.Header.Get("Authorization"))
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/checkouts":
			if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
				t.Errorf("decode checkout request: %v", err)
			}
			_ = json.NewEncoder(w).Encode(dodoCheckoutSessionResponse{
				SessionID:   sessionID,
				CheckoutURL: "https://test.checkout.dodopayments.com/session/" + sessionID,
			})
		case r.Method == http.MethodGet && r.URL.Path == "/checkouts/"+sessionID:
			_ = json.NewEncoder(w).Encode(dodoCheckoutSessionStatus{
				ID:            sessionID,
				PaymentID:     stringPointer(paymentID),
				PaymentStatus: stringPointer("succeeded"),
			})
		case r.Method == http.MethodGet && r.URL.Path == "/payments/"+paymentID:
			_ = json.NewEncoder(w).Encode(dodoPaymentResponse{
				PaymentID:         paymentID,
				CheckoutSessionID: stringPointer(sessionID),
				Status:            "succeeded",
				TotalAmount:       1500,
				Currency:          "USD",
				CreatedAt:         time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC),
				Customer:          dodoCustomer{Email: "buyer@example.com", Name: "Buyer"},
				ProductCart:       []dodoProductItem{{ProductID: "pdt_pro", Quantity: 1}},
			})
		default:
			t.Errorf("unexpected Dodo request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer api.Close()

	app := &App{
		account: AccountState{
			SignedIn:    true,
			Email:       "buyer@example.com",
			DisplayName: "Buyer",
			Plan:        "free",
			Invoices:    []InvoiceItem{},
		},
		baseURL: "http://127.0.0.1:41111/",
		dodo: &dodoPayments{
			apiKey:        "dodo_test_secret",
			mode:          "test",
			baseURL:       api.URL,
			proProduct:    "pdt_pro",
			studioProduct: "pdt_studio",
			client:        api.Client(),
			pending:       make(map[string]*pendingDodoCheckout),
		},
		configDir: t.TempDir(),
	}
	launch, err := app.startDodoCheckout("pro")
	if err != nil {
		t.Fatalf("start Dodo checkout: %v", err)
	}

	status, err := app.getDodoCheckoutStatus(context.Background(), launch.State)
	if err != nil {
		t.Fatalf("get checkout status: %v", err)
	}
	if status.Status != "succeeded" || status.Account == nil || status.Account.Plan != "pro" {
		t.Fatalf("expected verified Pro activation, got %#v", status)
	}
	if status.Account.SeatsMax != 1 {
		t.Fatalf("expected Pro activation to allow one device, got %d", status.Account.SeatsMax)
	}
	if len(received.ProductCart) != 1 || received.ProductCart[0] != (dodoProductItem{ProductID: "pdt_pro", Quantity: 1}) {
		t.Fatalf("unexpected product cart: %#v", received.ProductCart)
	}
	if !strings.HasPrefix(received.ReturnURL, "http://127.0.0.1:41111/billing/return?state=") ||
		!strings.HasSuffix(received.ReturnURL, url.QueryEscape(launch.State)) {
		t.Fatalf("unexpected local callback URL: %q", received.ReturnURL)
	}
	if got := app.account.Invoices; len(got) != 1 || got[0].Status != "paid" {
		t.Fatalf("expected a paid invoice, got %#v", got)
	}
	if _, err := os.Stat(filepath.Join(app.configDir, "state.json")); err != nil {
		t.Fatalf("expected activated state to be persisted: %v", err)
	}
}

func TestDodoCheckoutDoesNotActivateMismatchedPayment(t *testing.T) {
	const (
		stateID   = "state_for_test"
		sessionID = "cks_test123"
		paymentID = "pay_test123"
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
				Customer:          dodoCustomer{Email: "other@example.com"},
				ProductCart:       []dodoProductItem{{ProductID: "pdt_pro", Quantity: 1}},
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
					plan:      "pro",
					productID: "pdt_pro",
					email:     "buyer@example.com",
					status:    "pending",
					createdAt: time.Now(),
				},
			},
		},
	}

	if err := app.confirmDodoPayment(context.Background(), stateID, paymentID); err == nil {
		t.Fatal("expected mismatched customer payment to be rejected")
	}
	if app.account.Plan != "free" || len(app.account.Invoices) != 0 {
		t.Fatalf("mismatched payment must not change account: %#v", app.account)
	}
}

func TestDodoCheckoutURLAllowlist(t *testing.T) {
	dodo := &dodoPayments{mode: "test"}
	for _, test := range []struct {
		url   string
		valid bool
	}{
		{url: "https://test.checkout.dodopayments.com/session/cks_123", valid: true},
		{url: "http://test.checkout.dodopayments.com/session/cks_123"},
		{url: "https://test.checkout.dodopayments.com.attacker.test/session/cks_123"},
		{url: "https://checkout.dodopayments.com/session/cks_123"},
		{url: "https://user@test.checkout.dodopayments.com/session/cks_123"},
	} {
		if got := dodo.validCheckoutURL(test.url); got != test.valid {
			t.Errorf("validCheckoutURL(%q) = %t, want %t", test.url, got, test.valid)
		}
	}
}

func TestDodoLiveModeIsDisabledInDesktopBuild(t *testing.T) {
	dodo := &dodoPayments{mode: "live", apiKey: "dodo_live_secret"}
	if _, err := dodo.productForPlan("pro"); err == nil {
		t.Fatal("expected live checkout to require a hosted backend")
	}
}

func stringPointer(value string) *string {
	return &value
}

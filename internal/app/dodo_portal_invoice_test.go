package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestCreateDodoCustomerPortalSessionBackfillsCustomerID(t *testing.T) {
	const (
		customerID     = "cus_test123"
		subscriptionID = "sub_test123"
	)
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer dodo_test_secret" {
			t.Errorf("unexpected authorization header: %q", r.Header.Get("Authorization"))
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/subscriptions/"+subscriptionID:
			_ = json.NewEncoder(w).Encode(dodoSubscriptionResponse{
				SubscriptionID: subscriptionID,
				Customer: dodoCustomer{
					CustomerID: customerID,
					Email:      "buyer@example.com",
				},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/customers/"+customerID+"/customer-portal/session":
			_ = json.NewEncoder(w).Encode(dodoCustomerPortalSessionResponse{
				Link: "https://test.customer.dodopayments.com/session/test123",
			})
		default:
			t.Errorf("unexpected Dodo request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer api.Close()

	app := &App{
		account: AccountState{
			SignedIn:       true,
			Email:          "buyer@example.com",
			Plan:           "pro",
			PlanStatus:     "active",
			SubscriptionID: subscriptionID,
		},
		configDir: t.TempDir(),
		dodo: &dodoPayments{
			apiKey:  "dodo_test_secret",
			mode:    "test",
			baseURL: api.URL,
			client:  api.Client(),
		},
	}

	link, err := app.CreateDodoCustomerPortalSession()
	if err != nil {
		t.Fatalf("create customer portal session: %v", err)
	}
	if link != "https://test.customer.dodopayments.com/session/test123" {
		t.Fatalf("unexpected portal link: %q", link)
	}
	if app.account.DodoCustomerID != customerID {
		t.Fatalf("expected customer ID to be saved, got %q", app.account.DodoCustomerID)
	}
	if _, err := os.Stat(filepath.Join(app.configDir, "state.json")); err != nil {
		t.Fatalf("expected customer ID to be persisted: %v", err)
	}
}

func TestDodoPaymentIDForInvoiceUsesSuccessfulPayment(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/billing/invoices/inv_test123" {
			t.Errorf("unexpected Dodo request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{
			"payments": [
				{"payment_id": "pay_failed123", "status": "failed"},
				{"payment_id": "pay_success123", "status": "succeeded"}
			]
		}`))
	}))
	defer api.Close()

	dodo := &dodoPayments{
		apiKey:  "dodo_test_secret",
		mode:    "test",
		baseURL: api.URL,
		client:  api.Client(),
	}
	paymentID, err := dodo.paymentIDForInvoice(t.Context(), InvoiceItem{ID: "inv_test123"})
	if err != nil {
		t.Fatalf("resolve invoice payment: %v", err)
	}
	if paymentID != "pay_success123" {
		t.Fatalf("expected successful payment ID, got %q", paymentID)
	}
}

func TestDodoPaymentInvoicePDFUsesTestAPIKey(t *testing.T) {
	const paymentID = "pay_test123"
	wantPDF := []byte("%PDF-1.7\ninvoice")
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/invoices/payments/"+paymentID {
			t.Errorf("unexpected Dodo request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer dodo_test_secret" {
			t.Errorf("unexpected authorization header: %q", r.Header.Get("Authorization"))
		}
		if r.Header.Get("Accept") != "application/pdf" {
			t.Errorf("unexpected Accept header: %q", r.Header.Get("Accept"))
		}
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write(wantPDF)
	}))
	defer api.Close()

	dodo := &dodoPayments{
		apiKey:  "dodo_test_secret",
		mode:    "test",
		baseURL: api.URL,
		client:  api.Client(),
	}
	got, err := dodo.paymentInvoicePDF(t.Context(), paymentID)
	if err != nil {
		t.Fatalf("download invoice PDF: %v", err)
	}
	if string(got) != string(wantPDF) {
		t.Fatalf("unexpected invoice bytes: %q", got)
	}
}

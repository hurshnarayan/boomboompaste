package app

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const dodoCheckoutTTL = 24 * time.Hour

type dodoPayments struct {
	apiKey             string
	mode               string
	baseURL            string
	proAnnualProduct   string
	proLifetimeProduct string
	client             *http.Client
	pending            map[string]*pendingDodoCheckout
}

type pendingDodoCheckout struct {
	state                string
	sessionID            string
	plan                 string
	productID            string
	email                string
	paymentID            string
	subscriptionID       string
	subscriptionVerified bool
	status               string
	createdAt            time.Time
}

type dodoCheckoutLaunch struct {
	State       string `json:"state"`
	CheckoutURL string `json:"checkoutUrl"`
	Plan        string `json:"plan"`
}

type dodoCheckoutStatus struct {
	Status        string        `json:"status"`
	Account       *AccountState `json:"account,omitempty"`
	PaymentStatus string        `json:"-"`
}

type dodoProductItem struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

type dodoCustomer struct {
	CustomerID string `json:"customer_id,omitempty"`
	Email      string `json:"email"`
	Name       string `json:"name"`
}

type dodoInvoicePayment struct {
	PaymentID string `json:"payment_id"`
	Status    string `json:"status"`
}

type dodoInvoiceResponse struct {
	Customer dodoCustomer         `json:"customer"`
	Payments []dodoInvoicePayment `json:"payments"`
}

type dodoCustomerPortalSessionResponse struct {
	Link string `json:"link"`
}

type dodoCheckoutSessionRequest struct {
	ProductCart []dodoProductItem `json:"product_cart"`
	Customer    dodoCustomer      `json:"customer"`
	ReturnURL   string            `json:"return_url"`
	CancelURL   string            `json:"cancel_url"`
	Metadata    map[string]string `json:"metadata"`
}

type dodoCheckoutSessionResponse struct {
	SessionID   string `json:"session_id"`
	CheckoutURL string `json:"checkout_url"`
}

type dodoCheckoutSessionStatus struct {
	ID            string  `json:"id"`
	PaymentID     *string `json:"payment_id"`
	PaymentStatus *string `json:"payment_status"`
}

type dodoPaymentResponse struct {
	PaymentID         string            `json:"payment_id"`
	CheckoutSessionID *string           `json:"checkout_session_id"`
	SubscriptionID    string            `json:"subscription_id"`
	Status            string            `json:"status"`
	TotalAmount       int64             `json:"total_amount"`
	Currency          string            `json:"currency"`
	CreatedAt         time.Time         `json:"created_at"`
	InvoiceID         *string           `json:"invoice_id"`
	Customer          dodoCustomer      `json:"customer"`
	Metadata          map[string]string `json:"metadata"`
	ProductCart       []dodoProductItem `json:"product_cart"`
}

type dodoSubscriptionResponse struct {
	SubscriptionID             string            `json:"subscription_id"`
	ProductID                  string            `json:"product_id"`
	Status                     string            `json:"status"`
	PaymentFrequencyCount      int               `json:"payment_frequency_count"`
	PaymentFrequencyInterval   string            `json:"payment_frequency_interval"`
	SubscriptionPeriodCount    int               `json:"subscription_period_count"`
	SubscriptionPeriodInterval string            `json:"subscription_period_interval"`
	Customer                   dodoCustomer      `json:"customer"`
	Metadata                   map[string]string `json:"metadata"`
}

type dodoHTTPError struct {
	statusCode int
	message    string
}

func (e *dodoHTTPError) Error() string {
	return fmt.Sprintf("Dodo Payments returned HTTP %d: %s", e.statusCode, e.message)
}

func newDodoPaymentsFromEnv() *dodoPayments {
	mode := strings.ToLower(strings.TrimSpace(os.Getenv("DODO_PAYMENTS_MODE")))
	if mode == "" {
		mode = "test"
	}
	baseURL := ""
	switch mode {
	case "test":
		baseURL = "https://test.dodopayments.com"
	case "live":
		baseURL = ""
	default:
		mode = "invalid"
	}
	return &dodoPayments{
		apiKey:             strings.TrimSpace(os.Getenv("DODO_PAYMENTS_API_KEY")),
		mode:               mode,
		baseURL:            baseURL,
		proAnnualProduct:   strings.TrimSpace(os.Getenv("DODO_PAYMENTS_PRO_ANNUAL_PRODUCT_ID")),
		proLifetimeProduct: strings.TrimSpace(os.Getenv("DODO_PAYMENTS_PRO_LIFETIME_PRODUCT_ID")),
		client:             &http.Client{Timeout: 20 * time.Second},
		pending:            make(map[string]*pendingDodoCheckout),
	}
}

func (d *dodoPayments) productForPlan(plan string) (string, error) {
	if d == nil {
		return "", errors.New("Dodo Payments is not configured")
	}
	if d.mode == "live" {
		return "", errors.New("live payments require a hosted backend; this desktop integration only enables Dodo test mode")
	}
	if d.mode != "test" {
		return "", errors.New("Dodo Payments test mode is unavailable. Set DODO_PAYMENTS_MODE=test.")
	}
	if d.apiKey == "" {
		return "", errors.New("set DODO_PAYMENTS_API_KEY to a Dodo test-mode API key")
	}
	switch {
	case d.mode == "test" && strings.HasPrefix(d.apiKey, "dodo_live_"):
		return "", errors.New("live Dodo API key cannot be used in test mode")
	case d.mode == "live" && strings.HasPrefix(d.apiKey, "dodo_test_"):
		return "", errors.New("test Dodo API key cannot be used in live mode")
	}
	switch plan {
	case "pro":
		if d.proAnnualProduct == "" {
			return "", errors.New("set DODO_PAYMENTS_PRO_ANNUAL_PRODUCT_ID to your annual Pro subscription product ID")
		}
		return d.proAnnualProduct, nil
	case "lifetime":
		if d.proLifetimeProduct == "" {
			return "", errors.New("set DODO_PAYMENTS_PRO_LIFETIME_PRODUCT_ID to your one-time Pro Lifetime product ID")
		}
		return d.proLifetimeProduct, nil
	default:
		return "", errors.New("unknown Sizzie plan")
	}
}

func (d *dodoPayments) request(ctx context.Context, method string, endpoint string, body any, out any) error {
	if d == nil || d.client == nil || d.apiKey == "" || d.baseURL == "" {
		return errors.New("Dodo Payments is not configured")
	}
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode Dodo request: %w", err)
		}
		reader = strings.NewReader(string(payload))
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(d.baseURL, "/")+endpoint, reader)
	if err != nil {
		return fmt.Errorf("create Dodo request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+d.apiKey)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := d.client.Do(req)
	if err != nil {
		return fmt.Errorf("contact Dodo Payments: %w", err)
	}
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return fmt.Errorf("read Dodo response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var providerError struct {
			Message string `json:"message"`
			Error   string `json:"error"`
		}
		_ = json.Unmarshal(responseBody, &providerError)
		message := strings.TrimSpace(providerError.Message)
		if message == "" {
			message = strings.TrimSpace(providerError.Error)
		}
		if message == "" {
			message = "request rejected"
		}
		return &dodoHTTPError{statusCode: resp.StatusCode, message: message}
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(responseBody, out); err != nil {
		return fmt.Errorf("decode Dodo response: %w", err)
	}
	return nil
}

func (d *dodoPayments) createCheckout(ctx context.Context, productID string, customer dodoCustomer, returnURL string, cancelURL string, state string, plan string) (dodoCheckoutSessionResponse, error) {
	var response dodoCheckoutSessionResponse
	err := d.request(ctx, http.MethodPost, "/checkouts", dodoCheckoutSessionRequest{
		ProductCart: []dodoProductItem{{ProductID: productID, Quantity: 1}},
		Customer:    customer,
		ReturnURL:   returnURL,
		CancelURL:   cancelURL,
		Metadata: map[string]string{
			"sizzie_plan":  plan,
			"sizzie_state": state,
		},
	}, &response)
	if err != nil {
		return dodoCheckoutSessionResponse{}, err
	}
	if response.SessionID == "" || response.CheckoutURL == "" {
		return dodoCheckoutSessionResponse{}, errors.New("Dodo Payments returned an incomplete checkout session")
	}
	if !d.validCheckoutURL(response.CheckoutURL) {
		return dodoCheckoutSessionResponse{}, errors.New("Dodo Payments returned an unexpected checkout URL")
	}
	return response, nil
}

func (d *dodoPayments) validCheckoutURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	if d.mode == "test" {
		return u.Hostname() == "test.checkout.dodopayments.com"
	}
	return false
}

func (d *dodoPayments) checkoutSession(ctx context.Context, sessionID string) (dodoCheckoutSessionStatus, error) {
	var status dodoCheckoutSessionStatus
	err := d.request(ctx, http.MethodGet, "/checkouts/"+url.PathEscape(sessionID), nil, &status)
	return status, err
}

func (d *dodoPayments) payment(ctx context.Context, paymentID string) (dodoPaymentResponse, error) {
	var payment dodoPaymentResponse
	err := d.request(ctx, http.MethodGet, "/payments/"+url.PathEscape(paymentID), nil, &payment)
	return payment, err
}

func (d *dodoPayments) subscription(ctx context.Context, subscriptionID string) (dodoSubscriptionResponse, error) {
	var subscription dodoSubscriptionResponse
	err := d.request(ctx, http.MethodGet, "/subscriptions/"+url.PathEscape(subscriptionID), nil, &subscription)
	return subscription, err
}

func (d *dodoPayments) invoice(ctx context.Context, invoiceID string) (dodoInvoiceResponse, error) {
	var invoice dodoInvoiceResponse
	if !validDodoID(invoiceID) {
		return invoice, errors.New("invalid Dodo invoice ID")
	}
	err := d.request(ctx, http.MethodGet, "/billing/invoices/"+url.PathEscape(invoiceID), nil, &invoice)
	return invoice, err
}

func (d *dodoPayments) paymentIDForInvoice(ctx context.Context, invoice InvoiceItem) (string, error) {
	paymentID := strings.TrimSpace(invoice.PaymentID)
	if paymentID == "" && strings.HasPrefix(invoice.ID, "pay_") {
		paymentID = invoice.ID
	}
	if paymentID != "" {
		if !validDodoID(paymentID) || !strings.HasPrefix(paymentID, "pay_") {
			return "", errors.New("invoice has an invalid Dodo payment ID")
		}
		return paymentID, nil
	}
	if !strings.HasPrefix(invoice.ID, "inv_") || !validDodoID(invoice.ID) {
		return "", errors.New("no Dodo payment is associated with this invoice")
	}
	details, err := d.invoice(ctx, invoice.ID)
	if err != nil {
		return "", fmt.Errorf("find payment for Dodo invoice: %w", err)
	}
	for _, payment := range details.Payments {
		if payment.Status == "" || strings.EqualFold(payment.Status, "succeeded") {
			if validDodoID(payment.PaymentID) && strings.HasPrefix(payment.PaymentID, "pay_") {
				return payment.PaymentID, nil
			}
		}
	}
	return "", errors.New("Dodo invoice has no successful payment to download")
}

func (d *dodoPayments) paymentInvoicePDF(ctx context.Context, paymentID string) ([]byte, error) {
	if d == nil || d.client == nil || d.apiKey == "" || d.baseURL == "" || d.mode != "test" {
		return nil, errors.New("Dodo Payments test mode is not configured")
	}
	if !validDodoID(paymentID) || !strings.HasPrefix(paymentID, "pay_") {
		return nil, errors.New("invalid Dodo payment ID")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		strings.TrimRight(d.baseURL, "/")+"/invoices/payments/"+url.PathEscape(paymentID), nil)
	if err != nil {
		return nil, fmt.Errorf("create Dodo invoice request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+d.apiKey)
	req.Header.Set("Accept", "application/pdf")
	resp, err := d.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("contact Dodo Payments for invoice: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
		if readErr != nil {
			return nil, fmt.Errorf("read Dodo invoice error: %w", readErr)
		}
		var providerError struct {
			Message string `json:"message"`
			Error   string `json:"error"`
		}
		_ = json.Unmarshal(body, &providerError)
		message := strings.TrimSpace(providerError.Message)
		if message == "" {
			message = strings.TrimSpace(providerError.Error)
		}
		if message == "" {
			message = "request rejected"
		}
		return nil, &dodoHTTPError{statusCode: resp.StatusCode, message: message}
	}
	const maxInvoiceBytes = 25 << 20
	pdf, err := io.ReadAll(io.LimitReader(resp.Body, maxInvoiceBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read Dodo invoice PDF: %w", err)
	}
	if len(pdf) > maxInvoiceBytes {
		return nil, errors.New("Dodo invoice PDF exceeds the 25 MB download limit")
	}
	if len(pdf) < 5 || string(pdf[:5]) != "%PDF-" {
		return nil, errors.New("Dodo returned an invalid invoice PDF")
	}
	return pdf, nil
}

func (d *dodoPayments) createCustomerPortalSession(ctx context.Context, customerID string) (string, error) {
	if d == nil || d.mode != "test" {
		return "", errors.New("Dodo customer portal is available only in test mode for this desktop build")
	}
	if !validDodoID(customerID) || !strings.HasPrefix(customerID, "cus_") {
		return "", errors.New("invalid Dodo customer ID")
	}
	var response dodoCustomerPortalSessionResponse
	endpoint := "/customers/" + url.PathEscape(customerID) + "/customer-portal/session"
	if err := d.request(ctx, http.MethodPost, endpoint, nil, &response); err != nil {
		return "", fmt.Errorf("create Dodo customer portal session: %w", err)
	}
	if !d.validCustomerPortalURL(response.Link) {
		return "", errors.New("Dodo returned an unexpected customer portal URL")
	}
	return response.Link, nil
}

func (d *dodoPayments) validCustomerPortalURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	return d != nil && d.mode == "test" && u.Hostname() == "test.customer.dodopayments.com"
}

func (a *App) CreateDodoCustomerPortalSession() (string, error) {
	a.mu.RLock()
	account := a.account
	a.mu.RUnlock()
	if !account.SignedIn {
		return "", errors.New("sign in before opening Dodo billing")
	}
	if a.dodo == nil {
		return "", errors.New("Dodo Payments is not configured")
	}
	ctx := context.Background()
	customerID := strings.TrimSpace(account.DodoCustomerID)
	if customerID == "" {
		var err error
		customerID, err = a.findDodoCustomerID(ctx, account)
		if err != nil {
			return "", err
		}
		a.mu.Lock()
		if !a.account.SignedIn || !strings.EqualFold(a.account.Email, account.Email) {
			a.mu.Unlock()
			return "", errors.New("the signed-in account changed; reopen Billing and try again")
		}
		if a.account.DodoCustomerID != "" && a.account.DodoCustomerID != customerID {
			a.mu.Unlock()
			return "", errors.New("Dodo customer does not match the signed-in account")
		}
		previous := a.account.DodoCustomerID
		a.account.DodoCustomerID = customerID
		if err := a.savePersistedStateLocked(); err != nil {
			a.account.DodoCustomerID = previous
			a.mu.Unlock()
			return "", fmt.Errorf("save Dodo customer link: %w", err)
		}
		a.mu.Unlock()
	}
	return a.dodo.createCustomerPortalSession(ctx, customerID)
}

func (a *App) findDodoCustomerID(ctx context.Context, account AccountState) (string, error) {
	var lookupErr error
	if account.SubscriptionID != "" {
		subscription, err := a.dodo.subscription(ctx, account.SubscriptionID)
		if err != nil {
			lookupErr = err
		} else if subscription.SubscriptionID != account.SubscriptionID ||
			!strings.EqualFold(strings.TrimSpace(subscription.Customer.Email), strings.TrimSpace(account.Email)) {
			lookupErr = errors.New("Dodo subscription does not match the signed-in account")
		} else if validDodoCustomerID(subscription.Customer.CustomerID) {
			return subscription.Customer.CustomerID, nil
		} else {
			lookupErr = errors.New("Dodo subscription did not include a valid customer ID")
		}
	}
	for _, invoice := range account.Invoices {
		if paymentID := strings.TrimSpace(invoice.PaymentID); paymentID != "" ||
			strings.HasPrefix(invoice.ID, "pay_") {
			if paymentID == "" {
				paymentID = invoice.ID
			}
			if !validDodoID(paymentID) || !strings.HasPrefix(paymentID, "pay_") {
				lookupErr = errors.New("invoice contains an invalid Dodo payment ID")
			} else {
				payment, err := a.dodo.payment(ctx, paymentID)
				if err != nil {
					lookupErr = err
				} else if strings.EqualFold(strings.TrimSpace(payment.Customer.Email), strings.TrimSpace(account.Email)) &&
					validDodoCustomerID(payment.Customer.CustomerID) {
					return payment.Customer.CustomerID, nil
				} else {
					lookupErr = errors.New("Dodo payment does not match the signed-in account")
				}
			}
		}
		if strings.HasPrefix(invoice.ID, "inv_") && validDodoID(invoice.ID) {
			details, err := a.dodo.invoice(ctx, invoice.ID)
			if err != nil {
				lookupErr = err
			} else if strings.EqualFold(strings.TrimSpace(details.Customer.Email), strings.TrimSpace(account.Email)) &&
				validDodoCustomerID(details.Customer.CustomerID) {
				return details.Customer.CustomerID, nil
			} else {
				lookupErr = errors.New("Dodo invoice does not match the signed-in account")
			}
		}
	}
	if lookupErr != nil {
		return "", fmt.Errorf("look up Dodo customer: %w", lookupErr)
	}
	return "", errors.New("could not find a Dodo customer for this account; complete a Dodo purchase first")
}

func validDodoCustomerID(customerID string) bool {
	return strings.HasPrefix(customerID, "cus_") && validDodoID(customerID)
}

func newDodoState() (string, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("generate checkout state: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw[:]), nil
}

func (a *App) startDodoCheckout(plan string) (dodoCheckoutLaunch, error) {
	plan = strings.ToLower(strings.TrimSpace(plan))
	productID, err := a.dodo.productForPlan(plan)
	if err != nil {
		return dodoCheckoutLaunch{}, err
	}
	a.mu.RLock()
	account := a.account
	baseURL := a.baseURL
	a.mu.RUnlock()
	if !account.SignedIn || account.Email == "" {
		return dodoCheckoutLaunch{}, errors.New("sign in to Sizzie before starting checkout")
	}

	state, err := newDodoState()
	if err != nil {
		return dodoCheckoutLaunch{}, err
	}
	returnURL := baseURL + "billing/return?state=" + url.QueryEscape(state)
	cancelURL := baseURL + "billing/cancel?state=" + url.QueryEscape(state)
	session, err := a.dodo.createCheckout(
		context.Background(),
		productID,
		dodoCustomer{Email: account.Email, Name: account.DisplayName},
		returnURL,
		cancelURL,
		state,
		plan,
	)
	if err != nil {
		return dodoCheckoutLaunch{}, err
	}
	now := time.Now()
	a.mu.Lock()
	if a.dodo.pending == nil {
		a.dodo.pending = make(map[string]*pendingDodoCheckout)
	}
	for key, pending := range a.dodo.pending {
		if now.Sub(pending.createdAt) > dodoCheckoutTTL {
			delete(a.dodo.pending, key)
		}
	}
	a.dodo.pending[state] = &pendingDodoCheckout{
		state:     state,
		sessionID: session.SessionID,
		plan:      plan,
		productID: productID,
		email:     strings.ToLower(account.Email),
		status:    "pending",
		createdAt: now,
	}
	a.mu.Unlock()
	return dodoCheckoutLaunch{State: state, CheckoutURL: session.CheckoutURL, Plan: plan}, nil
}

func (a *App) getDodoCheckoutStatus(ctx context.Context, state string) (dodoCheckoutStatus, error) {
	a.mu.RLock()
	pending := a.dodo.pending[state]
	if pending == nil {
		a.mu.RUnlock()
		return dodoCheckoutStatus{}, errors.New("checkout was not found or has expired")
	}
	copyPending := *pending
	account := a.account
	a.mu.RUnlock()

	if time.Since(copyPending.createdAt) > dodoCheckoutTTL {
		return dodoCheckoutStatus{Status: "expired"}, nil
	}
	if copyPending.status == "succeeded" {
		return dodoCheckoutStatus{Status: "succeeded", Account: &account}, nil
	}
	if copyPending.status == "cancelled" {
		return dodoCheckoutStatus{Status: "cancelled"}, nil
	}

	session, err := a.dodo.checkoutSession(ctx, copyPending.sessionID)
	if err != nil {
		return dodoCheckoutStatus{}, err
	}
	if session.ID != copyPending.sessionID {
		return dodoCheckoutStatus{}, errors.New("Dodo checkout session did not match")
	}
	paymentStatus := ""
	if session.PaymentStatus != nil {
		paymentStatus = strings.ToLower(strings.TrimSpace(*session.PaymentStatus))
	}
	switch paymentStatus {
	case "failed", "declined":
		a.setPendingDodoStatus(state, "failed")
		return dodoCheckoutStatus{Status: "failed", PaymentStatus: paymentStatus}, nil
	case "cancelled", "canceled":
		a.setPendingDodoStatus(state, "cancelled")
		return dodoCheckoutStatus{Status: "cancelled", PaymentStatus: paymentStatus}, nil
	case "expired":
		a.setPendingDodoStatus(state, "expired")
		return dodoCheckoutStatus{Status: "expired", PaymentStatus: paymentStatus}, nil
	}
	paymentID := copyPending.paymentID
	if session.PaymentID != nil && strings.TrimSpace(*session.PaymentID) != "" {
		paymentID = strings.TrimSpace(*session.PaymentID)
	}
	if paymentID == "" {
		return dodoCheckoutStatus{Status: "pending", PaymentStatus: paymentStatus}, nil
	}

	confirmationStatus, err := a.confirmDodoPayment(ctx, state, paymentID)
	if err != nil {
		return dodoCheckoutStatus{}, err
	}
	confirmationStatus = strings.ToLower(strings.TrimSpace(confirmationStatus))
	switch confirmationStatus {
	case "failed", "declined":
		a.setPendingDodoStatus(state, "failed")
		return dodoCheckoutStatus{Status: "failed", PaymentStatus: confirmationStatus}, nil
	case "cancelled", "canceled":
		a.setPendingDodoStatus(state, "cancelled")
		return dodoCheckoutStatus{Status: "cancelled", PaymentStatus: confirmationStatus}, nil
	case "expired":
		a.setPendingDodoStatus(state, "expired")
		return dodoCheckoutStatus{Status: "expired", PaymentStatus: confirmationStatus}, nil
	case "succeeded":
	default:
		return dodoCheckoutStatus{Status: "pending", PaymentStatus: confirmationStatus}, nil
	}
	a.mu.RLock()
	account = a.account
	pending = a.dodo.pending[state]
	status := "pending"
	if pending != nil {
		status = pending.status
	}
	a.mu.RUnlock()
	return dodoCheckoutStatus{Status: status, Account: &account}, nil
}

func (a *App) resolveDodoCheckoutStatus(ctx context.Context, state string, subscriptionID string) (dodoCheckoutStatus, error) {
	return a.resolveDodoReturn(ctx, state, subscriptionID, "")
}

func (a *App) resolveDodoReturn(ctx context.Context, state string, subscriptionID string, paymentID string) (dodoCheckoutStatus, error) {
	if state == "" {
		return dodoCheckoutStatus{}, errors.New("checkout was not found or has expired")
	}
	if subscriptionID != "" && !validDodoID(subscriptionID) {
		return dodoCheckoutStatus{}, errors.New("invalid subscription return")
	}
	if paymentID != "" && !validDodoID(paymentID) {
		return dodoCheckoutStatus{}, errors.New("invalid payment return")
	}
	a.mu.RLock()
	pendingExists := a.dodo.pending[state] != nil
	a.mu.RUnlock()
	if !pendingExists {
		if paymentID == "" {
			return dodoCheckoutStatus{}, errors.New("checkout was not found or has expired")
		}
		if err := a.recoverDodoCheckout(ctx, state, paymentID, subscriptionID); err != nil {
			return dodoCheckoutStatus{}, err
		}
	}
	a.mu.Lock()
	pending := a.dodo.pending[state]
	if pending == nil {
		a.mu.Unlock()
		return dodoCheckoutStatus{}, errors.New("checkout was not found or has expired")
	}
	if subscriptionID != "" {
		if pending.subscriptionID != "" && pending.subscriptionID != subscriptionID {
			a.mu.Unlock()
			return dodoCheckoutStatus{}, errors.New("Dodo subscription did not match this checkout")
		}
		pending.subscriptionID = subscriptionID
	}
	if paymentID != "" {
		if pending.paymentID != "" && pending.paymentID != paymentID {
			a.mu.Unlock()
			return dodoCheckoutStatus{}, errors.New("Dodo payment did not match this checkout")
		}
		pending.paymentID = paymentID
	}
	a.mu.Unlock()
	return a.getDodoCheckoutStatus(ctx, state)
}

func (a *App) recoverDodoCheckout(ctx context.Context, state string, paymentID string, subscriptionID string) error {
	payment, err := a.dodo.payment(ctx, paymentID)
	if err != nil {
		return err
	}
	plan := payment.Metadata["sizzie_plan"]
	productID, err := a.dodo.productForPlan(plan)
	if err != nil {
		return errors.New("checkout was not found or has expired")
	}
	hasVerifiedProductReference := containsDodoProduct(payment.ProductCart, productID) ||
		(plan == "pro" && (payment.SubscriptionID != "" || subscriptionID != ""))
	if payment.PaymentID != paymentID ||
		payment.Metadata["sizzie_state"] != state ||
		payment.CheckoutSessionID == nil ||
		!validDodoID(*payment.CheckoutSessionID) ||
		strings.TrimSpace(payment.Customer.Email) == "" ||
		!hasVerifiedProductReference {
		return errors.New("Dodo payment does not match this checkout")
	}
	if payment.SubscriptionID != "" && subscriptionID != "" && payment.SubscriptionID != subscriptionID {
		return errors.New("Dodo subscription did not match this checkout")
	}
	if payment.SubscriptionID == "" {
		payment.SubscriptionID = subscriptionID
	}
	createdAt := payment.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now()
	}
	recovered := &pendingDodoCheckout{
		state:          state,
		sessionID:      *payment.CheckoutSessionID,
		plan:           plan,
		productID:      productID,
		email:          strings.ToLower(strings.TrimSpace(payment.Customer.Email)),
		paymentID:      paymentID,
		subscriptionID: payment.SubscriptionID,
		status:         "pending",
		createdAt:      createdAt,
	}
	a.mu.Lock()
	if a.dodo.pending[state] == nil {
		a.dodo.pending[state] = recovered
	}
	a.mu.Unlock()
	return nil
}

func (a *App) confirmDodoPayment(ctx context.Context, state string, paymentID string) (string, error) {
	if state == "" || !validDodoID(paymentID) {
		return "", errors.New("invalid payment return")
	}
	a.mu.RLock()
	pending := a.dodo.pending[state]
	var expected pendingDodoCheckout
	if pending != nil {
		expected = *pending
	}
	a.mu.RUnlock()
	if pending == nil || time.Since(expected.createdAt) > dodoCheckoutTTL {
		return "", errors.New("checkout was not found or has expired")
	}
	if expected.status == "succeeded" {
		return "succeeded", nil
	}
	session, err := a.dodo.checkoutSession(ctx, expected.sessionID)
	if err != nil {
		return "", err
	}
	if session.ID != expected.sessionID {
		return "", errors.New("Dodo checkout session did not match this payment")
	}
	payment, err := a.dodo.payment(ctx, paymentID)
	if err != nil {
		var httpErr *dodoHTTPError
		if errors.As(err, &httpErr) && httpErr.statusCode == http.StatusNotFound {
			return "processing", nil
		}
		return "", err
	}
	if payment.PaymentID != paymentID || payment.CheckoutSessionID == nil || *payment.CheckoutSessionID != expected.sessionID {
		return "", errors.New("Dodo payment does not match this Sizzie checkout")
	}
	paymentStatus := strings.ToLower(strings.TrimSpace(payment.Status))
	switch paymentStatus {
	case "succeeded":
	case "failed", "declined", "cancelled", "canceled", "expired":
		return paymentStatus, nil
	default:
		return paymentStatus, nil
	}
	if strings.ToLower(payment.Customer.Email) != expected.email {
		return "", errors.New("Dodo payment does not match this Sizzie checkout")
	}
	if expected.plan == "pro" {
		subscriptionID := expected.subscriptionID
		if subscriptionID == "" {
			subscriptionID = payment.SubscriptionID
		}
		if subscriptionID == "" {
			return "processing", nil
		}
		if payment.SubscriptionID != "" && payment.SubscriptionID != subscriptionID {
			return "", errors.New("Dodo payment subscription did not match this checkout")
		}
		if err := a.verifyDodoSubscription(ctx, state, subscriptionID); err != nil {
			var httpErr *dodoHTTPError
			if errors.As(err, &httpErr) && httpErr.statusCode == http.StatusNotFound {
				return "processing", nil
			}
			return "", err
		}
	} else if !containsDodoProduct(payment.ProductCart, expected.productID) {
		return "", errors.New("Dodo payment does not match this Sizzie checkout")
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	pending = a.dodo.pending[state]
	if pending == nil {
		return "", errors.New("checkout was not found or has expired")
	}
	if pending.status == "succeeded" {
		return "succeeded", nil
	}
	if !a.account.SignedIn || !strings.EqualFold(strings.TrimSpace(a.account.Email), expected.email) {
		return "", errors.New("the signed-in account does not match this checkout")
	}
	oldAccount := a.account
	a.account.Plan = pending.plan
	a.account.PlanStatus = "active"
	a.account.BillingCycle = "lifetime"
	a.account.PaymentMethod = "Dodo Payments"
	a.account.LicenseKey = ""
	a.account.SeatsUsed = 1
	a.account.SeatsMax = 1
	a.account.SubscriptionID = ""
	a.account.PlanExpiresAt = ""
	if validDodoCustomerID(payment.Customer.CustomerID) {
		a.account.DodoCustomerID = payment.Customer.CustomerID
	}
	switch pending.plan {
	case "pro":
		a.account.PriceLabel = "$15"
		a.account.BillingCycle = "year"
		a.account.SubscriptionID = pending.subscriptionID
	case "lifetime":
		a.account.PriceLabel = "$50"
	}
	if a.account.Invoices == nil {
		a.account.Invoices = []InvoiceItem{}
	}
	invoiceID := payment.PaymentID
	if payment.InvoiceID != nil && *payment.InvoiceID != "" {
		invoiceID = *payment.InvoiceID
	}
	amount := fmt.Sprintf("%s %.2f", strings.ToUpper(payment.Currency), float64(payment.TotalAmount)/100)
	createdAt := payment.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now()
	}
	a.account.Invoices = append(a.account.Invoices, InvoiceItem{
		ID:        invoiceID,
		PaymentID: payment.PaymentID,
		Date:      createdAt.Format("Jan 2, 2006"),
		Status:    "paid",
		Amount:    amount,
	})
	if err := a.savePersistedStateLocked(); err != nil {
		a.account = oldAccount
		return "", fmt.Errorf("save activated Sizzie plan: %w", err)
	}
	pending.status = "succeeded"
	window := a.window
	go func() {
		if window != nil {
			window.Eval("window.__bbpDodoPaymentCompleted && window.__bbpDodoPaymentCompleted()")
		}
	}()
	return "succeeded", nil
}

func (a *App) verifyDodoSubscription(ctx context.Context, state string, subscriptionID string) error {
	if state == "" || !validDodoID(subscriptionID) {
		return errors.New("invalid subscription return")
	}
	a.mu.RLock()
	pending := a.dodo.pending[state]
	var expected pendingDodoCheckout
	if pending != nil {
		expected = *pending
	}
	a.mu.RUnlock()
	if pending == nil || time.Since(expected.createdAt) > dodoCheckoutTTL || expected.plan != "pro" {
		return errors.New("annual checkout was not found or has expired")
	}
	if expected.subscriptionVerified && expected.subscriptionID == subscriptionID {
		return nil
	}

	subscription, err := a.dodo.subscription(ctx, subscriptionID)
	if err != nil {
		return err
	}
	if subscription.SubscriptionID != subscriptionID ||
		subscription.ProductID != expected.productID ||
		strings.ToLower(subscription.Customer.Email) != expected.email ||
		!strings.EqualFold(subscription.Status, "active") ||
		!strings.EqualFold(subscription.PaymentFrequencyInterval, "year") ||
		subscription.PaymentFrequencyCount != 1 ||
		subscriptionPeriodDays(subscription.SubscriptionPeriodCount, subscription.SubscriptionPeriodInterval) <= 365 {
		return errors.New("Dodo subscription does not match the annual Sizzie Pro plan")
	}
	if metadataState := subscription.Metadata["sizzie_state"]; metadataState != "" && metadataState != state {
		return errors.New("Dodo subscription state did not match this Sizzie checkout")
	}
	if metadataPlan := subscription.Metadata["sizzie_plan"]; metadataPlan != "" && metadataPlan != "pro" {
		return errors.New("Dodo subscription plan did not match this Sizzie checkout")
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	pending = a.dodo.pending[state]
	if pending == nil || pending.sessionID != expected.sessionID || pending.status == "cancelled" {
		return errors.New("annual checkout is no longer active")
	}
	pending.subscriptionID = subscriptionID
	pending.subscriptionVerified = true
	return nil
}

func subscriptionPeriodDays(count int, interval string) int64 {
	if count <= 0 {
		return 0
	}
	switch strings.ToLower(interval) {
	case "day":
		return int64(count)
	case "week":
		return int64(count) * 7
	case "month":
		return int64(count) * 30
	case "year":
		return int64(count) * 365
	default:
		return 0
	}
}

func containsDodoProduct(items []dodoProductItem, productID string) bool {
	for _, item := range items {
		if item.ProductID == productID && item.Quantity > 0 {
			return true
		}
	}
	return false
}

func validDodoID(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') &&
			(r < '0' || r > '9') && r != '_' && r != '-' {
			return false
		}
	}
	return true
}

func (a *App) setPendingDodoStatus(state string, status string) {
	a.mu.Lock()
	if pending := a.dodo.pending[state]; pending != nil && pending.status != "succeeded" {
		pending.status = status
	}
	a.mu.Unlock()
}

func (a *App) handleDodoCheckout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !sameLoopbackOrigin(r) || !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var input struct {
		Plan string `json:"plan"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid checkout request", http.StatusBadRequest)
		return
	}
	result, err := a.startDodoCheckout(input.Plan)
	if err != nil {
		log.Printf("start Dodo checkout: %v", err)
		http.Error(w, "We couldn't start checkout right now. Please try again later.", http.StatusBadGateway)
		return
	}
	writeDodoJSON(w, result)
}

func (a *App) handleDodoCheckoutStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	status, err := a.resolveDodoReturn(
		r.Context(),
		r.URL.Query().Get("state"),
		r.URL.Query().Get("subscription_id"),
		r.URL.Query().Get("payment_id"),
	)
	if err != nil {
		http.Error(w, "We couldn't check your payment status. Please try again shortly.", http.StatusBadGateway)
		return
	}
	writeDodoJSON(w, status)
}

func (a *App) handleDodoReturn(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	state := r.URL.Query().Get("state")
	checkout, verificationErr := a.resolveDodoReturn(
		r.Context(),
		state,
		r.URL.Query().Get("subscription_id"),
		r.URL.Query().Get("payment_id"),
	)
	status := "pending"
	message := dodoReturnMessage(status)
	if verificationErr != nil {
		status = "error"
		log.Printf("verify Dodo payment return: %v", verificationErr)
		message = "We couldn't verify your payment. Please return to Sizzie and check your billing status before trying again."
	} else {
		status = dodoReturnStatus(checkout.Status)
		message = dodoReturnMessage(status)
	}
	a.writeDodoReturnPage(w, status, message)
}

func (a *App) handleDodoCancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	a.setPendingDodoStatus(r.URL.Query().Get("state"), "cancelled")
	a.writeDodoReturnPage(w, "cancelled", "Checkout was cancelled. No payment was confirmed.")
}

func (a *App) writeDodoReturnPage(w http.ResponseWriter, status string, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'")
	fmt.Fprintf(w, `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Sizzie · Checkout</title><style>
:root{color-scheme:light;font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;color:#14233f;background:#f5f8fc}
*{box-sizing:border-box}body{margin:0;min-height:100vh;background:radial-gradient(ellipse at 50%% 0,rgba(160,218,255,.5),transparent 52%%),#f5f8fc}
header{height:76px;max-width:1080px;margin:auto;padding:0 28px;display:flex;align-items:center;justify-content:space-between}
.brand{font-weight:750;font-size:20px;letter-spacing:-.04em}.back{color:#526789;text-decoration:none;font-size:14px}
main{min-height:calc(100vh - 76px);display:grid;place-items:center;padding:24px}
.card{width:min(100%%,520px);padding:48px 40px;text-align:center;border:1px solid rgba(255,255,255,.88);border-radius:28px;background:rgba(255,255,255,.7);box-shadow:0 24px 80px rgba(37,76,125,.12),inset 0 1px rgba(255,255,255,.95);backdrop-filter:blur(24px)}
.eyebrow{font-size:13px;font-weight:650;color:#5d7396}.title{margin:14px 0 10px;font-size:34px;letter-spacing:-.045em}.copy{margin:0;color:#586d8e;line-height:1.55}
.card[data-status="succeeded"] .title{color:#2b76eb}.card[data-status="error"] .title,.card[data-status="cancelled"] .title{color:#a34848}
.button{display:inline-flex;margin-top:30px;min-height:44px;align-items:center;justify-content:center;padding:0 24px;border:1px solid rgba(255,255,255,.75);border-radius:999px;color:#10294d;text-decoration:none;font-weight:700;background:linear-gradient(180deg,#c7f1ff,#78bfff 55%%,#599cff);box-shadow:0 8px 20px rgba(62,129,213,.2),inset 0 1px rgba(255,255,255,.9)}
.actions{display:flex;justify-content:center;gap:12px;flex-wrap:wrap}.button.secondary{background:rgba(255,255,255,.7)}
[hidden]{display:none!important}
@media(max-width:540px){.card{padding:38px 24px}.title{font-size:29px}header{padding:0 18px}}
</style></head><body><header><span class="brand">Sizzie</span><a class="back" href="/">Back to app ↗</a></header>
<main><section class="card" id="checkoutStatus" data-status="%s"><span class="eyebrow">Sizzie checkout</span><h1 class="title" id="statusTitle" aria-live="polite">%s</h1><p class="copy" id="statusMessage" aria-live="polite">%s</p><div class="actions"><button class="button secondary" id="checkAgain" type="button" hidden>Check again</button><a class="button" href="/">Return to Sizzie</a></div></section></main>
<script>
(() => {
  const card = document.getElementById("checkoutStatus");
  const title = document.getElementById("statusTitle");
  const message = document.getElementById("statusMessage");
  const retry = document.getElementById("checkAgain");
  const show = (status, heading, copy, canRetry) => {
    card.dataset.status = status;
    title.textContent = heading;
    message.textContent = copy;
    retry.hidden = !canRetry;
  };
  const check = async () => {
    show("pending", "Confirming your payment…", "We are checking your payment with Dodo Payments.", false);
    try {
      const response = await fetch("/billing/status" + window.location.search, {cache: "no-store"});
      if (!response.ok) {
        throw new Error("Payment status request failed");
      }
      const result = await response.json();
      const status = String(result.status || "").toLowerCase();
      if (status === "succeeded") {
        show("succeeded", "Payment confirmed.", "Your Sizzie plan is active.", false);
      } else if (status === "cancelled" || status === "canceled") {
        show("cancelled", "Checkout cancelled.", "Checkout was cancelled. No payment was confirmed.", false);
      } else if (status === "failed" || status === "expired" || status === "error") {
        show("error", "Payment needs attention.", "We couldn't confirm this payment. Check your Billing page before trying again.", false);
      } else {
        show("pending", "Confirming your payment…", "We are checking your payment with Dodo Payments. This page will update automatically.", false);
        window.setTimeout(check, 1800);
      }
    } catch {
      show("error", "We couldn’t verify your payment.", "Please check your billing status in Sizzie before trying again.", true);
    }
  };
  retry.addEventListener("click", check);
  if (card.dataset.status === "pending") window.setTimeout(check, 500);
  else if (card.dataset.status === "error") retry.hidden = false;
})();
</script></body></html>`, html.EscapeString(status), html.EscapeString(dodoReturnTitle(status)), html.EscapeString(message))
}

func dodoReturnTitle(status string) string {
	switch status {
	case "succeeded":
		return "Payment confirmed."
	case "cancelled":
		return "Checkout cancelled."
	case "error":
		return "Payment needs attention."
	default:
		return "Confirming your payment…"
	}
}

func dodoReturnStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "succeeded":
		return "succeeded"
	case "cancelled", "canceled":
		return "cancelled"
	case "failed", "declined", "expired", "error":
		return "error"
	default:
		return "pending"
	}
}

func dodoReturnMessage(status string) string {
	switch status {
	case "succeeded":
		return "Payment confirmed. Your Sizzie plan is active."
	case "cancelled":
		return "Checkout was cancelled. No payment was confirmed."
	case "error":
		return "We couldn't confirm this payment. Please check your Billing page before trying again."
	default:
		return "We are checking your payment with Dodo Payments. This page will update automatically."
	}
}

func sameLoopbackOrigin(r *http.Request) bool {
	origin, err := url.Parse(r.Header.Get("Origin"))
	if err != nil || origin.Host != r.Host {
		return false
	}
	return origin.Scheme == "http" && (origin.Hostname() == "127.0.0.1" || origin.Hostname() == "localhost")
}

func writeDodoJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(value)
}

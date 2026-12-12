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
	Status  string        `json:"status"`
	Account *AccountState `json:"account,omitempty"`
}

type dodoProductItem struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

type dodoCustomer struct {
	Email string `json:"email"`
	Name  string `json:"name"`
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
		return fmt.Errorf("Dodo Payments returned HTTP %d: %s", resp.StatusCode, message)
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
	if copyPending.plan == "pro" && !copyPending.subscriptionVerified {
		return dodoCheckoutStatus{Status: "pending"}, nil
	}
	if session.PaymentID == nil || *session.PaymentID == "" {
		return dodoCheckoutStatus{Status: "pending"}, nil
	}
	paymentID := *session.PaymentID
	if session.PaymentStatus == nil || *session.PaymentStatus != "succeeded" {
		if session.PaymentStatus == nil {
			return dodoCheckoutStatus{Status: "pending"}, nil
		}
		status := strings.ToLower(*session.PaymentStatus)
		a.setPendingDodoStatus(state, status)
		return dodoCheckoutStatus{Status: status}, nil
	}

	if err := a.confirmDodoPayment(ctx, state, paymentID); err != nil {
		return dodoCheckoutStatus{}, err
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

func (a *App) confirmDodoPayment(ctx context.Context, state string, paymentID string) error {
	if state == "" || !validDodoID(paymentID) {
		return errors.New("invalid payment return")
	}
	a.mu.RLock()
	pending := a.dodo.pending[state]
	var expected pendingDodoCheckout
	if pending != nil {
		expected = *pending
	}
	a.mu.RUnlock()
	if pending == nil || time.Since(expected.createdAt) > dodoCheckoutTTL {
		return errors.New("checkout was not found or has expired")
	}
	if expected.status == "succeeded" {
		return nil
	}
	if expected.plan == "pro" {
		if expected.subscriptionID == "" || !expected.subscriptionVerified {
			return errors.New("Dodo annual subscription has not been verified")
		}
		if err := a.verifyDodoSubscription(ctx, state, expected.subscriptionID); err != nil {
			return err
		}
	}

	session, err := a.dodo.checkoutSession(ctx, expected.sessionID)
	if err != nil {
		return err
	}
	if session.ID != expected.sessionID || session.PaymentID == nil || *session.PaymentID != paymentID ||
		session.PaymentStatus == nil || *session.PaymentStatus != "succeeded" {
		return errors.New("Dodo Payments has not confirmed this payment")
	}
	payment, err := a.dodo.payment(ctx, paymentID)
	if err != nil {
		return err
	}
	if payment.PaymentID != paymentID || payment.Status != "succeeded" ||
		payment.CheckoutSessionID == nil || *payment.CheckoutSessionID != expected.sessionID ||
		strings.ToLower(payment.Customer.Email) != expected.email ||
		!containsDodoProduct(payment.ProductCart, expected.productID) {
		return errors.New("Dodo payment does not match this Sizzie checkout")
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	pending = a.dodo.pending[state]
	if pending == nil {
		return errors.New("checkout was not found or has expired")
	}
	if pending.status == "succeeded" {
		return nil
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
		ID:     invoiceID,
		Date:   createdAt.Format("Jan 2, 2006"),
		Status: "paid",
		Amount: amount,
	})
	if err := a.savePersistedStateLocked(); err != nil {
		a.account = oldAccount
		return fmt.Errorf("save activated Sizzie plan: %w", err)
	}
	pending.status = "succeeded"
	window := a.window
	go func() {
		if window != nil {
			window.Eval("window.__bbpDodoPaymentCompleted && window.__bbpDodoPaymentCompleted()")
		}
	}()
	return nil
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
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeDodoJSON(w, result)
}

func (a *App) handleDodoCheckoutStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	status, err := a.getDodoCheckoutStatus(r.Context(), r.URL.Query().Get("state"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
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
	status := "pending"
	message := "We are verifying your payment with Dodo Payments."
	if subscriptionID := r.URL.Query().Get("subscription_id"); subscriptionID != "" {
		if err := a.verifyDodoSubscription(r.Context(), state, subscriptionID); err != nil {
			message = "Subscription details are not confirmed yet. Return to Sizzie and check the billing status again."
		}
	}
	if r.URL.Query().Get("payment_id") != "" {
		if err := a.confirmDodoPayment(r.Context(), state, r.URL.Query().Get("payment_id")); err != nil {
			message = "Payment is not confirmed yet. Return to Sizzie and check the billing status again."
		} else {
			status = "succeeded"
			message = "Payment confirmed. Your Sizzie plan is active."
		}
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
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; frame-ancestors 'none'")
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
.button{display:inline-flex;margin-top:30px;min-height:44px;align-items:center;justify-content:center;padding:0 24px;border:1px solid rgba(255,255,255,.75);border-radius:999px;color:#10294d;text-decoration:none;font-weight:700;background:linear-gradient(180deg,#c7f1ff,#78bfff 55%%,#599cff);box-shadow:0 8px 20px rgba(62,129,213,.2),inset 0 1px rgba(255,255,255,.9)}
@media(max-width:540px){.card{padding:38px 24px}.title{font-size:29px}header{padding:0 18px}}
</style></head><body><header><span class="brand">Sizzie</span><a class="back" href="/">Back to app ↗</a></header>
<main><section class="card"><span class="eyebrow">Sizzie checkout</span><h1 class="title">%s</h1><p class="copy">%s</p><a class="button" href="/">Return to Sizzie</a></section></main>
</body></html>`, html.EscapeString(dodoReturnTitle(status)), html.EscapeString(message))
}

func dodoReturnTitle(status string) string {
	switch status {
	case "succeeded":
		return "Payment confirmed."
	case "cancelled":
		return "Checkout cancelled."
	default:
		return "Almost there."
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

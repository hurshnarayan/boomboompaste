package app

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"boomboompaste/internal/rules"
)

const defaultRuleText = "200x230 20-50kb jpg"

// InvoiceItem describes a purchase or billing receipt row in the Billing settings view.
type InvoiceItem struct {
	ID         string `json:"id"`
	PaymentID  string `json:"paymentId,omitempty"`
	Date       string `json:"date"`
	Status     string `json:"status"` // "paid" | "due"
	Amount     string `json:"amount"`
	ReceiptURL string `json:"receiptUrl,omitempty"`
}

// AccountState represents the user's local sign-in and license/billing status.
type AccountState struct {
	SignedIn       bool          `json:"signedIn"`
	Email          string        `json:"email"`
	DisplayName    string        `json:"displayName"`
	Plan           string        `json:"plan"`       // "free" | "pro" | "lifetime" | "studio" (legacy)
	PlanStatus     string        `json:"planStatus"` // "free" | "active" | "attention"
	PriceLabel     string        `json:"priceLabel"`
	BillingCycle   string        `json:"billingCycle"`
	SubscriptionID string        `json:"subscriptionId,omitempty"`
	DodoCustomerID string        `json:"dodoCustomerId,omitempty"`
	PlanExpiresAt  string        `json:"planExpiresAt,omitempty"`
	LicenseKey     string        `json:"licenseKey"`
	DeviceLabel    string        `json:"deviceLabel"`
	SeatsUsed      int           `json:"seatsUsed"`
	SeatsMax       int           `json:"seatsMax"`
	PaymentMethod  string        `json:"paymentMethod"`
	Invoices       []InvoiceItem `json:"invoices"`
}

// AppSettings stores user-configurable preferences persisted locally.
type AppSettings struct {
	DefaultRule  string `json:"defaultRule"`
	SoundEnabled string `json:"soundEnabled"` // "on" | "off"
	AutoCopy     bool   `json:"autoCopy"`
	OutputDir    string `json:"outputDir"`
}

// AuthSendResult returns confirmation for a 6-digit email sign-in challenge.
type AuthSendResult struct {
	Sent     bool   `json:"sent"`
	Email    string `json:"email"`
	DemoCode string `json:"demoCode,omitempty"`
}

type persistedState struct {
	Account  AccountState `json:"account"`
	Settings AppSettings  `json:"settings"`
}

type pendingAuthChallenge struct {
	Email     string
	Code      string
	ExpiresAt time.Time
}

func defaultAccountState() AccountState {
	host, err := os.Hostname()
	if err != nil || strings.TrimSpace(host) == "" {
		host = "This Device"
	}
	return AccountState{
		SignedIn:      false,
		Email:         "",
		DisplayName:   "Local User",
		Plan:          "free",
		PlanStatus:    "free",
		PriceLabel:    "$0",
		BillingCycle:  "forever",
		LicenseKey:    "",
		DeviceLabel:   host,
		SeatsUsed:     0,
		SeatsMax:      0,
		PaymentMethod: "",
		Invoices:      []InvoiceItem{},
	}
}

func (a *App) setSignedInIdentityLocked(email string, displayName string) {
	if !strings.EqualFold(strings.TrimSpace(a.account.Email), strings.TrimSpace(email)) {
		a.account.DodoCustomerID = ""
		a.account.SubscriptionID = ""
		a.account.Invoices = []InvoiceItem{}
	}
	a.account.SignedIn = true
	a.account.Email = email
	a.account.DisplayName = displayName
}

func defaultAppSettings(outDir string) AppSettings {
	return AppSettings{
		DefaultRule:  defaultRuleText,
		SoundEnabled: "on",
		AutoCopy:     true,
		OutputDir:    outDir,
	}
}

func defaultConfigDir() string {
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		return filepath.Join(local, "Sizzie")
	}
	if cfgDir, err := os.UserConfigDir(); err == nil && cfgDir != "" {
		return filepath.Join(cfgDir, "Sizzie")
	}
	return filepath.Join(os.TempDir(), "Sizzie")
}

func (a *App) stateFilePath() string {
	dir := a.configDir
	if dir == "" {
		dir = defaultConfigDir()
	}
	return filepath.Join(dir, "state.json")
}

func (a *App) loadPersistedState() {
	outDir := defaultOutputDir()
	acc := defaultAccountState()
	cfg := defaultAppSettings(outDir)

	data, err := os.ReadFile(a.stateFilePath())
	if err == nil && len(data) > 0 {
		var saved persistedState
		if uErr := json.Unmarshal(data, &saved); uErr == nil {
			if saved.Account.Plan != "" {
				acc = saved.Account
			}
			if acc.DeviceLabel == "" {
				acc.DeviceLabel = defaultAccountState().DeviceLabel
			}
			if acc.Invoices == nil {
				acc.Invoices = []InvoiceItem{}
			}
			if acc.Plan == "pro" && acc.BillingCycle == "lifetime" {
				acc.Plan = "lifetime"
			}
			if acc.Plan == "pro" && acc.SubscriptionID == "" && acc.PlanExpiresAt != "" {
				acc.Plan = "free"
				acc.PlanStatus = "free"
				acc.PriceLabel = "$0"
				acc.BillingCycle = "forever"
				acc.PlanExpiresAt = ""
				acc.SeatsUsed = 0
				acc.SeatsMax = 0
				acc.PaymentMethod = ""
				acc.LicenseKey = ""
			}
			if saved.Settings.DefaultRule != "" {
				cfg.DefaultRule = saved.Settings.DefaultRule
			}
			if saved.Settings.SoundEnabled == "off" || saved.Settings.SoundEnabled == "on" {
				cfg.SoundEnabled = saved.Settings.SoundEnabled
			}
			if saved.Settings.DefaultRule != "" || saved.Settings.SoundEnabled != "" {
				cfg.AutoCopy = saved.Settings.AutoCopy
			}
		}
	}

	a.mu.Lock()
	a.account = acc
	a.settings = cfg
	a.mu.Unlock()
}

func (a *App) savePersistedStateLocked() error {
	path := a.stateFilePath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	payload, err := json.MarshalIndent(persistedState{
		Account:  a.account,
		Settings: a.settings,
	}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, payload, 0o600)
}

// GetAccountState returns the current account and billing snapshot.
func (a *App) GetAccountState() AccountState {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.account
}

// GetSettings returns the current persisted preferences.
func (a *App) GetSettings() AppSettings {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.settings
}

// SendAuthCode creates a 6-digit verification challenge for minimal email sign-in.
func (a *App) SendAuthCode(rawEmail string) (AuthSendResult, error) {
	email := strings.TrimSpace(strings.ToLower(rawEmail))
	at := strings.IndexByte(email, '@')
	dot := strings.LastIndexByte(email, '.')
	if at <= 0 || dot <= at+1 || dot >= len(email)-1 || strings.ContainsAny(email, " \t\r\n") {
		return AuthSendResult{}, errors.New("enter a valid email address")
	}

	n, err := rand.Int(rand.Reader, big.NewInt(900000))
	if err != nil {
		return AuthSendResult{}, fmt.Errorf("generate verification code: %w", err)
	}
	code := fmt.Sprintf("%06d", n.Int64()+100000)

	a.mu.Lock()
	a.pendingAuth = &pendingAuthChallenge{
		Email:     email,
		Code:      code,
		ExpiresAt: time.Now().Add(10 * time.Minute),
	}
	a.mu.Unlock()

	return AuthSendResult{
		Sent:     true,
		Email:    email,
		DemoCode: code,
	}, nil
}

// VerifyAuthCode verifies the 6-digit OTP and signs the local user into Sizzie.
func (a *App) VerifyAuthCode(rawEmail string, rawCode string) (AccountState, error) {
	email := strings.TrimSpace(strings.ToLower(rawEmail))
	code := strings.ReplaceAll(strings.TrimSpace(rawCode), " ", "")
	code = strings.ReplaceAll(code, "-", "")
	if len(code) != 6 {
		return AccountState{}, errors.New("enter the 6-digit verification code")
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	if a.pendingAuth == nil || a.pendingAuth.Email != email {
		return AccountState{}, errors.New("request a verification code first")
	}
	if time.Now().After(a.pendingAuth.ExpiresAt) {
		a.pendingAuth = nil
		return AccountState{}, errors.New("code expired — request a new one")
	}
	if a.pendingAuth.Code != code {
		return AccountState{}, errors.New("incorrect verification code")
	}

	a.pendingAuth = nil
	a.setSignedInIdentityLocked(email, displayNameFromEmail(email))
	if a.account.DeviceLabel == "" {
		a.account.DeviceLabel = defaultAccountState().DeviceLabel
	}
	if err := a.savePersistedStateLocked(); err != nil {
		return AccountState{}, err
	}
	return a.account, nil
}

// ActivateLicense validates and stores a Sizzie license key locally.
func (a *App) ActivateLicense(rawKey string) (AccountState, error) {
	key := strings.ToUpper(strings.TrimSpace(rawKey))
	cleaned := strings.ReplaceAll(strings.ReplaceAll(key, "-", ""), " ", "")
	if len(cleaned) < 8 {
		return AccountState{}, errors.New("enter a valid license key (e.g. SIZ-XXXX-XXXX)")
	}

	plan := "lifetime"
	price := "$50"
	seatsMax := 1
	if strings.HasPrefix(key, "STUDIO-") || strings.HasPrefix(key, "CAFE-") {
		plan = "studio"
		price = "$49"
		seatsMax = 5
	}

	masked := maskLicenseKey(key)
	today := time.Now().Format("Jan 2, 2006")

	a.mu.Lock()
	defer a.mu.Unlock()

	a.account.Plan = plan
	a.account.PlanStatus = "active"
	a.account.PriceLabel = price
	a.account.BillingCycle = "lifetime"
	a.account.SubscriptionID = ""
	a.account.PlanExpiresAt = ""
	a.account.LicenseKey = masked
	a.account.SeatsUsed = 1
	a.account.SeatsMax = seatsMax
	if a.account.PaymentMethod == "" {
		a.account.PaymentMethod = "License Key · Dodo Payments"
	}
	if len(a.account.Invoices) == 0 {
		a.account.Invoices = []InvoiceItem{
			{
				ID:     "inv_local_1",
				Date:   today,
				Status: "paid",
				Amount: price + ".00",
			},
		}
	}
	if err := a.savePersistedStateLocked(); err != nil {
		return AccountState{}, err
	}
	return a.account, nil
}

// SignOut clears the signed-in session and resets active license state on this device.
func (a *App) SignOut() (AccountState, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.pendingAuth = nil
	a.account = defaultAccountState()
	if err := a.savePersistedStateLocked(); err != nil {
		return AccountState{}, err
	}
	return a.account, nil
}

// DeleteAccountData permanently removes local account state, preferences, and cached output files.
func (a *App) DeleteAccountData() (AccountState, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.pendingAuth = nil
	a.account = defaultAccountState()
	outDir := a.settings.OutputDir
	if outDir == "" {
		outDir = defaultOutputDir()
	}
	a.settings = defaultAppSettings(outDir)

	if err := os.Remove(a.stateFilePath()); err != nil && !os.IsNotExist(err) {
		return AccountState{}, err
	}
	if outDir != "" {
		_ = os.RemoveAll(outDir)
	}
	return a.account, nil
}

// UpdateSettings validates and persists user preferences from the General settings pane.
func (a *App) UpdateSettings(in AppSettings) (AppSettings, error) {
	ruleText := strings.TrimSpace(in.DefaultRule)
	if ruleText == "" {
		ruleText = defaultRuleText
	}
	if _, err := rules.Parse(ruleText); err != nil {
		return AppSettings{}, err
	}

	sound := "on"
	if strings.EqualFold(strings.TrimSpace(in.SoundEnabled), "off") {
		sound = "off"
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	a.settings.DefaultRule = ruleText
	a.settings.SoundEnabled = sound
	a.settings.AutoCopy = in.AutoCopy
	if a.settings.OutputDir == "" {
		a.settings.OutputDir = defaultOutputDir()
	}
	if err := a.savePersistedStateLocked(); err != nil {
		return AppSettings{}, err
	}
	return a.settings, nil
}

// OpenExternalURL opens an https:// checkout, portal, or receipt URL in the
// system browser. Loopback http://127.0.0.1 URLs are also allowed for the
// local browser sign-in page this app serves.
func (a *App) OpenExternalURL(rawURL string) error {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.Host == "" {
		return errors.New("only https:// links are allowed")
	}
	if parsed.Scheme != "https" &&
		!(parsed.Scheme == "http" && parsed.Hostname() == "127.0.0.1") {
		return errors.New("only https:// links are allowed")
	}
	target := parsed.String()

	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", target).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", target).Start()
	default:
		return exec.Command("xdg-open", target).Start()
	}
}

func displayNameFromEmail(email string) string {
	local, _, ok := strings.Cut(email, "@")
	if !ok || local == "" {
		return "User"
	}
	parts := strings.FieldsFunc(local, func(r rune) bool {
		return r == '.' || r == '_' || r == '-' || r == '+'
	})
	if len(parts) == 0 {
		return local
	}
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}

func maskLicenseKey(key string) string {
	clean := strings.ReplaceAll(strings.TrimSpace(key), " ", "")
	if len(clean) <= 8 {
		return "SIZ-••••-" + clean
	}
	prefix := clean[:3]
	if idx := strings.IndexByte(clean, '-'); idx > 0 && idx <= 6 {
		prefix = clean[:idx]
	}
	tail := clean[len(clean)-4:]
	return prefix + "-••••-" + tail
}

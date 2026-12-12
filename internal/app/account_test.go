package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func newTestAccountApp(t *testing.T) *App {
	t.Helper()
	cfgDir := t.TempDir()
	outDir := filepath.Join(cfgDir, "out")
	a := &App{
		configDir: cfgDir,
		account:   defaultAccountState(),
		settings:  defaultAppSettings(outDir),
	}
	return a
}

func TestEmailAuthLifecycle(t *testing.T) {
	a := newTestAccountApp(t)

	if _, err := a.SendAuthCode("not-an-email"); err == nil {
		t.Fatal("expected error for invalid email")
	}

	res, err := a.SendAuthCode("Harsh.Dev@Example.com")
	if err != nil {
		t.Fatalf("SendAuthCode failed: %v", err)
	}
	if !res.Sent || res.Email != "harsh.dev@example.com" || len(res.DemoCode) != 6 {
		t.Fatalf("unexpected SendAuthCode result: %+v", res)
	}

	if _, err := a.VerifyAuthCode("harsh.dev@example.com", "000000"); err == nil {
		t.Fatal("expected error for wrong code")
	}

	acc, err := a.VerifyAuthCode("harsh.dev@example.com", res.DemoCode[:3]+" "+res.DemoCode[3:])
	if err != nil {
		t.Fatalf("VerifyAuthCode failed: %v", err)
	}
	if !acc.SignedIn || acc.DisplayName != "Harsh Dev" {
		t.Fatalf("unexpected signed-in account: %+v", acc)
	}

	// Verify persistence reloads cleanly
	a2 := &App{configDir: a.configDir}
	a2.loadPersistedState()
	if !a2.GetAccountState().SignedIn || a2.GetAccountState().Email != "harsh.dev@example.com" {
		t.Fatalf("persisted sign-in not restored: %+v", a2.GetAccountState())
	}
}

func TestSigningIntoDifferentAccountClearsDodoBillingIdentity(t *testing.T) {
	a := newTestAccountApp(t)
	a.account = AccountState{
		SignedIn:       true,
		Email:          "previous@example.com",
		DodoCustomerID: "cus_previous123",
		SubscriptionID: "sub_previous123",
		Invoices:       []InvoiceItem{{ID: "inv_previous123"}},
	}

	challenge, err := a.SendAuthCode("next@example.com")
	if err != nil {
		t.Fatalf("SendAuthCode failed: %v", err)
	}
	account, err := a.VerifyAuthCode("next@example.com", challenge.DemoCode)
	if err != nil {
		t.Fatalf("VerifyAuthCode failed: %v", err)
	}
	if account.DodoCustomerID != "" || account.SubscriptionID != "" || len(account.Invoices) != 0 {
		t.Fatalf("expected old Dodo billing identity to be cleared, got: %+v", account)
	}
}

func TestLicenseSignOutAndDelete(t *testing.T) {
	a := newTestAccountApp(t)

	acc, err := a.ActivateLicense("SIZ-9921-ABCD-7732")
	if err != nil {
		t.Fatalf("ActivateLicense failed: %v", err)
	}
	if acc.Plan != "lifetime" || acc.PlanStatus != "active" || acc.BillingCycle != "lifetime" ||
		acc.PriceLabel != "$50" || acc.SeatsMax != 1 || len(acc.Invoices) != 1 {
		t.Fatalf("unexpected activated plan: %+v", acc)
	}

	acc, err = a.SignOut()
	if err != nil {
		t.Fatalf("SignOut failed: %v", err)
	}
	if acc.SignedIn || acc.Plan != "free" || acc.LicenseKey != "" {
		t.Fatalf("expected free signed-out state after SignOut, got: %+v", acc)
	}

	// Create dummy output file and verify DeleteAccountData wipes it + state.json
	if err := os.MkdirAll(a.settings.OutputDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(a.settings.OutputDir, "sample.jpg"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	acc, err = a.DeleteAccountData()
	if err != nil {
		t.Fatalf("DeleteAccountData failed: %v", err)
	}
	if acc.Plan != "free" {
		t.Fatalf("expected free state after delete, got: %+v", acc)
	}
	if _, err := os.Stat(a.stateFilePath()); !os.IsNotExist(err) {
		t.Fatalf("expected state file removed, stat err: %v", err)
	}
	if _, err := os.Stat(a.settings.OutputDir); !os.IsNotExist(err) {
		t.Fatalf("expected output dir removed, stat err: %v", err)
	}
}

func TestLegacyProLifetimePlanMigratesToLifetime(t *testing.T) {
	a := newTestAccountApp(t)
	saved := persistedState{
		Account: AccountState{
			Plan:         "pro",
			PlanStatus:   "active",
			BillingCycle: "lifetime",
			PriceLabel:   "$15",
		},
		Settings: defaultAppSettings(a.settings.OutputDir),
	}
	data, err := json.Marshal(saved)
	if err != nil {
		t.Fatalf("marshal legacy account state: %v", err)
	}
	if err := os.WriteFile(a.stateFilePath(), data, 0o600); err != nil {
		t.Fatalf("write legacy account state: %v", err)
	}

	a.loadPersistedState()
	if account := a.GetAccountState(); account.Plan != "lifetime" || account.BillingCycle != "lifetime" {
		t.Fatalf("expected old one-time Pro account to migrate to Lifetime, got %+v", account)
	}
}

func TestLegacyPrepaidAnnualStateIsCleared(t *testing.T) {
	app := newTestAccountApp(t)
	saved := persistedState{
		Account: AccountState{
			Plan:          "pro",
			PlanStatus:    "active",
			BillingCycle:  "year",
			PlanExpiresAt: time.Now().AddDate(1, 0, 0).UTC().Format(time.RFC3339),
		},
		Settings: defaultAppSettings(app.settings.OutputDir),
	}
	data, err := json.Marshal(saved)
	if err != nil {
		t.Fatalf("marshal prior prepaid account state: %v", err)
	}
	if err := os.WriteFile(app.stateFilePath(), data, 0o600); err != nil {
		t.Fatalf("write prior prepaid account state: %v", err)
	}
	app.loadPersistedState()
	account := app.GetAccountState()
	if account.Plan != "free" || account.PlanStatus != "free" ||
		account.BillingCycle != "forever" || account.PlanExpiresAt != "" {
		t.Fatalf("legacy prepaid annual state should be reset: %#v", account)
	}
}

func TestUpdateSettingsAndExternalURLValidation(t *testing.T) {
	a := newTestAccountApp(t)

	if _, err := a.UpdateSettings(AppSettings{DefaultRule: "nonsense ???"}); err == nil {
		t.Fatal("expected error for invalid default rule")
	}

	cfg, err := a.UpdateSettings(AppSettings{
		DefaultRule:  "512x512 <=200kb webp",
		SoundEnabled: "off",
		AutoCopy:     false,
	})
	if err != nil {
		t.Fatalf("UpdateSettings failed: %v", err)
	}
	if cfg.DefaultRule != "512x512 <=200kb webp" || cfg.SoundEnabled != "off" || cfg.AutoCopy {
		t.Fatalf("unexpected saved settings: %+v", cfg)
	}

	if err := a.OpenExternalURL("javascript:alert(1)"); err == nil {
		t.Fatal("expected rejection for non-https URL")
	}
	if err := a.OpenExternalURL("http://example.com"); err == nil {
		t.Fatal("expected rejection for plain http URL")
	}
}

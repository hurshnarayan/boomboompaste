package app

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

// Google OAuth 2.0 installed-app flow with PKCE.
const (
	googleAuthEndpoint     = "https://accounts.google.com/o/oauth2/v2/auth"
	googleTokenEndpoint    = "https://oauth2.googleapis.com/token"
	googleUserinfoEndpoint = "https://openidconnect.googleapis.com/v1/userinfo"

	// Google requires the registered redirect URI to match exactly, port
	// included, so the callback runs on a dedicated fixed-port loopback
	// listener instead of the app's random-port asset server. Register
	// http://127.0.0.1:39123/auth/google/callback as an authorized redirect
	// URI for the OAuth client in Google Cloud Console.
	googleCallbackPort = 39123
)

type googleAuthAttempt struct {
	State     string
	Verifier  string // PKCE code_verifier for the token exchange
	CreatedAt time.Time
}

var (
	googleAuthMu       sync.Mutex
	googleAuthAttempts = map[string]*googleAuthAttempt{}

	googleCallbackOnce sync.Once
	googleCallbackErr  error
	googleCallbackApp  *App
)

func googleClientID() string {
	return strings.TrimSpace(os.Getenv("SIZZIE_GOOGLE_CLIENT_ID"))
}

func googleRedirectURI() string {
	return fmt.Sprintf("http://127.0.0.1:%d/auth/google/callback", googleCallbackPort)
}

// newPKCEVerifier returns a 43-char base64url string (32 random bytes),
// within the 43-128 char range Google requires.
func newPKCEVerifier() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func pkceS256Challenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func newGoogleAuthState(verifier string) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	state := hex.EncodeToString(buf)
	googleAuthMu.Lock()
	now := time.Now()
	for key, att := range googleAuthAttempts {
		if now.Sub(att.CreatedAt) > browserAuthTTL {
			delete(googleAuthAttempts, key)
		}
	}
	googleAuthAttempts[state] = &googleAuthAttempt{State: state, Verifier: verifier, CreatedAt: now}
	googleAuthMu.Unlock()
	return state, nil
}

// consumeGoogleAuth validates the state, returns the stored PKCE verifier and
// removes the attempt so each sign-in works exactly once.
func consumeGoogleAuth(state string) (string, bool) {
	googleAuthMu.Lock()
	defer googleAuthMu.Unlock()
	att, ok := googleAuthAttempts[strings.TrimSpace(state)]
	if !ok {
		return "", false
	}
	delete(googleAuthAttempts, att.State)
	return att.Verifier, true
}

// StartGoogleSignIn opens the Google consent page in the system browser.
// Name and email come back from Google on the fixed-port callback, so no
// code entry is needed.
func (a *App) StartGoogleSignIn() (any, error) {
	clientID := googleClientID()
	if clientID == "" {
		return nil, errors.New("Google sign-in is not configured — set the SIZZIE_GOOGLE_CLIENT_ID environment variable and restart Sizzie")
	}
	if a.BaseURL() == "" {
		return nil, errors.New("local server is not running")
	}
	if err := ensureGoogleCallbackListener(a); err != nil {
		return nil, err
	}
	verifier, err := newPKCEVerifier()
	if err != nil {
		return nil, err
	}
	state, err := newGoogleAuthState(verifier)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("client_id", clientID)
	q.Set("redirect_uri", googleRedirectURI())
	q.Set("response_type", "code")
	q.Set("scope", "openid email profile")
	q.Set("state", state)
	q.Set("code_challenge", pkceS256Challenge(verifier))
	q.Set("code_challenge_method", "S256")
	q.Set("prompt", "select_account")
	if err := a.OpenExternalURL(googleAuthEndpoint + "?" + q.Encode()); err != nil {
		return nil, err
	}
	log.Printf("google sign-in started (redirect %s)", googleRedirectURI())
	return map[string]string{"status": "started"}, nil
}

// ensureGoogleCallbackListener starts the fixed-port loopback server that
// receives Google's redirect. Safe to call multiple times.
func ensureGoogleCallbackListener(a *App) error {
	googleCallbackOnce.Do(func() {
		ln, lerr := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", googleCallbackPort))
		if lerr != nil {
			googleCallbackErr = fmt.Errorf("cannot bind Google callback port %d (%v) — is another app using it?", googleCallbackPort, lerr)
			return
		}
		googleCallbackApp = a
		mux := http.NewServeMux()
		mux.HandleFunc("/auth/google/callback", handleGoogleCallback)
		srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
		go srv.Serve(ln)
		log.Printf("google callback listener on %s", googleRedirectURI())
	})
	return googleCallbackErr
}

type googleUserProfile struct {
	Name          string `json:"name"`
	Email         string `json:"email"`
	Picture       string `json:"picture"`
	EmailVerified bool   `json:"email_verified"`
}

// exchangeGoogleCode swaps the authorization code for an access token (PKCE,
// no client secret — installed apps are public clients) and fetches the
// user's profile from the userinfo endpoint.
func exchangeGoogleCode(clientID, code, verifier string) (*googleUserProfile, error) {
	form := url.Values{}
	form.Set("client_id", clientID)
	form.Set("code", code)
	form.Set("code_verifier", verifier)
	form.Set("grant_type", "authorization_code")
	form.Set("redirect_uri", googleRedirectURI())

	resp, err := http.PostForm(googleTokenEndpoint, form)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token exchange failed (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(body, &tok); err != nil || tok.AccessToken == "" {
		return nil, errors.New("token exchange returned no access token")
	}

	req, err := http.NewRequest(http.MethodGet, googleUserinfoEndpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
	uresp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer uresp.Body.Close()
	ubody, _ := io.ReadAll(io.LimitReader(uresp.Body, 1<<20))
	if uresp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("userinfo request failed (%d): %s", uresp.StatusCode, strings.TrimSpace(string(ubody)))
	}
	var profile googleUserProfile
	if err := json.Unmarshal(ubody, &profile); err != nil {
		return nil, err
	}
	if strings.TrimSpace(profile.Email) == "" {
		return nil, errors.New("Google account did not return an email address")
	}
	return &profile, nil
}

func handleGoogleCallback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	q := r.URL.Query()

	if e := q.Get("error"); e != "" {
		w.WriteHeader(http.StatusUnauthorized)
		writeGoogleStatusPage(w, "Sign-in cancelled.", "Google returned \""+e+"\". Go back to Sizzie and try again.")
		return
	}
	verifier, ok := consumeGoogleAuth(q.Get("state"))
	if !ok || strings.TrimSpace(q.Get("code")) == "" {
		w.WriteHeader(http.StatusUnauthorized)
		writeGoogleStatusPage(w, "This sign-in link is no longer valid.", "It expired or was already used. Go back to Sizzie and try Google sign-in again.")
		return
	}

	profile, err := exchangeGoogleCode(googleClientID(), q.Get("code"), verifier)
	if err != nil {
		log.Printf("google sign-in: %v", err)
		w.WriteHeader(http.StatusUnauthorized)
		writeGoogleStatusPage(w, "Google sign-in failed.", err.Error())
		return
	}

	a := googleCallbackApp
	if a != nil {
		displayName := strings.TrimSpace(profile.Name)
		if displayName == "" {
			displayName = displayNameFromEmail(profile.Email)
		}
		a.mu.Lock()
		a.account.SignedIn = true
		a.account.Email = strings.ToLower(strings.TrimSpace(profile.Email))
		a.account.DisplayName = displayName
		a.account.Plan = "free"
		if a.account.DeviceLabel == "" {
			a.account.DeviceLabel = defaultAccountState().DeviceLabel
		}
		if err := a.savePersistedStateLocked(); err != nil {
			log.Printf("google sign-in: persist account state: %v", err)
		}
		a.mu.Unlock()

		// Notify the WebView so the notch refreshes, same as the code flow.
		a.mu.RLock()
		win := a.window
		a.mu.RUnlock()
		if win != nil {
			win.Eval(`(function(){try{window.__bbpBrowserSignInDone&&window.__bbpBrowserSignInDone();}catch(e){}})();`)
		}
	}
	log.Printf("google sign-in completed for %s", profile.Email)

	w.Write([]byte(successPageHTML))
}

var googleStatusTmpl = template.Must(template.New("gstatus").Parse(googleStatusPageHTML))

func writeGoogleStatusPage(w http.ResponseWriter, title, msg string) {
	_ = googleStatusTmpl.Execute(w, map[string]string{"Title": title, "Message": msg})
}

const googleStatusPageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Sizzie — sign-in</title>
<style>
  html,body{margin:0;height:100%;font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;
    background:radial-gradient(1200px 700px at 50% -10%,#121722 0%,#0B0C0E 55%,#08090B 100%);
    color:rgba(255,255,255,0.94);display:flex;align-items:center;justify-content:center;}
  .card{max-width:420px;width:calc(100% - 48px);background:linear-gradient(180deg,rgba(255,255,255,0.05),rgba(255,255,255,0.016));
    border:1px solid rgba(255,255,255,0.09);border-radius:22px;padding:36px 32px;text-align:center;
    box-shadow:inset 0 1px 0 rgba(255,255,255,0.06),0 28px 72px rgba(0,0,0,0.72);backdrop-filter:blur(22px) saturate(1.25);}
  h1{font-size:20px;margin:0 0 10px;}
  p{font-size:13px;color:rgba(255,255,255,0.56);margin:0;line-height:1.55;word-break:break-word;}
</style></head>
<body><div class="card">
  <h1>{{.Title}}</h1>
  <p>{{.Message}}</p>
</div></body></html>`
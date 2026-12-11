package app

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// browserAuthTTL bounds how long a pending browser sign-in stays valid.
const browserAuthTTL = 10 * time.Minute

type browserAuthAttempt struct {
	State     string
	Code      string // the code the browser page must submit
	CreatedAt time.Time
}

var (
	browserAuthMu       sync.Mutex
	browserAuthAttempts = map[string]*browserAuthAttempt{}
)

func newBrowserAuthState() (string, string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	state := hex.EncodeToString(buf)
	codeBuf := make([]byte, 3)
	if _, err := rand.Read(codeBuf); err != nil {
		return "", "", err
	}
	code := strings.ToUpper(hex.EncodeToString(codeBuf))
	browserAuthMu.Lock()
	now := time.Now()
	for key, att := range browserAuthAttempts {
		if now.Sub(att.CreatedAt) > browserAuthTTL {
			delete(browserAuthAttempts, key)
		}
	}
	browserAuthAttempts[state] = &browserAuthAttempt{State: state, Code: code, CreatedAt: now}
	browserAuthMu.Unlock()
	return state, code, nil
}

// consumeBrowserAuth validates state + code and removes the attempt so each
// sign-in link works exactly once.
func consumeBrowserAuth(state, code string) bool {
	browserAuthMu.Lock()
	defer browserAuthMu.Unlock()
	att, ok := browserAuthAttempts[state]
	if !ok {
		return false
	}
	delete(browserAuthAttempts, state)
	return strings.EqualFold(strings.TrimSpace(code), att.Code)
}

// StartBrowserSignIn creates a one-shot sign-in attempt and opens the
// loopback sign-in page in the system browser. The returned code is shown
// in the app notch so the user can type it into the browser page.
func (a *App) StartBrowserSignIn() (any, error) {
	state, code, err := newBrowserAuthState()
	if err != nil {
		return nil, err
	}
	base := a.BaseURL()
	if base == "" {
		return nil, errors.New("local server is not running")
	}
	target := base + "auth/login?state=" + url.QueryEscape(state)
	if err := a.OpenExternalURL(target); err != nil {
		return nil, err
	}
	return map[string]string{"code": code}, nil
}

var browserLoginTmpl = template.Must(template.New("login").Parse(browserLoginHTML))

func (a *App) handleAuthLogin(w http.ResponseWriter, r *http.Request) {
	state := r.URL.Query().Get("state")
	browserAuthMu.Lock()
	att, ok := browserAuthAttempts[state]
	browserAuthMu.Unlock()
	if !ok || time.Since(att.CreatedAt) > browserAuthTTL {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(expiredPageHTML))
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = browserLoginTmpl.Execute(w, map[string]string{"State": state})
}

func (a *App) handleAuthCallback(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if !consumeBrowserAuth(q.Get("state"), q.Get("code")) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(expiredPageHTML))
		return
	}

	// Demo account: sign in the local demo account with the email typed in
	// the browser, same field mutations the in-app modal flow uses.
	email := strings.ToLower(strings.TrimSpace(q.Get("email")))
	if email == "" {
		email = "you@sizzie.app"
	}
	name := strings.TrimSpace(q.Get("name"))
	displayName := name
	if displayName == "" {
		displayName = displayNameFromEmail(email)
	}
	a.mu.Lock()
	a.account.SignedIn = true
	a.account.Email = email
	a.account.DisplayName = displayName
	a.account.Plan = "free"
	if a.account.DeviceLabel == "" {
		a.account.DeviceLabel = defaultAccountState().DeviceLabel
	}
	if err := a.savePersistedStateLocked(); err != nil {
		log.Printf("browser sign-in: persist account state: %v", err)
	}
	a.mu.Unlock()

	// Notify the WebView so the notch shows "Sign in complete" and refreshes.
	a.mu.RLock()
	win := a.window
	a.mu.RUnlock()
	if win != nil {
		win.Eval(`(function(){try{window.__bbpBrowserSignInDone&&window.__bbpBrowserSignInDone();}catch(e){}})();`)
	}
	log.Printf("browser sign-in completed for %s", email)

	w.Write([]byte(successPageHTML))
}

const expiredPageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Sizzie — link expired</title>
<style>
  html,body{margin:0;height:100%;font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;
    background:radial-gradient(1200px 700px at 50% -10%,#121722 0%,#0B0C0E 55%,#08090B 100%);
    color:rgba(255,255,255,0.94);display:flex;align-items:center;justify-content:center;}
  .card{max-width:420px;width:calc(100% - 48px);background:linear-gradient(180deg,rgba(255,255,255,0.05),rgba(255,255,255,0.016));
    border:1px solid rgba(255,255,255,0.09);border-radius:22px;padding:36px 32px;text-align:center;
    box-shadow:inset 0 1px 0 rgba(255,255,255,0.06),0 28px 72px rgba(0,0,0,0.72);backdrop-filter:blur(22px) saturate(1.25);}
  h1{font-size:20px;margin:0 0 10px;}
  p{font-size:13px;color:rgba(255,255,255,0.56);margin:0;line-height:1.55;}
</style></head>
<body><div class="card">
  <h1>This sign-in link is no longer valid.</h1>
  <p>It expired or was already used. Go back to Sizzie and tap “Sign in” to get a fresh link.</p>
</div></body></html>`

const successPageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Sizzie — you're signed in</title>
<style>
  html,body{margin:0;height:100%;font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;
    background:radial-gradient(1200px 700px at 50% -10%,#121722 0%,#0B0C0E 55%,#08090B 100%);
    color:rgba(255,255,255,0.94);display:flex;align-items:center;justify-content:center;}
  .card{max-width:440px;width:calc(100% - 48px);background:linear-gradient(180deg,rgba(255,255,255,0.05),rgba(255,255,255,0.016));
    border:1px solid rgba(255,255,255,0.09);border-radius:22px;padding:44px 34px;text-align:center;
    box-shadow:inset 0 1px 0 rgba(255,255,255,0.06),0 28px 72px rgba(0,0,0,0.72);backdrop-filter:blur(22px) saturate(1.25);}
  .mark{width:52px;height:52px;border-radius:16px;margin:0 auto 18px;display:flex;align-items:center;justify-content:center;
    background:linear-gradient(180deg,#4E9BFF,#2B86FF);box-shadow:inset 0 1px 0 rgba(255,255,255,0.4),0 10px 26px -12px rgba(43,134,255,0.55);}
  .mark svg{width:26px;height:26px;}
  h1{font-size:22px;font-weight:700;margin:0 0 8px;letter-spacing:-0.01em;}
  p{font-size:13px;color:rgba(255,255,255,0.56);margin:0;line-height:1.6;}
  .fine{margin-top:16px;font-size:11.5px;color:rgba(255,255,255,0.36);}
</style></head>
<body><div class="card">
  <div class="mark"><svg viewBox="0 0 24 24" fill="none"><path d="M4.5 12.5l5 5 10-10" stroke="#fff" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"/></svg></div>
  <h1>You're signed in.</h1>
  <p>Sizzie should be open now.<br>You can close this tab.</p>
  <p class="fine">Welcome back — your session is ready on this device.</p>
</div></body></html>`

const browserLoginHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Sign in to Sizzie</title>
<style>
  :root{
    --bg-0:#0B0C0E; --text-1:rgba(255,255,255,0.94); --text-2:rgba(255,255,255,0.56); --text-3:rgba(255,255,255,0.36);
    --accent:#2B86FF; --danger:#FF6B6B;
  }
  *{box-sizing:border-box;}
  html,body{margin:0;min-height:100%;}
  body{
    font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Inter,sans-serif;
    background:radial-gradient(1200px 700px at 50% -10%,#121722 0%,var(--bg-0) 55%,#08090B 100%);
    color:var(--text-1);
    display:flex;align-items:center;justify-content:center;
    padding:32px 20px;
    -webkit-font-smoothing:antialiased;
  }
  .shell{width:100%;max-width:392px;}
  .brand{display:flex;align-items:center;gap:10px;justify-content:center;margin-bottom:22px;}
  .brand .logo{
    width:30px;height:30px;border-radius:9px;
    background:linear-gradient(180deg,#4E9BFF,#2B86FF);
    box-shadow:inset 0 1px 0 rgba(255,255,255,0.4),0 8px 20px -10px rgba(43,134,255,0.6);
    display:flex;align-items:center;justify-content:center;
  }
  .brand .logo svg{width:16px;height:16px;}
  .brand .name{font-size:15px;font-weight:700;letter-spacing:0.01em;}
  .card{
    background:linear-gradient(180deg,rgba(255,255,255,0.05),rgba(255,255,255,0.016));
    border:1px solid rgba(255,255,255,0.09);
    border-radius:22px;
    padding:34px 30px 30px;
    box-shadow:inset 0 1px 0 rgba(255,255,255,0.06),0 28px 72px rgba(0,0,0,0.72);
    backdrop-filter:blur(22px) saturate(1.25);
    -webkit-backdrop-filter:blur(22px) saturate(1.25);
  }
  h1{font-size:19px;font-weight:700;margin:0 0 6px;letter-spacing:-0.01em;}
  .caption{font-size:11.5px;color:var(--text-2);margin:0 0 24px;line-height:1.5;}
  .field{margin-bottom:14px;}
  label{display:block;font-size:11px;font-weight:600;color:var(--text-2);margin-bottom:7px;letter-spacing:0.02em;}
  input{
    width:100%;height:42px;border-radius:12px;
    border:1.5px solid rgba(255,255,255,0.14);
    background:rgba(14,16,20,0.72);
    color:var(--text-1);font-size:14px;font-family:inherit;
    padding:0 14px;outline:none;
    transition:border-color .16s ease,box-shadow .16s ease,background .16s ease;
  }
  input::placeholder{color:var(--text-3);}
  input:focus{border-color:var(--accent);box-shadow:0 0 0 3px rgba(43,134,255,0.24);background:rgba(14,16,20,0.9);}
  .code-row{display:flex;gap:10px;}
  .code-row input{flex:1;text-transform:uppercase;letter-spacing:0.34em;font-weight:700;text-align:center;}
  button.cta{
    width:100%;height:42px;margin-top:10px;border:none;border-radius:999px;cursor:pointer;
    font-family:inherit;font-size:13.5px;font-weight:700;color:#fff;letter-spacing:0.01em;
    background:linear-gradient(180deg,#4E9BFF 0%,#2B86FF 55%,#1F6FE0 100%);
    box-shadow:inset 0 1px 0 rgba(255,255,255,0.4),0 10px 26px -12px rgba(43,134,255,0.6);
    transition:transform .12s ease,box-shadow .16s ease,filter .16s ease;
  }
  button.cta:hover{filter:brightness(1.07);box-shadow:inset 0 1px 0 rgba(255,255,255,0.45),0 12px 30px -12px rgba(43,134,255,0.7);}
  button.cta:active{transform:scale(0.985);}
  button.cta:disabled{opacity:.55;cursor:default;filter:none;}
  .error{
    display:none;margin-top:14px;padding:10px 12px;border-radius:10px;
    background:rgba(255,107,107,0.1);border:1px solid rgba(255,107,107,0.28);
    color:var(--danger);font-size:12px;line-height:1.45;
  }
  .error.show{display:block;}
  .hint{margin-top:18px;font-size:11px;color:var(--text-3);text-align:center;line-height:1.5;}
  .spinner{
    display:none;width:16px;height:16px;border-radius:50%;
    border:2px solid rgba(255,255,255,0.35);border-top-color:#fff;
    animation:spin .7s linear infinite;vertical-align:-3px;margin-right:8px;
  }
  button.loading .spinner{display:inline-block;}
  @keyframes spin{to{transform:rotate(360deg);}}
</style></head>
<body>
<div class="shell">
  <div class="brand">
    <div class="logo"><svg viewBox="0 0 24 24" fill="none"><path d="M13 2L4.5 13.5H11L9.5 22L19.5 9.5H12.5L13 2Z" fill="#fff"/></svg></div>
    <div class="name">Sizzie</div>
  </div>
  <div class="card">
    <h1>Sign in to Sizzie</h1>
    <p class="caption">Demo sign-in — enter your name and email, then the 6-character code shown in the app.</p>
    <form id="f" method="GET" action="/auth/callback">
      <input type="hidden" name="state" value="{{.State}}">
      <div class="field">
        <label for="name">NAME</label>
        <input id="name" name="name" type="text" placeholder="Your name" autocomplete="name" required>
      </div>
      <div class="field">
        <label for="email">EMAIL</label>
        <input id="email" name="email" type="email" placeholder="you@example.com" autocomplete="email" required>
      </div>
      <div class="field">
        <label for="code">ACCESS CODE</label>
        <div class="code-row">
          <input id="code" name="code" type="text" inputmode="text" maxlength="6" placeholder="••••••" autocomplete="one-time-code" required>
        </div>
      </div>
      <button class="cta" id="submit" type="submit"><span class="spinner"></span><span class="label">Sign in</span></button>
      <div class="error" id="err"></div>
    </form>
    <p class="hint">This page only talks to the Sizzie app on your computer.<br>Nothing leaves your machine.</p>
  </div>
</div>
<script>
  (function(){
    var form=document.getElementById('f');
    var btn=document.getElementById('submit');
    var err=document.getElementById('err');
    var name=document.getElementById('name');
    var email=document.getElementById('email');
    var code=document.getElementById('code');
    var saved='',savedName='';
    try{saved=localStorage.getItem('sizzie-email')||'';savedName=localStorage.getItem('sizzie-name')||'';}catch(e){}
    if(saved)email.value=saved;
    if(savedName)name.value=savedName;
    code.focus();
    form.addEventListener('submit',function(ev){
      ev.preventDefault();
      var n=name.value.trim(), e=email.value.trim(), c=code.value.trim().toUpperCase();
      err.classList.remove('show');
      if(!n){err.textContent='Enter your name.';err.classList.add('show');name.focus();return;}
      if(!e||e.indexOf('@')<0){err.textContent='Enter a valid email address.';err.classList.add('show');email.focus();return;}
      if(c.length!==6){err.textContent='Enter the 6-character code from the app.';err.classList.add('show');code.focus();return;}
      btn.classList.add('loading');btn.disabled=true;
      try{localStorage.setItem('sizzie-email',e);localStorage.setItem('sizzie-name',n);}catch(e2){}
      var q=new URLSearchParams({state:form.elements.state.value,name:n,email:e,code:c});
      fetch('/auth/callback?'+q.toString(),{method:'GET'}).then(function(r){
        return r.text().then(function(t){return {ok:r.ok,t:t};});
      }).then(function(res){
        if(res.ok){document.open();document.write(res.t);document.close();}
        else{btn.classList.remove('loading');btn.disabled=false;err.textContent=res.t.indexOf('no longer valid')>=0?'This sign-in link expired. Go back to Sizzie and tap “Sign in” again.':'Wrong code. Check the app and try again.';err.classList.add('show');code.select();}
      }).catch(function(){btn.classList.remove('loading');btn.disabled=false;err.textContent='Could not reach the app. Is Sizzie still running?';err.classList.add('show');});
    });
  })();
</script>
</body></html>`
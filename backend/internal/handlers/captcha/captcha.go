// Package captcha exposes GET /captcha/config and the GET /captcha HTML page
// (reCAPTCHA v2 widget for the mobile WebView).
package captcha

import (
	"html/template"
	"net/http"

	"github.com/gin-gonic/gin"

	"sevinde/internal/app"
	"sevinde/internal/handlers/source"
)

// Register mounts the captcha routes on api (/api/v1).
func Register(api *gin.RouterGroup, deps app.Deps) {
	h := &handler{deps: deps}
	api.GET("/captcha/config", h.config)
	api.GET("/captcha", h.page)
}

type handler struct{ deps app.Deps }

// Enabled reports whether captcha verification is active (enabled + secret set).
func Enabled(deps app.Deps) bool {
	return deps.Cfg.CaptchaEnabled && deps.Cfg.RecaptchaSecretKey != ""
}

func (h *handler) config(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"enabled": Enabled(h.deps), "site_key": h.deps.Cfg.RecaptchaSiteKey})
}

var pageTmpl = template.Must(template.New("captcha").Parse(`<!doctype html>
<html lang="ro">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, maximum-scale=1">
<title>SeVinde · Verificare</title>
<style>
  :root { --acc:#0B7A55; --bg:#F3F5F2; --surf:#FFFFFF; --ink:#0F1A14; --mute:#5B6760; --line:#E3E8E3; }
  @media (prefers-color-scheme: dark) {
    :root { --acc:#3DD69A; --bg:#0B0F0D; --surf:#141A17; --ink:#E8EFEA; --mute:#93A39A; --line:#25302B; }
  }
  html,body { margin:0; height:100%; background:var(--bg); color:var(--ink);
    font-family: Geist, Inter, system-ui, -apple-system, sans-serif; }
  .wrap { min-height:100%; display:flex; align-items:center; justify-content:center; padding:16px; box-sizing:border-box; }
  .card { background:var(--surf); border:1px solid var(--line); border-radius:18px; padding:24px 20px; max-width:360px; width:100%;
    box-shadow:0 1px 2px rgba(16,24,20,.05); text-align:center; }
  .logo { display:inline-flex; align-items:center; gap:8px; font-weight:700; font-size:18px; color:var(--ink); margin-bottom:16px; }
  .logo span { width:28px; height:28px; border-radius:8px; background:var(--acc); color:#fff; display:inline-flex;
    align-items:center; justify-content:center; font-weight:700; }
  h1 { font-size:20px; letter-spacing:-0.4px; margin:0 0 6px; }
  p { color:var(--mute); font-size:14px; margin:0 0 18px; }
  #widget { display:inline-block; min-height:78px; }
  #status { margin-top:14px; font-size:14px; color:var(--acc); font-weight:600; min-height:20px; }
  #token { margin-top:10px; font-family:"Geist Mono", ui-monospace, monospace; font-size:10px; color:var(--mute);
    word-break:break-all; max-height:60px; overflow:hidden; }
  .src { margin-top:16px; font-size:11px; color:var(--mute); }
  .src a { color:var(--mute); }
</style>
</head>
<body>
<div class="wrap"><div class="card">
  <div class="logo"><span>s</span>sevinde</div>
  <h1>Confirmă că nu ești robot</h1>
  <p>Bifează caseta de mai jos pentru a publica anunțul.</p>
  <div id="widget"></div>
  <div id="status"></div>
  <div id="token"></div>
  <div class="src"><a href="{{.ProjectURL}}">Bazat pe SeVinde</a> ·
    <a href="{{.SourceURL}}">cod sursă (AGPL-3.0)</a></div>
</div></div>
<script>
  function onToken(token) {
    document.getElementById('token').textContent = token;
    document.getElementById('status').textContent = 'Verificare reușită';
    if (window.Captcha && window.Captcha.postMessage) { window.Captcha.postMessage(token); }
  }
  function onExpired() {
    document.getElementById('token').textContent = '';
    document.getElementById('status').textContent = 'Verificarea a expirat, încearcă din nou';
  }
  function onCaptchaLoad() {
    grecaptcha.render('widget', { sitekey: {{.SiteKey}}, callback: onToken, 'expired-callback': onExpired,
      theme: (window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches) ? 'dark' : 'light' });
  }
</script>
<script src="https://www.google.com/recaptcha/api.js?onload=onCaptchaLoad&render=explicit&hl=ro" async defer></script>
</body>
</html>`))

func (h *handler) page(c *gin.Context) {
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Status(http.StatusOK)
	_ = pageTmpl.Execute(c.Writer, struct{ SiteKey, ProjectURL, SourceURL string }{
		h.deps.Cfg.RecaptchaSiteKey, source.ProjectURL, source.BackendRepo,
	})
}

# Free Gemini API

Unofficial local Gemini proxy: Chrome owns the Google login; Go relays OpenAI-compatible chat.

## Language

**LiveJar**:
The Cookie header taken from the HTTP client's current cookie store for the next Gemini request.
_Avoid_: RawCookies as the send path, frozen dump, snapshot cookies

**StaleDump**:
An on-disk `account_*.json` (or `RawCookies` at load time) that is not what Chrome's CookieMonster currently holds.
_Avoid_: expired cookies, session expired (as the cause)

**LoginRedirect**:
Gemini HTML that contains `ServiceLogin` or `login.google.com` instead of `SNlM0e`.
_Avoid_: session expired (as a distinct event), 401 (unless the HTTP status is actually 401)

**ChromeSessionOffline**:
No extension worker, or no cookie-file update after `trigger_sync`, so this CookieWorker cannot recover.
_Avoid_: session expired, refresh cookies (as a user action)

**CookieWorker**:
A Gemini client bound to one Google account's LiveJar.
_Avoid_: account, session (unqualified)

**Guest**:
A client with no cookies that may still call free-tier Gemini.
_Avoid_: anonymous worker as a CookieWorker

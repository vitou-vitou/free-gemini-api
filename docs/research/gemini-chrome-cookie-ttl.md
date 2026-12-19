# Gemini / Google account cookies and unofficial Chrome-to-API bridges

**Scope:** local-only personal Chrome session. No cookie values. Files under `free-gemini-api/cookies/` were not opened.

**Date:** 2026-12-19.

## Verdict

Cookies used by unofficial Gemini web bridges fail quickly because **Google rotates short-lived session tokens in the live browser cookie store**, not because the long-lived account cookies (`SID` / `HSID`) hit their advertised two-year `Expires`. A JSON dump is a **point-in-time copy**. After `__Secure-1PSIDTS` / `__Secure-3PSIDTS` (and similar) are overwritten in Chrome, the dump is stale even if Chrome itself is still signed in. That matches RFC 6265 replacement semantics and what high-star unofficial clients and yt-dlp document in production-like use.

**What thousands of developers have actually confirmed:**

1. **Keep using a live cookie store** (Chrome profile / `--cookies-from-browser` / extension `getAll` on change) — strongest evidence (yt-dlp wiki + issues; Playwright persistent profile).
2. **Apply `Set-Cookie` from Google’s rotate/refresh responses into the HTTP jar** (`accounts.google.com/RotateCookies` in gemini-webapi) — strong evidence (~3.9k-star library + many issues).
3. **Do not freeze cookies while a real Google tab keeps rotating them** — strong evidence (yt-dlp extractor wiki; Gemini-API issue #6).
4. **Periodic visit to the live site in the same profile** refreshes tokens because Chrome, not the dump, is the source of truth — inferred from Chromium cookie store + DBSC; Gemini-specific “visit gemini.google.com every N minutes” as a standalone recipe is **UNCONFIRMED** as a documented production SOP.

This repo already listens to `chrome.cookies.onChanged` and pulls `chrome.cookies.getAll`, then **writes snapshots to disk** and treats **`expirationDate` of PSIDTS/SIDCC** as health. The gap is treating dump TTL as session TTL. Rotation replaces the **value** before wall-clock expiry; a stale file can look “expiring_soon” or “expired” while Chrome is healthy, or look “healthy” while the value is already rotated and the file was not updated (MV3 worker asleep, Chrome closed, WS down).

**Official path for API use:** Gemini API / Google AI Studio keys, not gemini.google.com cookies.

---

## Why cookies die

### 1. `Expires` is a ceiling, not a promise of a stable value

RFC 6265: if the user agent receives a new cookie with the same name, domain, and path, the old cookie is **evicted and replaced**. Servers delete cookies by sending `Expires` in the past. User agents may also evict cookies early. So a dump’s `expirationDate` can still be hours in the future while the **value** in Chrome is already a different token.

- https://httpwg.org/specs/rfc6265.html (sections 4.1.2, 5.3)

Chromium’s cookie store (`CookieMonster`) implements that invariant: equivalent cookies (name + domain + path) replace the previous cookie; persistent cookies go to the profile SQLite store.

- https://chromium.googlesource.com/chromium/src/+/HEAD/net/cookies/
- https://chromium.googlesource.com/chromium/src/+/HEAD/net/cookies/cookie_store.h

### 2. Google documents long-lived **account** cookies; it does not document PSIDTS as a 2h product TTL

From Google’s first-party cookie policy:

| Name | Google’s published role / lifetime | Bridge relevance |
| --- | --- | --- |
| **SID**, **HSID** | Auth/security. Digitally signed encrypted account ID + last sign-in. **Last 2 years.** | Long-lived session identity. Dumping them does not stop **other** cookies from rotating. |
| **NID** | Preferences / signed-out ads / analytics. **Expires 6 months from last use.** | Not the Gemini web auth token unofficial clients require. |

- https://policies.google.com/technologies/cookies

**SSID, APISID, SAPISID:** not named on that policy page. Chromium Gaia/OAuth multilogin tests treat them as sign-in cookies with `maxAge` **63070000** seconds (~2 years), same order of magnitude as SID.

- https://chromium.googlesource.com/chromium/src/+/refs/tags/140.0.7335.1/google_apis/gaia/oauth_multilogin_result_unittest.cc

**`__Secure-1PSID`, `__Secure-3PSID`:** not on Google’s public cookie page. Unofficial Gemini clients treat `__Secure-1PSID` as the **stable-ish account cookie** you copy once, and `__Secure-1PSIDTS` as the **rotating** companion. Chromium’s Gaia fake server and bound-session tests emit `__Secure-1PSIDTS` / `__Secure-3PSIDTS` as distinct cookies from PSID.

- https://github.com/HanaokaYuzu/Gemini-API/blob/master/README.md (auth: copy `__Secure-1PSID` and `__Secure-1PSIDTS`)
- https://github.com/chromium/chromium/blob/main/google_apis/gaia/fake_gaia.cc (`__Secure-1PSIDTS`, `__Secure-3PSIDTS`)

**`__Secure-1PSIDTS`, `__Secure-3PSIDTS`:** not on Google’s cookie policy page. In Chromium they are the **bound-session / DBSC credential cookies** (type `cookie`, names `__Secure-1PSIDTS` / `__Secure-3PSIDTS`), refreshed via a rotate URL (`RotateBoundCookiesProto` in signin internals tests). Chrome’s DBSC docs: sessions use **short-lived cookies**; when one expires, Chrome proves device key possession and **refreshes** them. Example short-lived `Max-Age` in the DBSC guide is **600 seconds (10 minutes)** for a generic `auth_cookie` — that is an **example**, not a published Google Account TTL.

- https://developer.chrome.com/docs/web-platform/device-bound-session-credentials
- Chromium: `register_bound_session_payload_unittest.cc`, `signin_internals_ui_unittest.cc` (`__Secure-1PSIDTS, __Secure-3PSIDTS`, `https://accounts.google.com/RotateBoundCookiesProto`)

**SIDCC:** not described on Google’s cookie policy page. This repo’s health checker treats it like PSIDTS. **UNCONFIRMED** as an official rotation token or as a 2h TTL. RFC 6265 still applies if Google overwrites it.

**Device Bound Session Credentials (Chromium Chrome):** Gemini-API’s README states that recent Chromium browsers use DBSC, which “causes cookies to remain valid for only a few hours and prevents them from being renewed” when copied out of Chrome (hardware-bound refresh cannot be replayed from a JSON file). That is library documentation pointing at Chrome’s DBSC design, not a Google Account help article.

- https://github.com/HanaokaYuzu/Gemini-API/blob/master/README.md
- https://developer.chrome.com/docs/web-platform/device-bound-session-credentials (refresh requires TPM-backed proof; exported cookies cannot complete that flow)

### 3. Unofficial Gemini clients: PSIDTS expires “frequently”; the fix is rotate + cache, not a longer dump TTL

HanaokaYuzu/Gemini-API (**~3922 stars**, PyPI `gemini-webapi`):

- Auth error text: `SECURE_1PSIDTS could get expired frequently, please make sure cookie values are up to date.`
- Background task `start_auto_refresh` / `rotate_1psidts` POSTs `https://accounts.google.com/RotateCookies`, then **saves the updated jar** (including new `__Secure-1PSIDTS`) to a cache file (`chmod 0o600`).
- README: after `init(..., auto_refresh=True)`, the client “automatically refresh[es] `__Secure-1PSIDTS` in the background as long as the process is alive.”
- README: auto-refresh from a **copied** cookie may force re-login in the **browser**; recommended workaround is cookies from a **separate / private session that you then close** so the browser does not keep rotating against the Python jar (issue #6).
- Issue #6: users report PSIDTS dying in **5–10 minutes** if Gemini stays open in the same browser that was harvested; closing Gemini after copy lasted **over a week** / maintainer “around 1 month” on a **separate** account. That is **concurrent live browser vs frozen jar**, not calendar expiry of SID.
- Issues #153, #203, #234, #275, #114 (downstream): rotate endpoint sometimes returns **no new PSIDTS**; session then dies; maintainers attribute this to Google invalidating cookies / risk controls; recovery is **fresh cookies**, lower reuse, or another account.

Sources:

- https://github.com/HanaokaYuzu/Gemini-API
- https://github.com/HanaokaYuzu/Gemini-API/blob/master/src/gemini_webapi/utils/rotate_1psidts.py
- https://github.com/HanaokaYuzu/Gemini-API/blob/master/src/gemini_webapi/constants.py (`ROTATE_COOKIES = "https://accounts.google.com/RotateCookies"`)
- https://github.com/HanaokaYuzu/Gemini-API/issues/6
- https://github.com/HanaokaYuzu/Gemini-API/issues/153
- https://github.com/HanaokaYuzu/Gemini-API/issues/275
- https://github.com/Nativu5/Gemini-FastAPI/issues/114

**dongrixinyu:** no widely starred Gemini/Bard cookie client under that name was found. The production-scale unofficial pattern is **gemini-webapi** above.

### 4. yt-dlp (YouTube/Google cookies): same freeze-vs-rotate failure, ~217k stars

yt-dlp wiki (**yt-dlp/yt-dlp**, **~216676 stars**):

> “YouTube rotates account cookies frequently on open YouTube browser tabs as a security measure. To export cookies that will remain working with yt-dlp, you will need to export cookies in such a way that they are never rotated.”

Recommended: incognito login → `robots.txt` (no further browsing) → export → **close that session so it never opens again**. `--cookies-from-browser` against a **daily-use** profile exports cookies that the still-open tab then rotates, so the file dies. Maintainers confirm: cookiefile fails, live browser extract works, because **the file was already invalidated**.

- https://github.com/yt-dlp/yt-dlp/wiki/Extractors#exporting-youtube-cookies
- https://github.com/yt-dlp/yt-dlp/wiki/FAQ#how-do-i-pass-cookies-to-yt-dlp
- https://github.com/yt-dlp/yt-dlp/issues/13013
- https://github.com/yt-dlp/yt-dlp/issues/12912

This is YouTube, not Gemini. It is the same Google-account cookie-rotation class of bug unofficial Gemini bridges hit.

### 5. Live Chrome profile vs cookie snapshot (Playwright / Puppeteer / CDP)

**Playwright** `launchPersistentContext(userDataDir)`: “Path to a User Data Directory, which stores browser session data like cookies and local storage.” Isolated `browser.newContext()` / `storageState()` is an explicit **snapshot**. Persistent context keeps Chrome’s on-disk cookie DB as the source of truth. Playwright also warns: **do not point `userDataDir` at the default Chrome profile** (Chrome remote-debugging policy).

- https://playwright.dev/docs/api/class-browsertype#browser-type-launch-persistent-context
- https://developer.chrome.com/blog/remote-debugging-port

**Puppeteer** `userDataDir`: same Chromium profile directory; tests assert cookies **restore across launches** from that dir.

- https://pptr.dev/api/puppeteer.launchoptions
- https://github.com/puppeteer/puppeteer/blob/main/test/src/launcher.spec.ts (`userDataDir option should restore cookies`)

**CDP:** `Network.getAllCookies` returns **all browser cookies from the live store** (now marked **deprecated** in favor of `Storage.getCookies` in Chrome DevTools Protocol). That is a live read, not a durable cache.

- https://github.com/ChromeDevTools/devtools-protocol/blob/master/pdl/domains/Network.pdl

**chrome.cookies:** `getAll` reads the store; `onChanged` fires on set/remove. Updating a cookie is **two events**: remove (`cause: "overwrite"`) then set (`cause: "explicit"`). `expirationDate` is omitted for session cookies.

- https://developer.chrome.com/docs/extensions/reference/api/cookies

### 6. MV3 service workers miss rotations unless Chrome is up and the worker can run

Chrome terminates extension service workers:

- after **30 seconds of inactivity** (events / extension API calls reset the timer);
- if a single request takes **> 5 minutes**;
- if `fetch()` takes **> 30 seconds**.

Incoming events **revive** a dormant worker. Global variables (e.g. `ws`) are lost on kill. Chrome **does not support** keeping a consumer extension SW alive indefinitely (enterprise/education exception only).

- https://developer.chrome.com/docs/extensions/develop/concepts/service-workers/lifecycle
- https://developer.chrome.com/docs/extensions/develop/migrate/to-service-workers (indefinite keep-alive not allowed for general extensions)
- https://developer.chrome.com/blog/longer-esw-lifetimes

**Chrome 116:** an **open WebSocket** extends SW lifetime; WS traffic resets the idle timer.

- Same lifecycle doc, “Chrome 116”

**chrome.alarms:** Chrome 120 reduced minimum period to **30 seconds**. Alarms fire while the device sleeps only after wake; they do not wake the device. This repo’s `periodInMinutes: 0.4` is **24 seconds**, below the documented 30s MV3 floor, so Chrome may delay the alarm.

- https://developer.chrome.com/docs/extensions/reference/api/alarms
- https://developer.chrome.com/docs/extensions/whats-new (Chrome 120: 30s alarm granularity)

**Implication for this bridge:** `cookies.onChanged` only exists while **Chrome is running**. If the SW is dead, the next cookie change should wake it **if Chrome still processes the cookie write**. If Chrome is closed, Google cannot rotate cookies in that profile, and the **disk snapshot is frozen**. If Chrome is open, Google/DBSC rotates PSIDTS, `onChanged` should fire **and** this extension must have a live WS/HTTP path to the Go server. If the SW died and WS was dropped, the first alarm/WS reconnect must `getAll` again or the Go JSON stays stale.

---

## Cookie name map (sourced)

| Cookie | Long-lived vs rotation | First-party source | Notes |
| --- | --- | --- | --- |
| SID, HSID | Long-lived (~2 years) | Google cookie policy | Auth pair. |
| SSID, APISID, SAPISID | Long-lived (~2 years `maxAge` in Chromium tests) | Chromium `oauth_multilogin_result_unittest.cc` | Not on Google cookie policy page. |
| `__Secure-1PSID`, `__Secure-3PSID` | Treated as **account** cookies by unofficial Gemini clients; **UNCONFIRMED** official lifetime | Gemini-API README; Chromium Gaia tests | Do not appear on policies.google.com cookie list. |
| `__Secure-1PSIDTS`, `__Secure-3PSIDTS` | **Rotation / bound-session short-lived credentials** | Chromium bound-session tests + Chrome DBSC docs + Gemini-API rotate | This is what unofficial bridges mean by “cookies expire quickly.” |
| SIDCC | **UNCONFIRMED** | Not on Google cookie policy | This repo uses it as a TTL signal anyway. |
| NID | ~6 months from last use | Google cookie policy | Preferences / ads, not Gemini web API auth. |

---

## Fixes ranked by evidence

Ranked by **independent, high-volume confirmation**, not by how well they match this repo.

### Rank 1 — Use the live browser cookie store (do not freeze)

**Evidence:** yt-dlp wiki + maintainer comments on issues with **216k+ stars**; Playwright/Puppeteer persistent `userDataDir`; Chrome `cookies.getAll` / CDP live read.

**What works:** `--cookies-from-browser` / extension `getAll` / persistent profile **at request time**. Chrome (and DBSC) refresh tokens in the SQLite cookie DB; the next read sees the new value.

**What fails:** Netscape/JSON export while the same profile keeps browsing Google/YouTube/Gemini.

### Rank 2 — Rolling `Set-Cookie` into the HTTP jar (`RotateCookies`)

**Evidence:** gemini-webapi **~3922 stars**, default `auto_refresh`, `rotate_1psidts.py`, dozens of GitHub issues about PSIDTS; downstream Gemini-FastAPI #114.

**What works:** POST `https://accounts.google.com/RotateCookies` **with the current jar**, persist **all** `Set-Cookie` updates (`__Secure-1PSIDTS` especially), retry with jitter, cache file mode `0600`. Keep the **Python/Go process** alive so refresh continues.

**What fails:** one-shot copy; rotate that returns no PSIDTS (Google invalidation); using the **same** cookies in an open Chrome tab **and** a bot (issue #6: dual rotation races).

**Safety note:** this is an **undocumented** Google endpoint used by reverse-engineered clients. It is not a supported Google API (see Safety).

### Rank 3 — Harvest, then **close** the browser session that produced the cookies

**Evidence:** Gemini-API README + issue #6 (week–month); yt-dlp extractor wiki (incognito → export → never reopen).

**What works:** dedicated throwaway/private profile, copy cookies, **quit that profile** so Google stops rotating against you.

**What fails for this repo’s design:** the whole product is a **live Chrome bridge**. Closing Chrome stops `onChanged`. This rank is for **headless HTTP clients**, not for “Chrome stays logged in as the source of truth.”

### Rank 4 — Periodic navigation in the **real** profile to trigger Chrome’s own refresh

**Evidence:** Chrome DBSC: missing/expired short-lived cookie → Chrome **pauses the request and refreshes** via the refresh endpoint. A real navigation to a Google property causes Chrome to run that machinery. yt-dlp Cloudflare FAQ: “Refresh your cookies in browser by navigating to the site… If you have not done this within the past 30 minutes…” (Cloudflare, not Gemini).

**UNCONFIRMED** as a documented Gemini-specific interval (e.g. “open gemini.google.com every 30 minutes”). Plausible because DBSC refresh is **request-driven**.

This repo’s extension comment says it **never opens tabs**. That avoids focus disruption but also **does not itself trigger** Google/DBSC refresh; it only **observes** rotations that something else (user, another tab, Chrome bound-session refresh) already caused.

### Rank 5 — Watch `expirationDate` on a JSON file and treat `< 2h` as dying

**Evidence for the metric:** weak / local. Google does not publish a 2h PSIDTS TTL. DBSC example `Max-Age` is **10 minutes**. Gemini-API users report **minutes** when racing the browser.

**Why it fails:** `expirationDate` on a dump is not “is Chrome still signed in.” It is “when this **copy** of the cookie would expire if never replaced.” After rotation, a **new** cookie has a **new** expiry; the file still has the old one unless rewritten.

---

## What actually works vs what fails (this question’s list)

| Approach | Outcome | Why (sourced) |
| --- | --- | --- |
| One-shot export JSON | **Fails** when PSIDTS rotates | RFC 6265 replace; Gemini-API #6; yt-dlp extractors wiki |
| Apply `Set-Cookie` from Gemini/Google responses into the jar | **Works** for HTTP clients that own the jar | `rotate_1psidts.py` + README auto_refresh |
| Keep using live Chrome store (`getAll` / CDP) | **Works** if Chrome is running and the reader is fresh | chrome.cookies; CDP Network.getAllCookies; Playwright persistent context |
| Periodic visit to gemini.google.com in the real profile | **Likely helps Chrome/DBSC**; **UNCONFIRMED** as a timed recipe | DBSC refresh-on-request; no first-party Gemini interval |

---

## What this repo already does vs gap

**Already does (from repo source, not cookies files):**

- MV3 extension: `chrome.cookies.getAll` + `chrome.cookies.onChanged` (debounce 1.5s), allowed names include SID family, PSID, PSIDTS, SIDCC, NID.
- Push to `ws://<host>:9226` and fallback `POST http://<host>:8001/api/sync-cookies`.
- `chrome.alarms` `keepAlive` at `periodInMinutes: 0.4`; WS ping if open.
- Go server writes `cookies/account_*.json`; health uses `__Secure-1PSIDTS`, `__Secure-3PSIDTS`, `SIDCC` `expirationDate`; **2h** → `expiring_soon`.
- Watchdog: broadcast `trigger_sync` to extension; `chrome-manage` refresh when a profile mapping exists.
- Root `.gitignore` and `free-gemini-api/.gitignore` ignore `**/cookies/*.json` / `cookies/*.json`.

**Gaps vs what production unofficial stacks actually do:**

1. **Health is dump-TTL, not live-store-TTL.** Chrome can still have a valid rotated PSIDTS while the file’s old `expirationDate` trips `expiring_soon`, or the opposite if sync missed a rotation.
2. **JSON files are still the worker input.** Live `onChanged` only helps if it **lands** in the file the Go client reads. A missed event = stale workers even with Chrome healthy. Comment in `ProcessAndSaveCookies` already notes `__Secure-1PSID` rotation breaking account IDs.
3. **MV3:** SW 30s idle kill; WS keep-alive only on Chrome 116+ while the socket is up; alarms cannot substitute for Chrome being closed. `onChanged` cannot fire if Chrome is off.
4. **No `RotateCookies` rolling update in the Go HTTP jar** (gemini-webapi’s proven path). The design instead wants Chrome to rotate and the extension to copy. That is Rank 1, but only while Chrome + SW + WS/HTTP are healthy.
5. **Extension never opens Gemini**, so it never **causes** DBSC refresh; it only copies after something else does.
6. **Cookie JSON on disk:** gitignore exists, but this tree currently contains `free-gemini-api/cookies/account_*.json` (names observed in search; files not read). Accidental commit / backup / zip-of-the-folder is a credential leak. gemini-webapi hashes cache filenames and uses mode `0600`; this repo writes ordinary JSON under a well-known path.

---

## Safety (local personal session)

### Own account, localhost, do not commit cookies

- gemini-webapi: cookies are private; cache `chmod 0o600`; hashed filenames so PSID is not in the path.
- yt-dlp FAQ: cookie files cover **all sites** if exported that way; “take care in not letting this text file fall into the wrong hands.”
- Google AI Studio key docs: never check secrets into git; treat keys like passwords.
- This repo gitignores `cookies/*.json` — **correct**. Files still present locally are a **risk** if the folder is copied, zipped, or if ignore rules are bypassed. Do not commit them. Do not open them in tickets.

### Google Terms / unofficial API risk

First-party documents do **not** bless cookie-to-API bridges.

Google Terms of Service (consumer services, including Gemini Apps on the service-specific list): do not **reverse engineer** services to extract trade secrets; do not use **automated means** to access content **in violation of machine-readable instructions** (e.g. robots.txt); do not bypass protective measures.

- https://policies.google.com/terms
- https://policies.google.com/terms/service-specific (Gemini Apps listed under Google ToS + Generative AI Prohibited Use Policy)

Generative AI Prohibited Use Policy: do not compromise security of Google’s services; do not facilitate **circumvention of abuse protections**.

- https://policies.google.com/terms/generative-ai/use-policy

Google APIs Terms (official APIs, not gemini.google.com): **only access an API by the means described in that API’s documentation**; do not reverse engineer undocumented APIs; Google may suspend access.

- https://developers.google.com/terms (Permitted Access; API Prohibitions)
- https://developers.google.com/terms/api-services-user-data-policy (“Do not use undocumented APIs without express permission”)

**UNCONFIRMED in first-party ToS as named outcomes:** “CAPTCHA” and “account lock” specifically for Gemini cookie scraping. Unofficial maintainers **do** report cookie invalidation, rotate failures, and “try another account/IP” (Gemini-API #275, Gemini-FastAPI #114). Treat those as **community operational reports**, not Google’s published enforcement schedule.

### Official alternative

Use the **Gemini API** with an **AI Studio / Cloud API key**, not web cookies.

- https://aistudio.google.com/docs/api-key
- https://aistudio.google.com/docs/get-started
- https://aistudio.google.com/docs/terms (Gemini API Additional Terms of Service)

That path is what Google documents for developers. Cookie bridges remain reverse-engineered access to the **consumer web app**.

---

## Sources

| URL | What it proves |
| --- | --- |
| https://httpwg.org/specs/rfc6265.html | Cookie replace-by-name/domain/path; `Expires`/`Max-Age` are maxima; dumps go stale on `Set-Cookie`. |
| https://policies.google.com/technologies/cookies | SID/HSID 2 years; NID ~6 months; Google does **not** document PSIDTS/SIDCC here. |
| https://chromium.googlesource.com/chromium/src/+/HEAD/net/cookies/ | Chromium cookie store / CookieMonster / SQLite profile persistence / RFC 6265bis inclusion. |
| https://developer.chrome.com/docs/extensions/reference/api/cookies | `getAll`, `onChanged`, overwrite = two notifications, `expirationDate`. |
| https://developer.chrome.com/docs/extensions/develop/concepts/service-workers/lifecycle | 30s idle kill; event revival; Chrome 116 WS keep-alive; Chrome 120 30s alarms. |
| https://developer.chrome.com/docs/extensions/develop/migrate/to-service-workers | Indefinite SW keep-alive not supported for general extensions. |
| https://developer.chrome.com/docs/extensions/reference/api/alarms | Alarm minimums, sleep behavior. |
| https://developer.chrome.com/docs/web-platform/device-bound-session-credentials | Short-lived cookies + hardware-bound refresh; exported cookies cannot prove the device key. |
| https://github.com/ChromeDevTools/devtools-protocol/blob/master/pdl/domains/Network.pdl | `Network.getAllCookies` = live store (deprecated → `Storage.getCookies`). |
| https://github.com/HanaokaYuzu/Gemini-API | ~3922★ unofficial Gemini web client; auto-refresh PSIDTS. |
| https://github.com/HanaokaYuzu/Gemini-API/blob/master/src/gemini_webapi/utils/rotate_1psidts.py | POST RotateCookies; save jar; skip if cache &lt; 60s; 401 → AuthError. |
| https://github.com/HanaokaYuzu/Gemini-API/blob/master/src/gemini_webapi/constants.py | `https://accounts.google.com/RotateCookies`. |
| https://github.com/HanaokaYuzu/Gemini-API/issues/6 | PSIDTS dies in minutes if Gemini tab stays open; close tab / separate account lasts much longer. |
| https://github.com/HanaokaYuzu/Gemini-API/issues/153 | RotateCookies without new PSIDTS; fast expiry. |
| https://github.com/HanaokaYuzu/Gemini-API/issues/275 | Auto-refresh fails; need fresh cookies; cookies are private data. |
| https://github.com/Nativu5/Gemini-FastAPI/issues/114 | Same rotate warning; Google invalidation; manual refresh / less reuse / more accounts. |
| https://github.com/yt-dlp/yt-dlp | ~216676★. |
| https://github.com/yt-dlp/yt-dlp/wiki/Extractors | YouTube rotates cookies on open tabs; export only from a session you then close. |
| https://github.com/yt-dlp/yt-dlp/wiki/FAQ | `--cookies-from-browser` vs cookiefile; cookie file is secret. |
| https://github.com/yt-dlp/yt-dlp/issues/12912 | File already invalidated; live browser cookies still work. |
| https://github.com/yt-dlp/yt-dlp/issues/13013 | Maintainer: cookies rotated in browser; dedicated unused profile/container. |
| https://playwright.dev/docs/api/class-browsertype | Persistent user-data-dir holds cookies; don’t use default Chrome profile. |
| https://pptr.dev/api/puppeteer.launchoptions | `userDataDir` → Chromium profile. |
| https://policies.google.com/terms | No reverse engineering; no automation that violates robots.txt / bypass of protections. |
| https://policies.google.com/terms/generative-ai/use-policy | No circumvention of abuse protections. |
| https://developers.google.com/terms | Official APIs: documented access only. |
| https://developers.google.com/terms/api-services-user-data-policy | No undocumented APIs. |
| https://aistudio.google.com/docs/api-key | Official Gemini API keys; never commit secrets. |
| https://aistudio.google.com/docs/terms | Gemini API Additional Terms. |
| https://chromium.googlesource.com/chromium/src/+/refs/tags/140.0.7335.1/google_apis/gaia/oauth_multilogin_result_unittest.cc | SID/SAPISID/APISID `maxAge` 63070000. |

**Not used as authority:** third-party cookie encyclopedias (Consentaur, Cookiepedia, etc.) except where they pointed at Chromium/Google pages already cited.

---

## UNCONFIRMED (explicit)

- Official Google lifetime or purpose of `__Secure-1PSID`, `__Secure-3PSID`, `__Secure-1PSIDTS`, `__Secure-3PSIDTS`, `SIDCC` on policies.google.com.
- That a **2 hour** `expirationDate` threshold matches Google’s real PSIDTS `Max-Age`.
- A first-party Gemini SOP of “visit gemini.google.com on a timer.”
- First-party ToS language promising CAPTCHA or account lock specifically for unofficial cookie bridges (community reports exist; Google’s published terms speak of abuse, automation, reverse engineering, and suspension of **APIs**).
- A widely used **dongrixinyu** Gemini cookie library equivalent to gemini-webapi.

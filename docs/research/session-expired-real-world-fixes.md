# Session expired: real-world shipped fixes (cookie-based Google/Gemini clients)

**Scope:** persistence of **own Chrome** as the login owner. No cookie values. `docs/research/gemini-chrome-cookie-ttl.md` is the TTL/rotation companion; this note is **what high-volume projects actually shipped** when they hit LoginRedirect / “session expired” / stale Google cookies.

**Date:** 2026-12-19.

**Sample (honest):** this is **not** a census of thousands of issues. Quantities below are GitHub search **cluster sizes** plus **read** issues/PRs/docs. See [Sample size](#sample-size).

---

## Verdict

Unofficial clients almost never fail because SID’s advertised two-year `Expires` elapsed. They fail because Google **replaced** short-lived session cookies (`__Secure-1PSIDTS` and kin) in the **live browser store** while the HTTP client kept a **StaleDump**. The HTML then contains `ServiceLogin` / `login.google.com` instead of `SNlM0e` (**LoginRedirect**). Maintainers and wikis that actually ship code standardized on **read the live store at request time** or **apply `Set-Cookie` into the jar the process owns** — not on re-reading an unchanged dump, and not on treating dump `expirationDate` as “still signed in.”

**What high-star projects actually standardized on** (evidence, not folklore):

1. **LiveJar from the browser cookie DB** (`--cookies-from-browser`, `chrome.cookies.getAll`, optional `browser-cookie3`) — strongest volume: yt-dlp **~216697★**, wiki + maintainer comments.
2. **HTTP-client-owned jar: persist `Set-Cookie` from Google’s rotate/refresh responses** (`accounts.google.com/RotateCookies` in gemini-webapi) — strongest *Gemini-specific* library: HanaokaYuzu/Gemini-API **~3923★**. **This repo forbids that path in Go** because Chrome owns the login.
3. **Retry after a real cookie refresh**, then re-fetch `SNlM0e` — gemini-webapi `start_auto_refresh`; this repo `reloadJarAfterChromePush` on first LoginRedirect.
4. **Do not reload a dump that did not change** — this repo `waitUntilFileNewer`; gemini-webapi cache-vs-live-jar comments (PR #310, issue #361).
5. **Persistent Chromium profile** (`launchPersistentContext(userDataDir)`) as the cookie source of truth — Playwright **~102898★** docs. Isolated `storageState()` is a snapshot (StaleDump class).
6. **`chrome.cookies.onChanged` + `getAll`** — Chrome extension API; this repo’s MV3 worker. Fails when **ChromeSessionOffline**.
7. **DBSC / bound cookies** — Chrome first-party: short-lived cookies refresh only with hardware-backed proof. gemini-webapi README: copied Chromium cookies often die in hours; Firefox extract is their documented workaround.
8. **Official Gemini API / AI Studio keys** — the only Google-documented developer path (`googleapis/python-genai` **~4157★**, `google-gemini/gemini-cli` **~110080★**). Cookie scrape is reverse-engineered consumer-web access.

**Folklore (UNCONFIRMED as a production SOP):** “session expired” as a distinct Google event; a 2h dump TTL meaning logout; visiting gemini.google.com every N minutes as a documented recipe; Go `RotateCookies` while Chrome still rotates the same account.

**Official path:** Gemini API keys. Cookie bridges remain **own-Chrome persistence**, not theft.

---

## This repo’s failure (cite)

`InitSession` treats missing `"SNlM0e"` plus login HTML as LoginRedirect. Attempt 1 waits for a Chrome `getAll` **file mtime** push; attempt 2 still surfaces the old user string `session expired`:

```546:574:free-gemini-api/gemini/client.go
		if strings.Contains(bodyStr, "ServiceLogin") || strings.Contains(bodyStr, "login.google.com") {
			if attempt == 1 {
				if err := c.reloadJarAfterChromePush(5 * time.Second); err != nil {
					return err
				}
				continue
			}
			return fmt.Errorf("session expired: Google redirected to login. Please refresh cookies")
		}
		// ...
func (c *GeminiClient) reloadJarAfterChromePush(timeout time.Duration) error {
	if GetActiveWorkerCount() == 0 {
		return fmt.Errorf("chrome_session_offline: no extension workers")
	}
	// ...
	log.Println("⚠️ LoginRedirect. Waiting for Chrome getAll push, not rereading the dump...")
	BroadcastCookieRefreshNow()
	if !waitUntilFileNewer(c.cookiesFile, prev, timeout) {
		return fmt.Errorf("chrome_session_offline: no cookie push after login redirect")
	}
	return c.loadCookies()
}
```

`BroadcastCookieRefreshNow` skips the 3s watchdog coalesce so LoginRedirect recovery actually reaches the extension (`monitor.go` 47–51). `waitUntilFileNewer` (`monitor.go` 215–224) is **mtime only**: an unchanged StaleDump is not treated as a refresh. No workers → `chrome_session_offline` (`cookie_live_test.go` 77–86). LiveJar vs frozen `RawCookies` is the `cookieHeader` seam (`client.go` 357–372; `cookie_live_test.go` 13–35).

Health still uses dump `expirationDate` of `__Secure-1PSIDTS` / `__Secure-3PSIDTS` / `SIDCC` with a **2h** `expiring_soon` (`monitor.go` 118–153). That metric is **not** LoginRedirect.

---

## Sample size

| Cluster | How counted | Read in full / nearly full | Not read |
| --- | --- | --- | --- |
| HanaokaYuzu/Gemini-API | **3923★**, 54 open issues (2026-12-19). Search `expired cookie` **11** hits; `PSIDTS` **6**. | README; `client.py` auto-refresh excerpt; `rotate_1psidts.py` (cache/hash/chmod — **not** a rotate how-to); issues **#6, #203, #234, #275, #319**; PRs **#273, #310, #361**. | Remaining issues in those searches. |
| dsdanielpark/Bard-API | **5151★**, archived. Search cookie/session **106** hits. | Issue **#191**; PR **#235** (merged). Skimmed titles for #99, #231, #272, #285. | ~96 of 106. |
| acheong08/Bard | **1384★**. Search cookie/expired **19**. | Titles only (#31 SNlM0e compiled, #68 SNlM0e not found). | Bodies. |
| Nativu5/Gemini-FastAPI | **727★**. | Downstream #114 cited in companion TTL note (not re-opened here). | — |
| yt-dlp/yt-dlp | **216697★**, 2738 open issues. Search `cookies-from-browser rotated` **29** (noisy: many unrelated). | Wiki Extractors (export cookies); issues **#12912, #13013**; titles #13964. | Rest of 29. |
| microsoft/playwright | **102898★**. | `launchPersistentContext` / BrowserType docs (partial fetch; persistent user-data-dir language is first-party). | Full API page. |
| Chrome / IETF | n/a | `chrome.cookies` (getAll, onChanged cause enum); DBSC guide; RFC 6265 TOC + storage model cited from companion + this fetch. | RFC body beyond replacement semantics already used. |
| Official Gemini | python-genai **4157★**; gemini-cli **110080★**. | AI Studio API key docs. | — |
| This repo | — | `client.go`, `monitor.go`, `cookie_live_test.go`, `gemini-extension/background.js`. | Cookie JSON files **not opened**. |

**“Thousands of developers”** is true for **yt-dlp live-store vs cookiefile** and for **official API keys**. Unofficial **Gemini web** volume is **thousands of stars / tens of issues**, not yt-dlp scale. Treat “everyone does X” as **UNCONFIRMED** unless the cluster above names it.

---

## Cluster 1 — Live browser cookie store

**Failure:** StaleDump / Netscape export while the same profile’s YouTube/Gemini tab keeps rotating cookies. Looks like LoginRedirect / “sign in to confirm you’re not a bot,” not calendar TTL.

**Shipped SOP:**

- yt-dlp wiki: YouTube **rotates account cookies on open tabs**. Export from a session you then **never reopen**, or use `--cookies-from-browser` against a **dedicated unused** profile/container. Do **not** dump the daily-use profile while it stays open.  
  https://github.com/yt-dlp/yt-dlp/wiki/Extractors#exporting-youtube-cookies  
- Maintainer **bashonly** (#12912): cookiefile already **invalidated**; local IP can still work while the file is useless.  
  https://github.com/yt-dlp/yt-dlp/issues/12912  
- Maintainer **coletdjnz** / **bashonly** (#13013): rotated in the browser; `--cookies-from-browser` on a Firefox container / Chrome profile **you never actually use**.  
  https://github.com/yt-dlp/yt-dlp/issues/13013  
- gemini-webapi README: optional `browser-cookie3` (Firefox supported at README time); skip manual copy if logged in locally.  
  https://github.com/HanaokaYuzu/Gemini-API/blob/master/README.md  
- Bard-API #191 comment: `browser_cookie3.chrome` into `requests.Session` (community SOP; maintainer did not finish a first-party Bard auto-rotate product before archive).  
  https://github.com/dsdanielpark/Bard-API/issues/191  
- browser-cookie3 library: https://github.com/borisbabic/browser_cookie3 (**~1088★**)

**Matches this repo?** **Partial Rank 1.** Extension `getAll` + `onChanged` (`background.js` 206–289) is the live store. CookieWorker still **loads JSON** (`loadCookies`). LiveJar is the tls jar after load (`cookieHeader`). If ChromeSessionOffline, recovery is defined as failed.

---

## Cluster 2 — Apply `Set-Cookie` / RotateCookies (HTTP client owns the jar)

**Failure:** PSIDTS rotated or expired **in the Python jar**; HTML/init missing `SNlM0e`; library error text `SECURE_1PSIDTS could get expired frequently`.

**Shipped (high level only):** gemini-webapi POSTs Google’s **undocumented** `RotateCookies` endpoint with the **current** jar, then **saves** the updated jar (hashed cache filename, mode `0600`). Background `start_auto_refresh` retries on AuthError / missing PSIDTS in the rotate response. README: auto-refresh while the process is alive; dual use with an **open** Chromium Gemini tab races the jar (issue #6).

- https://github.com/HanaokaYuzu/Gemini-API  
- https://github.com/HanaokaYuzu/Gemini-API/blob/master/src/gemini_webapi/utils/rotate_1psidts.py  
- https://github.com/HanaokaYuzu/Gemini-API/issues/6 (close the Gemini tab / separate account: minutes vs week–month)  
- https://github.com/HanaokaYuzu/Gemini-API/issues/203, #234, #275 (rotate 200 but **no new PSIDTS** → session dies)  
- Bard-API **merged** PR #235 “Automatically update rotating cookie” (2023-11-29): same class of jar update for Bard. Project later archived toward Gemini.  
  https://github.com/dsdanielpark/Bard-API/pull/235  

**Does not match this repo by design.** Chrome owns login; Go must **not** call RotateCookies (companion TTL note Rank 2 vs Rank 1). Dual rotation is issue #6.

**Safety:** undocumented Google endpoint; not a supported API. Do not implement rotate steps here.

---

## Cluster 3 — Retry after cookie refresh

**Failure:** transient LoginRedirect or network blip while cookies are mid-rotate.

**Shipped:**

- gemini-webapi: jittered refresh loop (min 60s); retry next interval if rotate omits PSIDTS (`client.py` `start_auto_refresh`). PR **#361** (merged): retries on startup/network; stop assuming `__Secure-1PSID` immutable (cache path keyed on PSID drifted).  
  https://github.com/HanaokaYuzu/Gemini-API/pull/361  
- This repo: `executeWithRetry` resets `IsInitialized` and calls `InitSession` again (`client.go` 584–603). First LoginRedirect: `BroadcastCookieRefreshNow` + wait for **newer file**.

**Matches this repo** if the extension actually writes a newer dump. If mtime does not change, retrying `loadCookies` would re-apply StaleDump — the wait is the guard.

Issue #275 closed as “Fixed in #273”; **#273 is a writable cache directory on Lambda**, not a rotate-protocol fix. Treat that close comment as **mis-attribution** unless another commit is cited.

---

## Cluster 4 — Do not reload a dump that did not change

**Failure:** cache-first path **clobbers** a fresher live/base jar (PR #310 review: live browser still signed in; library init `UNAUTHENTICATED` because cache preferred `__Secure-1PSID`/`TS` over full jar including `SIDCC`). Issue #361: PSID change made the **wrong cache file** the source of truth.

**Shipped:** gemini-webapi reviewers argued: if `base_cookies` is a **full** jar, skip cache-first. PR #361: protect valid cookies from mistaken removal; do not assume PSID identity is frozen.

**Matches this repo:** `waitUntilFileNewer` refuses to `loadCookies` without mtime advance. `getAccountIDFromCookies` prefers **SID** so PSID rotation does not mint a new `account_*.json` (`monitor.go` 227–229; `cookie_live_test.go` 38–53). Health-from-dump still can lie (companion note).

---

## Cluster 5 — Persistent Playwright / Chrome profile

**Failure:** `storageState()` / one-shot export is a snapshot; next Google `Set-Cookie` in a **different** profile is invisible.

**Shipped docs:** `launchPersistentContext(userDataDir)` stores cookies and local storage in that directory across launches. Isolated contexts are not that. Playwright warns against pointing `userDataDir` at the **default** installed Chrome profile (remote-debugging policy). `connectOverCDP` attaches to a **running** browser’s live store.

- https://playwright.dev/docs/api/class-browsertype#browser-type-launch-persistent-context  
- https://developer.chrome.com/blog/remote-debugging-port  

**Matches this repo** as architecture: **own Chrome profile stays logged in**; extension copies LiveJar. It is not a Playwright automation loop.

---

## Cluster 6 — `chrome.cookies.onChanged` + `getAll`

**Failure:** CookieWorker’s dump lags Chrome CookieMonster. Overwrite is **two events** (`cause: "overwrite"` remove, then set). Session cookies omit `expirationDate`.

**Shipped API:** https://developer.chrome.com/docs/extensions/reference/api/cookies (`getAll`, `onChanged`, `OnChangedCause`).

**This repo:** `onChanged` debounce then `performSync` → WS `cookies_payload` or HTTP `/api/sync-cookies` (`background.js` 242–289). `trigger_sync` from Go (`monitor.go` 42–72) forces `getAll` without opening tabs.

**Gap:** MV3 worker idle kill (companion TTL note). ChromeSessionOffline = no WS clients **or** no mtime after trigger. `onChanged` cannot fire if Chrome is closed.

---

## Cluster 7 — DBSC / bound cookies

**Failure:** copied Chromium short-lived cookies **cannot complete hardware-bound refresh**. Looks like “cookies expired in a few hours” while the **same Chrome profile** still works.

**First-party:** Device Bound Session Credentials — short-lived cookies; Chrome pauses the request and refreshes after proving the device key. Example `Max-Age=600` is a **generic `auth_cookie`**, not a published Google Account PSIDTS TTL. Fallback if TPM/refresh fails.

- https://developer.chrome.com/docs/web-platform/device-bound-session-credentials  

**Library SOP:** gemini-webapi README: Chromium DBSC → cookies valid only hours and **cannot be renewed** out of process; **use Firefox to extract**. PR #310 discussion (2026-04): Chrome-based browsers’ new bound sessions; Firefox cookies as workaround; full DBSC client **out of scope**.

**Matches this repo** if Chrome **itself** does DBSC refresh and the extension copies **after** `onChanged`. Go cannot prove the TPM key. Rank 1 only while Chrome is running.

---

## Cluster 8 — Official API keys (not scrape)

**Failure class:** all of the above, plus ToS/automation risk on gemini.google.com.

**Shipped:** Google AI Studio / Gemini API keys.  
https://aistudio.google.com/docs/api-key  

**Does not replace this product’s unofficial Chrome scrape**, but it is what **google-gemini/gemini-cli**-scale developers actually use. Cookie persistence research here is **own Chrome**, not account theft.

---

## RFC 6265 (why dumps lie)

Replacement: same name + domain + path → old cookie **evicted**. `Expires`/`Max-Age` are maxima, not a promise the value stays. User agents may evict early.

- https://httpwg.org/specs/rfc6265.html (sections 4.1.2, 5.3)

That is LoginRedirect-with-Chrome-still-signed-in: StaleDump, not SID TTL.

---

## What is standardized vs folklore

| Claim | Status |
| --- | --- |
| Prefer live browser store over a frozen cookiefile | **Standardized** at yt-dlp scale; unofficial Gemini README + #6 agree on “don’t race an open Chromium tab.” |
| HTTP clients that **own** the jar should persist rotate `Set-Cookie` | **Standardized** in gemini-webapi (~3.9k★) and Bard-API PR #235. **Forbidden in this Go CookieWorker.** |
| Retry init after a **real** refresh; don’t reread unchanged dump | **Shipped here** + gemini-webapi cache-fidelity PRs. |
| Persistent profile / CDP / `getAll` = LiveJar | **Standardized** Playwright + Chrome extension APIs. |
| DBSC makes **exported** Chromium cookies short-lived | **Documented** Chrome + gemini-webapi README. |
| “Session expired” is a Google 401/event | **Folklore.** This repo’s string is LoginRedirect. HTTP 401 is a different signal. |
| 2h dump TTL = logout | **UNCONFIRMED.** Health heuristic only. |
| Visit gemini.google.com every N minutes | **UNCONFIRMED** as a first-party or high-star SOP. DBSC refresh is **request-driven** in Chrome; this extension **never opens tabs**. |
| Thousands of Gemini-scrape developers all use RotateCookies | **UNCONFIRMED.** Thousands of **yt-dlp** users use live-store/export-then-close. Gemini webapi is thousands of **stars**, not proven unique-user counts. |

---

## Mapping to this repo’s language

| External symptom | Domain term | Recovery that shipped elsewhere | This CookieWorker |
| --- | --- | --- | --- |
| HTML login, no `SNlM0e` | LoginRedirect | Live store or jar rotate + retry | `reloadJarAfterChromePush`; else `session expired` string |
| JSON older than Chrome | StaleDump | Don’t send dump; `--cookies-from-browser` / `getAll` | Wait for mtime; `cookieHeader` prefers jar |
| No SW / no file update | ChromeSessionOffline | N/A (those stacks aren’t MV3 bridges) | `chrome_session_offline` |
| Guest / no cookies | Guest | gemini-webapi Guest mode (PR #310) | `NewClient("guest")`, `loadCookies` empty |
| Real Google logout | (rare vs dump) | Fresh login in **own** browser | Same; not dump TTL |

---

## Sources

| URL | What it proves |
| --- | --- |
| https://httpwg.org/specs/rfc6265.html | Cookie replace; expiry is a ceiling. |
| https://developer.chrome.com/docs/extensions/reference/api/cookies | `getAll`, `onChanged`, overwrite causes. |
| https://developer.chrome.com/docs/web-platform/device-bound-session-credentials | Short-lived cookies + hardware refresh; example Max-Age 600s. |
| https://github.com/HanaokaYuzu/Gemini-API | ~3923★; auto_refresh; Firefox vs Chromium DBSC. |
| https://github.com/HanaokaYuzu/Gemini-API/issues/6 | Dual browser+jar; close tab lasts longer. |
| https://github.com/HanaokaYuzu/Gemini-API/issues/203 #234 #275 #319 | Rotate without new PSIDTS; UNAUTHENTICATED; 1–2h user reports. |
| https://github.com/HanaokaYuzu/Gemini-API/pull/273 | Writable cookie cache path (not rotate protocol). |
| https://github.com/HanaokaYuzu/Gemini-API/pull/310 | Guest, warmup, cache vs full jar review. |
| https://github.com/HanaokaYuzu/Gemini-API/pull/361 | Retry + PSID drift / don’t clobber good cookies. |
| https://github.com/dsdanielpark/Bard-API/issues/191 | browser_cookie3 live Chrome read (community). |
| https://github.com/dsdanielpark/Bard-API/pull/235 | Merged rotating-cookie update for Bard. |
| https://github.com/yt-dlp/yt-dlp/wiki/Extractors | Open-tab rotation; export-then-close. |
| https://github.com/yt-dlp/yt-dlp/issues/12912 | File invalidated; live browser extract works. |
| https://github.com/yt-dlp/yt-dlp/issues/13013 | Dedicated unused profile/container. |
| https://playwright.dev/docs/api/class-browsertype | Persistent userDataDir / CDP. |
| https://aistudio.google.com/docs/api-key | Official keys. |
| This tree: `free-gemini-api/gemini/client.go`, `monitor.go`, `cookie_live_test.go`, `gemini-extension/background.js` | LoginRedirect recovery vs StaleDump. |

Companion (do not duplicate as authority for TTL tables): `docs/research/gemini-chrome-cookie-ttl.md`.

---

## UNCONFIRMED (explicit)

- Official Google lifetime of `__Secure-1PSIDTS` / `SIDCC` or a 2h product TTL.
- Unique-developer counts (“thousands”) for **gemini-webapi** vs star count.
- That Bard-API #191 `browser_cookie3` snippet was ever merged as default Bard behavior (PR #235 is the merged rotate path; project archived).
- First-party SOP “open Gemini on a timer.”
- That issue #275 was actually fixed by PR #273 (cache path), not by rotate reliability.
- Firefox-extract as a **Google**-blessed DBSC escape (library workaround only).
- CAPTCHA / account lock schedule for unofficial cookie clients (community 429/invalidation reports exist; not a published Gemini scrape SLA).

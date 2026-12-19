# AI Platform Purchasing Structures & Payment Setups for Software Developers in Cambodia

**Research Date:** 2026-12-12  
**Scope:** Payment rails, country availability, common purchasing structures, regional/student options, FX/fee mechanics, and tax/ToS considerations for software developers in Cambodia buying AI platforms (OpenAI/ChatGPT, Anthropic/Claude, Google Gemini/AI Studio, Cursor, GitHub Copilot, Windsurf, and OpenRouter).

---

## Executive Summary

1. **Major AI platforms officially support Cambodia.** OpenAI (ChatGPT & API), Anthropic (Claude.ai, Claude Code, & API), Google (Gemini consumer plans, Gemini API, & Google AI Studio), Cursor, GitHub Copilot, Windsurf, and OpenRouter are all accessible from Cambodia without VPNs or region workarounds.
2. **KHQR / Bakong does not work directly for global AI SaaS.** While Cambodia's National Bank of Cambodia (NBC) **Bakong / KHQR** system handles domestic payments and bilateral ASEAN/Asian QR links (Thailand, Malaysia, Vietnam, Laos, Singapore, China/Alipay+, Japan, India, South Korea), international AI platforms bill via **Stripe** or global card networks (Visa/Mastercard) and **Apple App Store / Google Play**.
3. **USD-denominated virtual & debit cards are the primary payment rail.** Because Cambodia operates a heavily dollarized dual-currency economy, local banks (ABA Bank, ACLEDA Bank, Wing Bank) issue **USD-linked Visa and Mastercard virtual/debit cards** directly inside mobile banking apps. Developers avoid FX conversion losses on USD-billed AI subscriptions, though bank/card fee structures vary (e.g., ABA's first 3 virtual cards are free with no annual fee; Wing charges a 1% cross-border fee and $0.50/mo unless waived).
4. **Mobile carrier billing (Smart) provides a cardless fallback for chat apps.** Both the **Apple App Store (Cambodia)** and **Google Play Store (Cambodia)** support **Smart** mobile phone billing (SmartPay), allowing developers without a bank card to subscribe to mobile-billed AI apps (ChatGPT, Claude, Google One/Gemini), subject to app-store tax-inclusive pricing.
5. **Four dominant purchasing patterns:**
   - **Free Tier + Pay-As-You-Go (PAYG) / Aggregators** (Google AI Studio free tier, OpenRouter `:free` models or PAYG credits, GitHub Copilot Free) for cost-sensitive or API-centric workflows.
   - **Single $10–$20/mo IDE Subscription** (GitHub Copilot Pro at $10/mo, Cursor Pro at $20/mo, Windsurf Pro at $20/mo) prioritized over standalone chat subscriptions for daily coding.
   - **Entry-Tier Chat Subscriptions** (Google AI Plus at $4.99/mo, ChatGPT Go at $8/mo) or **Standard $20/mo Chat Tiers** (ChatGPT Plus $20/mo, Claude Pro $20/mo, Google AI Pro $19.99/mo).
   - **Student & Informal Sharing:** Verified students use **GitHub Education** (free Copilot Pro) and Google student offers; informal account sharing or third-party resellers exist in the market but carry severe **ToS ban, credit-forfeiture, and security risks**.

---

## 1. Payment Rails in Cambodia

### 1.1 Why KHQR / Bakong Does Not Work Directly for International AI SaaS
* **What Bakong / KHQR covers:** Managed by the **National Bank of Cambodia (NBC)**, KHQR is an EMV-compliant national QR standard for domestic retail payments and bilateral/multilateral cross-border QR interconnectivity with regional partners—specifically **Thailand, Malaysia, Vietnam, Laos, Singapore**, plus partner frameworks with **China (Alipay+ / Ant International), Japan (JPQR), India, and South Korea**.
* **Why global AI platforms don't accept it:** International developer platforms (OpenAI, Anthropic, Cursor, GitHub, Windsurf, OpenRouter) rely on global payment processors like **Stripe** (accepting Visa, Mastercard, American Express, and select wallets like Apple Pay/Google Pay/Alipay) rather than national ASEAN QR switches. Consequently, developers cannot scan a KHQR code to pay for ChatGPT, Cursor, or API credits directly.

**Sources:**
- National Bank of Cambodia (NBC) — Bakong & KHQR Cross-Border Payments: [nbc.gov.kh](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQGTHD37eeQ5wrQghr65bWc-DiphdawVo4ZfZB214TyjQy8JUVxXrMluWfI-diUuJma4EF-wJK5XsDy4SKB2aPK7YQV4Omq9uz60qir9M4KyIFWZzvowkdVKA_Pgsc0w4XnP-PKS7-J-9ZeC3rFnq1BGmq_gTY3DT3YtdkmDBvILkZbIrQ==), [nbc.gov.kh (KHQR)](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQFvXRaaxLVUeiMY-Ar_v0trSwynDKA9pVJpseFmNYEkFQYV9aii3-MyyWjlqcu37amUQ4autX6Mi5fBdaKdUbAbosk1YOXFuAggzixEXHf5jvl7)

### 1.2 USD Virtual & Debit Cards (Visa / Mastercard)
Because Cambodian commercial banks maintain USD-denominated checking/savings accounts, developers can generate international **Visa** or **Mastercard** virtual debit cards in minutes via mobile banking apps—the standard setup for Stripe-backed AI checkouts:

| Bank | Card Options | Currency | Issuance / Monthly / Annual Fees | Key Limits & International/FX Notes |
| :--- | :--- | :--- | :--- | :--- |
| **ABA Bank (Virtual)** | Visa, Mastercard, UnionPay | USD | **Free** for first 3 active virtual cards (no issuance/annual fee); **$3** issuance fee for 4th & 5th cards | Valid 2 years; up to 5 active virtual cards; 3D-Secure; custom daily purchase limits; works on any global Visa/Mastercard site |
| **ABA Bank (Physical Debit)** | Visa Classic Debit, Mastercard Standard Debit | USD | **Free** 1st year; **$5/year** from 2nd year onward; issuance/renewal free | **2%** currency conversion fee on non-USD purchases (except KHR) |
| **ACLEDA Bank (Virtual)** | Visa, Mastercard, JCB, UnionPay | USD / KHR | **Free** virtual card generation in ACLEDA Super App | Supports local and international online payments; eligible virtual Visa cards can be added to **Google Wallet / Google Pay** |
| **Wing Bank (Virtual)** | Visa Virtual, Mastercard Virtual | USD | **Free** for 1st–3rd cards; **$1** each for 4th–10th; **$0.50/month** fee *(often waived via promo on 1st card)* | **$5** minimum balance; up to **$5,000/day** (99 txns/day); **1% cross-border fee** on foreign merchants; **2.5%** non-USD fee; **$0.40** insufficient-balance decline fee |

**Sources:**
- ABA Bank Mobile Virtual Card guidelines: [ababank.com](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQG1qCV8X2SNq65KpEG3LrO7dajpijsW8_bCO0S6RjbkVU36ytkfyGUryZElDcJAivwp5EdVrqYAIQpYm6pQcKsXDcEout2WCBnh97Y7h6F3aD6PpiQCC3NWmetXvnwwaPYOD78FRTd6_ylkm4k6k_CiRMTA2vr7), [ababank.com (3D-Secure)](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQG2Yxc2k6v8Fo0XB_AZ3ltRoFbHKrlUqK45ITxhuovj9hgskzok5lIZORfmLetCS26qta7CIUdCPLH8wqRCjZzcNsOUmGSvLsKirBf5cwbrbxbaD-vJtrtDaTW8O6I=)
- ABA Bank Physical Debit Card fees: [ababank.com](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQEraOSTCIuUNZhVCsNhROeHEb4gjjsPZNrmQe_OGRkUdcMLL4lqOFd4OqLfoyHt6-WgsEDbwHTDiKgbryFJxJXnQuLVHN2Hk5HseE8GOrIIjWkjnKsabEL6K9p6mLzVFTflusqIzzo-nyjltLvmPvuTvJMzOjAKj7LNNxnw52iMdnBPdGvbjftyspgDcRgz32-144hIVQ==)
- ACLEDA Virtual Card & Google Pay support: [youtube.com (ACLEDA)](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQHnWH0cWaskr7ZVO8a0wGvElaMTeA3_6tQkwgDDuA2JIqYIOfQlGFQzzR_RmMGMhpEHp-oaXDkRmoNnfTC0FZ9uJ4Ps8p75NNgchTlZctT1SgAd7pgw6ASmMQ40DMkj8dI=), [visa.com.kh](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQFydQ5ENIaNjylINStzO7t8Bp5Rd6LMA2JSdZjkHArpkYzgg8JbYEyMBm7NsrQXbxB6cw2-A7CAz3z1E4ys7ApeduvMaLcAWZoTATPhqvd4JqMimcpqjMCoi7-ZR4OmSIDGvkPVOzLVg05DblM0E1mJSZ0POBFM6OA5Drbc783UNdujbblCcnuyaf3zNc_jYSv91SGEB56BXA2xnLhlOV0pHw4btmThQvajACLn4ujxYlE4Fi_wyMkAYz4rcT74Hx8HAFBxcL2z-M19sxwxV2gHpolzzglj98rPeafXljCIpZZw8QLPTPUyHr5QvDIKnyFOFGlfMueHEYmoCGqYxVlr00iBqJ4Kute3-sakpGSiVF7P)
- Wing Bank Visa & Mastercard Virtual Card fees: [wingbank.com.kh (Visa)](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQGirPzw0NouEuKkIktzzaXIxaCupTHTLoyx46T4OYGE25GcopxvcyT9j2uq3hGoqJA2HGee8jKp62mu4DTceM-_Ubd0H8UYmQpmWXiPV5Uzw5EYLXMEosBE1Y8-uHViFeN_OZsOxYt10iVjHNf8GssYcbx2ZeoaWQ==), [wingbank.com.kh (Mastercard)](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQGDCszlOKio0jJHhAgPSmlvTGjlTYtBYwjOe0ERaZ9wfAo8z9mWoWgn0SdyR_sj4fjDZRbPjkNW2lyhvkEzEzWsytTpEP_41ooHRC7X2YIEFlBzX3p8Qzdilwc5mj0U814HMIYKucqmGOLdnzygrRalRqhoZY4kjw==)

### 1.3 Apple App Store & Google Play Store (Cambodia Billing)
For developers who do not hold a bank card (e.g., students or junior devs) or prefer centralized mobile billing, both app stores support Cambodia accounts:
* **Apple App Store (Cambodia):** Accepts international credit/debit cards and **mobile phone billing via SmartPay (Smart Axiata)**.
* **Google Play Store (Cambodia):** Accepts international credit/debit cards (Visa, Mastercard, American Express) and **mobile phone billing via Smart** (requires purchasing inside the Google Play app; on dual-SIM phones, the Smart SIM must be in slot 1 with slot 2 empty).
* **Limitation:** App-store billing only covers consumer mobile apps (ChatGPT, Claude, Google One/Gemini). IDE subscriptions (Cursor, GitHub Copilot, Windsurf) and developer APIs (OpenAI API, Anthropic Console, OpenRouter) require direct web checkout via card (or USDC on OpenRouter).

**Sources:**
- Apple Support — Payment methods for Apple Account (Cambodia): [apple.com](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQGJ4bRGYsOCGfQ9qSJK2d0FRqScSvEQRxhX8Q-hz5CF7kVvaDIJdaS1Jp1G_t6THTy3buekinJ-heURSV61q_5pH-LhI0cKj4sRRBYAjM6-LxLYNiG1ULiDWGHj)
- Google Play Help — Accepted payment methods (Cambodia): [google.com](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQFNK0ThzEGKMQH4FYdzt5b4D1TKT5igLv0qcAtsn7BSc6V5ppiggLUGBWrfbeQ4O7fXsiDJR7C999FvXMhxuQgQLpkKUT8moJBDAP8_PRFun5ARi5S9PmkVNHJoV6nR28tSmCBxkjLRTRsUaDz_9DyJRWyiwz6U_4TNGKeOGtiGJcJpWxiA3IQqfSACEP8=), [google.com (Carrier Billing)](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQE1aRLWf2DNYp05AxqeRqVTbKePtIwQGlm4cq9lRwdXi0E8myi8uuXlXBgFDD69ecTcLOSmRBtAX8ZGzD2m0knxV0BHejhw-FcuTlgSkokE8ggTXe7issAYblxrenW6Atbl5cBxf-9nTE2em5nEHjuWp1zhanEs5pXR4GxuhudRAfuSjlPvHJ9yPhKNwbp5tnZF)

---

## 2. AI Platform Availability & Pricing Matrix (Cambodia)

| Platform | Cambodia Officially Supported? | Free Tier | Key Paid Tiers (USD) | Billing / Payment Rails |
| :--- | :--- | :--- | :--- | :--- |
| **OpenAI (ChatGPT & API)** | **Yes** | ChatGPT Free | **ChatGPT Go ($8/mo)**; **Plus ($20/mo)**; API PAYG | Web (Stripe: Visa/Mastercard) or Apple App Store / Google Play |
| **Anthropic (Claude & API)** | **Yes** | Claude Free | **Claude Pro ($20/mo**, $17/mo annual); API PAYG | Web (Stripe: Visa/Mastercard) or Apple App Store / Google Play |
| **Google Gemini / AI Studio** | **Yes** | Gemini Free; **AI Studio Free Tier** | **Google AI Plus ($4.99/mo)**; **Google AI Pro ($19.99/mo)**; Cloud PAYG | Google One / Play / Apple App Store; Google Cloud Billing for paid API |
| **Cursor** | **Yes** | Hobby ($0/mo) | **Pro ($20/mo**, ~$16/mo annual); Pro+/Super ($60–$100/mo); Ultra ($200/mo); Teams ($40+/user/mo) | Stripe (Visa/Mastercard; Alipay in select regions; invoice/wire for Enterprise) |
| **GitHub Copilot** | **Yes** | Copilot Free ($0/mo, capped) | **Copilot Pro ($10/mo)** — **Free for verified students** | GitHub Billing (credit/debit card, PayPal) |
| **Windsurf** | **Yes** | Free ($0/mo) | **Pro ($20/mo)**; Teams ($80/mo base + $40/seat); Max ($200/mo) | Stripe (Visa, Mastercard, Amex, Apple Pay, Google Pay, Link) |
| **OpenRouter** | **Yes** | `:free` models (20 RPM, 50 RPD; 1,000 RPD after $10+ top-up) | Pay-as-you-go at raw provider list price | Stripe cards (**5.5% fee**, ~$0.80 min); **USDC crypto (5% fee)**; Alipay |

**Sources:**
- OpenAI Supported Countries & Pricing: [help.openai.com](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQHB0Vfy5JVkuoCRl90iNTqN6WqcXg5dI690zbtRRZIDZu3FzJcj2pQCjzAwvPLnpsctVxen7VPQVuysahegyPF0RvfCop5fWQlInGL6R0g_TX5ZiEDcKq1x0gYtuWr8aXUcrUVrc-EVTmLFJT-pQrHxOForr-pgriZyjkMU8a3eIlzeO6SeAlSdAnbsLQqUWYZc6FDqbJL4CgQAfw==), [openai.com (ChatGPT Go/Plus)](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQGoGsaTAEZPaGV_pDKDJbX-D4tJtqh8ovPb8qscIdug3vHWSYwYa3tx0WIl2XAcrK4juqfirtl1EEBBebPUq2RDMjReEZioEcncdPTRSItXQJJiPdjFDZRfIu33JGL7kXwiNGrz7xta4Vdx8scmVxdNU4OcNTA=)
- Anthropic Supported Regions & Pricing: [anthropic.com](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQG4tMHLbugwekX65T5BPc1w82pxSymwlGWVeBrvjL4tKHdtU67Vyy6sWYXcavv-4nRRFNk-0-66jb02zsSGBXCfuAJ7aM68nM6KoU3P4Jxts5Wx9Y3TuONejOBV0NXnClJWb66V86c=)
- Google Gemini API Regions & Google AI Plans: [ai.google.dev](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQEueBOnyHp0o0tOibTMNw2j1MXZ8gSma9LYZdNRIHv1TdyvHkNH_tg-MlEQw-T2hCJAPon-sG-JYku-dcRpqc3B_SPA00sqy2u4oznDShNW33tvlxNWs_wrUvYpQvi8fzScvF5cX7wXxg==), [gemini.google](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQHM5ErCDgnSSwccZZ7x__iiHPWuBbScOzLVRpifbKRd9r_6M-a8hviOQ40S5O7-fVh5y_2JxRgoGJvbmC5QZ64Juk1ZtJGX7WSWcDUrgEZHsmHnobMWHhlfAQ==)
- Cursor Pricing & Payment: [dev.to / Cursor tiers](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQFW29jjJ5RbmMTfC7bysaBTcP5BYvc0ZL0O_0LtV0FxCX6aqVXERnRwxpTPNIJt_xaNJZPpgoZuIXHAdau_Gg7GtINS1G3ZFKEwl9mbZeKqBEtCuctJ1y8Jc9qYxZ4RWDRpWrG3pDn60oneKL41rlBW1PQvYqdha7Ff1nChApJLz5IAq8_stgFneud0U4ezwAFvmJhdS9Ga3jfHu9BUIMOCmIGVzw==), [solcard.cc (Stripe)](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQE6X6kXAV5kf-J0eG7MbgZEGBuQEguyqh3VX5pSetM-9MX6AYXV1Bkkd1kfUvXroIFgUEQfXLTJ-UinaeKnQMXrW5cs-SPd4tgXi25-bAGvSVGH2AcaU084_Dx82W43ibqrcm2alNFl_g==)
- GitHub Copilot Pricing & Education: [github.com (Education)](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQFBZSA9SCg4EfM8jGYn_eZHe6INgN_Zm46Uv5UDYuEp4PITLsFM3ZEnhVrN6HyeODybJkVVgnpexWSzGbfBs3Mh2ktDyTUnSZpGNFyuznn86eu0aEfQWsjXCrmCr6NqJlY7MTqSHrWZX5QC6HDhvOayr1natNfxRkQkw1NMzTXR_M0slz_hHzGuP9udSll_VTX3), [github.com (Pro)](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQEbf_iGMtADgzr2EWq5slcIgg1ht-lo6uVKCIX2ZGd7axpQl3dm9JH6Lak1J71hH4-JOp9eFp69VOcN8hlbM3qG3D2t2ZA0LPjGZN6JOA22jthSZuLhYCI2zshmY4V6)
- Windsurf Pricing & Payment: [emergent.sh](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQFIozaBwfpcKUMBK6e2fP1n5qrZglmjqfAWLnr9o0V-Z-IyVjbVqYqRB1xP0oFjWxoFa9baoEf2zpE0Y8OHlS2A-_I2FKGTUXR-CkR4px7-0x1mXPh1m5Ivxim1RLi9hL8=), [devin.ai](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQEi8RqnWcBFSQA9Vpmc6URz9IOW6XTCoMHEyIvNbElmwqz9r2XK0zIwDcUa3VzpUEmTMOC9eHhM-mMmMAC1oQkxDIrj3ItcHIEBIMgj_q8CQa0oxXmYGFNCag9Nu_jYxMsaug==)
- OpenRouter Pricing, Fees & Free Models: [openrouter.ai (Billing)](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQHK9oXb-zzILgAChi3MbvdzEn_a5ipUW37-RoiKBm6ozwrwRCusScXXbiCChwOvAs7pWXE9LJcxb8sTqv972rRNijhabi97enKjRQw2NgdzDWX0rw==), [openrouter.ai (Free Models)](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQEeCGnnmkW5M5pPf6H-9xsk76wv0O09I0IX9_1Z8nkRnF4do29Edj2YuDqY21f-1a4PM9K5pS0lNhlaXryG9Gh8dESW6h23eq1pKDd4ovLGGzXW_nZBtGaBLSJqQRe-nWn4gw==)

---

## 3. Most Common Purchasing Structures & Developer Setups

### 3.1 Free Tier + Pay-As-You-Go (PAYG) API / Multi-Model Aggregators vs. $20/mo Subscriptions
* **Zero-Cost / Low-Cost API Stack:** Developers building prototypes, side projects, or trying to keep monthly fixed costs near $0 commonly combine:
  1. **Google AI Studio Free Tier ($0):** Requires no credit card; provides API keys for Gemini Flash and select lightweight models under RPM/RPD rate limits (note: Google may use free-tier prompts/outputs for product improvement and human review).
  2. **OpenRouter PAYG or `:free` models:** Developers top up a small prepaid balance (e.g., $5–$10 via ABA/Wing virtual card, paying a **5.5% platform fee**, or **5%** via USDC) to access Claude, GPT, and Gemini via one API key without committing to multiple $20/mo subscriptions. Funding at least **$10** also raises OpenRouter's `:free` model cap from **50 requests/day to 1,000 requests/day**.
  3. **Direct OpenAI / Anthropic API:** Used for production apps or CLI coding agents when developers want predictable token-based billing without monthly seat overhead.
* **When $20/mo Flat-Rate Wins:** Heavy daily coding or chat users find flat-rate subscriptions (Claude Pro, ChatGPT Plus, Cursor Pro) far cheaper than raw API token billing, which can easily exceed $20/month under agentic coding loops.

### 3.2 Single All-in-One IDE Subscription vs. Chat Subscription
* **IDE-First Setup ($10–$20/mo):** Full-time software engineers in Cambodia frequently prioritize a single coding-IDE subscription—**GitHub Copilot Pro ($10/mo)**, **Cursor Pro ($20/mo)**, or **Windsurf Pro ($20/mo)**—because these bundle autocomplete, codebase-wide agent edits, and multi-model access (Claude, GPT, Gemini) inside the editor, paired with free-tier web chat for general queries.
* **Chat-First or Entry-Tier Setup ($4.99–$20/mo):** Developers who prefer web/mobile chat or want lower entry pricing use **Google AI Plus ($4.99/mo, 400 GB storage)** or **ChatGPT Go ($8/mo)**, or step up to **ChatGPT Plus ($20/mo)** / **Claude Pro ($20/mo)** / **Google AI Pro ($19.99/mo)**.

### 3.3 Account Sharing, Team Seats, and Local Resellers (Risks)
* **Informal Sharing & Resellers:** To split $20/mo costs (or buy "cheap shared accounts" sold on local social media/Telegram), some users share logins or buy access from third-party resellers.
* **Primary-Source Policy & Risks:**
  * **OpenAI Terms of Use & Account Sharing Policy** explicitly state: *"You may not share your account credentials or make your account available to anyone else"* and business agreements prohibit reselling or leasing account access or API keys. Violations risk **immediate suspension/termination and forfeiture of remaining credits/balances**.
  * **Anthropic Consumer Terms of Service & Usage Policy** similarly prohibit sharing login credentials/API keys or reselling consumer access, reserving the right to terminate offending accounts.
  * **Security Risk:** Shared/resold accounts expose chat history, proprietary source code, and linked payment/API credentials to strangers.
* **Legitimate Multi-User Option:** Agencies and software houses in Cambodia use official **Team / Business seats** (e.g., Cursor Teams, Windsurf Teams, Claude for Work, ChatGPT Team) paid on a corporate USD Visa/Mastercard.

**Sources:**
- OpenAI Terms of Use & Account Sharing Policy: [openai.com (Terms)](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQGPYgZv_m1nCKSQcBNs5HUH0huKI1Otufe-jqDN6M1XBJQI9CdiquKmX1gEIIcFLIXPv1-e8I9Efb7gM9BIZc5MlTyRjdNMHtusBwnc_-ac-dkMh5S_Xn84KuOFdF_Z-zU6SK0=), [openai.com (Account Sharing)](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQF3iUcAP52ZYA57pfxex4w2EM1A3i8u9Gsn9rD92g-AA8lt64wWvESD4RV5dZ6Z8tilBhDj2gWpsaJOB8n-JIOSZmhT_WZE2vcPBHS0wNQkORYNfEQDSJMY1a2MxY9BdbUCZAGpJ1Mx_E7Rxzc46Xqio-1SAQfgn0I2LtdfyKn8Hg==)
- Anthropic Consumer Terms & Usage Policy: [anthropic.com](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQH3SrDThkpDO9QXkxT87F_AnSsmf0yQOA-XpobwjI08kvXBnKa2c0btY8DDW2ubbtaMPgZb901JhYAOpFu3KJS2BdeEVknBHJDkK0jQobHN8akq3d6M)

### 3.4 Student Promos & Regional / Lower-Cost Tiers
* **GitHub Education (Free Copilot Pro):** Cambodian university students with a valid school email, student ID, or enrollment proof can verify via `https://github.com/settings/education/benefits` to get **GitHub Copilot Pro free ($0/mo)** (re-evaluated monthly).
* **Entry-Level Regional / Global Tiers:** While flagship Pro tiers remain $20/mo globally, **Google AI Plus ($4.99/mo)** and **ChatGPT Go ($8/mo)** provide official sub-$10/mo entry points available in Cambodia. (See [gemini-subscription-pricing.md](file:///c:/Users/vitou/Downloads/free-gemini-api-main/free-gemini-api-main/docs/research/gemini-subscription-pricing.md) for Google's student 12-month free offer details.)

---

## 4. Cambodia Macro, FX, and Tax / Fee Notes

### 4.1 USD Dual-Currency Economy (No FX Conversion Loss)
* Cambodia is one of the most heavily dollarized economies in Asia (documented by the **IMF** and **NBC**). Urban/formal salaries, bank deposits, and commercial bank cards are routinely denominated in **USD**.
* **Practical benefit for developers:** Paying a $20 USD subscription on a USD-linked **ABA**, **ACLEDA**, or **Wing** virtual Visa/Mastercard incurs **0% currency conversion markup** (unlike non-USD currencies, which trigger a 2% fee at ABA or 2.5% fee at Wing).
* **Watch-out on Wing:** Even in USD, Wing Bank discloses a **1% cross-border fee** on certain foreign merchant card transactions, plus a **$0.40 decline fee** if a recurring subscription charge fails due to insufficient balance.

**Sources:**
- IMF Article IV / Dollarization in Cambodia: [imf.org](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQEhYwUOmTzSeTq1fk82SmpWPWtl1oC9p9R-V1zbpem-Afque3qE_WaQkWEbs1WyklqK2Ydqcj-_uv5WzwKifUohny1pr_biomCXo5zmrDswBTP0FC6HvxKzHGvGlDtZIvZdC_QCDrgmVLZIf_anp02r3OL_-5sP4Ohw4PAMKMpetKSTHXwBzbkJfqqes6MQrQaIoi1QfvmWE2JNUytaVBHTDI5-tzOqWfCOE2_Brw==)
- Wing Bank Virtual Card Fee Schedule: [wingbank.com.kh](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQGDCszlOKio0jJHhAgPSmlvTGjlTYtBYwjOe0ERaZ9wfAo8z9mWoWgn0SdyR_sj4fjDZRbPjkNW2lyhvkEzEzWsytTpEP_41ooHRC7X2YIEFlBzX3p8Qzdilwc5mj0U814HMIYKucqmGOLdnzygrRalRqhoZY4kjw==)

### 4.2 Cambodia 10% E-Commerce VAT (Sub-Decree No. 65 & Prakas No. 542)
* Under **Sub-Decree No. 65 ANKR.BK** and **Prakas No. 542 MEF.PK** (effective April 1, 2022), Cambodia imposes a **10% VAT** on digital goods and automated electronic services (including SaaS subscriptions) supplied by non-resident providers to customers in Cambodia (where the foreign provider exceeds KHR 250M/year or KHR 60M in 3 consecutive months).
* **B2C (Individual Developers):** Registered non-resident platforms (such as **Google Play** and **Apple App Store**) are responsible for collecting and remitting the **10% VAT** (App Store pricing outside the US/Canada is generally tax-inclusive, and Google Play supports Cambodia VAT collection/TIN mapping).
* **B2B (Cambodian Registered Companies):** Self-assessment tax-registered Cambodian companies purchasing foreign SaaS/API services must apply the **10% VAT reverse-charge mechanism** on their monthly GDT tax filings (and may claim corresponding input VAT credit where eligible).

**Sources:**
- General Department of Taxation (GDT) / Open Development Cambodia — Sub-Decree 65 & Prakas 542: [tax.gov.kh](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQHHvW5YYm_FW2ZB0fU5yXMotsP8q5-4UWj-uWMvzX2sbN5gCWtmbjJHMFNXIkHn_QV_BrwcnAT3K2kZt4T8EKNF-C44sjrDzmPhd7FDkjTLRB8ljtGKzhAkkWibZWrIu7htjUjujyAAxLjrQZosXJYSZXqdPCwlBLx_TzIW42cPAjXfYnonzkE=), [opendevelopmentcambodia.net](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQFSJNBdpW-pruRJZ2NlFlEQWPo6sC2jxFDQSooV_Tk9PC4HygtY3GP28ASHGNszR-Ypat_Kd4x93D4FAXlB5nP87BSYerZGCBwc8iO3MMUwMPAiWC5hli6rBqvI4sX1377oQVtLosZQkIECVrrpyTpojznsuLT7kohVrOSl3SDSqCXrkcnwmuh8gPBZ5njfF6y2h17jklDlNAfccY4xv_mqS1n6AEuUMNWzHR1YLzQ1gCl5waWrc7xkOEWuReGCTEJZFj43XfskY5SWPa7OrL0=)
- Google Play Console Help — Tax rates & Cambodia VAT TIN: [google.com](https://vertexaisearch.cloud.google.com/grounding-api-redirect/AUZIYQFnCITxPEyUAWkK4ATwlVJxMh2kQ7wAVV79eQZgSPMv-eeV59StX6oLcFvpecRUTqU57mpZS9hF_LZ7LFdcOKbwvOyaZBUlBz8tlbJbF8_x7g4qavqGFCgQanBel33is8ig3exDtRK6o8cmgq7pe6PMLZovj2gnJRDpZJ84zv9MIeg=)

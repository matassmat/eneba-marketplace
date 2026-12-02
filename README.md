# eneba-marketplace
Eneba internship homework task

## Possible improvements

### Auth token in an httpOnly cookie (needs one shared domain)
Right now the login token (JWT) is stored in the browser's `localStorage` and sent
in the `Authorization: Bearer <token>` header.

- **Why:** the frontend (Vercel) and the API (Render) run on different domains. A
  cookie set by the API would be a *third-party cookie* for the website, and many
  browsers (e.g. Safari) block those, so login would randomly not work. A header
  works on any domain and is not affected by CSRF, because browsers never add it
  to requests by themselves.
- **Trade-off:** JavaScript can read `localStorage`, so if an attacker ever got
  their own script onto the page (XSS), they could steal the token. React escapes
  everything it renders and the token expires after 7 days, which limits this.
- **Improvement:** serve the API under the same domain as the website (for example
  a Vercel rewrite from `/api/*` to the Render URL). Then the API can set an
  `httpOnly`, `Secure`, `SameSite=Lax` cookie, which JavaScript cannot read at all.

### Rate limiting on login
Nothing stops someone from trying many passwords quickly (bcrypt makes each try
slow, but not impossible). Improvement: limit failed logins, e.g. at most 5 per
minute per IP address and per email, and answer `429 Too Many Requests` after that.

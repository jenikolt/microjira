# LAN-first deployment: plain HTTP, Telegram long polling, configurable public URL

An Instance runs on a home server or NAS and is reached over the LAN or a VPN. The binary therefore serves plain HTTP (HTTPS is an optional reverse proxy run by the Owner) and talks to Telegram by long polling, which needs no inbound port and no certificate.

## Consequences

- The web app must work in a non-secure context: the session cookie gets the `Secure` flag only over HTTPS, and the frontend must not depend on `crypto.randomUUID`, the Clipboard API or other secure-context-only APIs.
- CSRF protection relies on `http.CrossOriginProtection`, which falls back to the Origin-vs-Host check because browsers send no `Sec-Fetch-Site` header to plain-HTTP LAN addresses.
- The URL behind the Bot's "Открыть" button comes from the public URL setting. When Telegram rejects that URL in a button, the Bot sends the link as plain text instead.

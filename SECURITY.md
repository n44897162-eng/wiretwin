# Security Policy

## Supported Versions

| Version | Supported |
| :--- | :---: |
| `1.x` | ✅ |

## Security Model

WireTwin is designed to run safely on developer workstations and CI runners with defense-in-depth defaults:

- **Sensitive Data Redaction**: Recording enables deterministic salted `hmac` pseudonymization by default for `Authorization`, `Cookie`, `X-Api-Key`, high-entropy secrets, emails, phone numbers, and Luhn-valid card numbers. Salts are stored outside the repository.
- **Loopback-First Network Guards**: `record`, `replay`, `shadow`, and `ui` refuse non-loopback bind addresses unless `--auth-token` or explicit `--allow-insecure-remote` is configured. Studio's in-process recording and live shadow proxies are strictly restricted to loopback addresses.
- **Filesystem Allowlists**: Studio session switching and `wiretwin mcp` tools canonicalize paths (`EvalSymlinks` / `Abs`) and reject access outside configured `--session-dir` directories.
- **Outbound SSRF Protection**: Webhook regression notifications (`--notify-webhook`) reject non-HTTP(S) schemes, unconditionally block link-local / cloud metadata IPs (`169.254.0.0/16`, `fe80::/10`, `0.0.0.0/8`), validate resolved IPs at dial time to prevent DNS rebinding, disable redirects, and block loopback/RFC1918 private IPs unless `--allow-private-webhook` is explicitly passed.
- **Resource Bounds**: Recording supports `--max-size` and `--max-exchanges` caps; Studio API JSON bodies, multipart uploads (HAR/Postman 64 MB, `.wt` 256 MB), Edit-and-Replay responses (8 MB), and decompression (256 MB) are strictly bounded.

## Reporting a Vulnerability

If you discover a security vulnerability in WireTwin, please **do not** open a public issue. Instead, report it privately via [GitHub Security Advisories](https://github.com/n44897162-eng/wiretwin/security/advisories/new).

Please include:
- A clear description of the vulnerability and potential impact
- Steps to reproduce or a minimal proof of concept
- Affected version / commit SHA

We will acknowledge receipt within 72 hours and work with you on a coordinated fix and disclosure.

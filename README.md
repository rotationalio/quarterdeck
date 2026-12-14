# Quarterdeck

[![Tests](https://github.com/rotationalio/quarterdeck/actions/workflows/tests.yaml/badge.svg)](https://github.com/rotationalio/quarterdeck/actions/workflows/tests.yaml)

**Distributed authentication and authorization service for Rotational applications.**

Quarterdeck signs users and machines in to Rotational applications and tells those applications what each caller is allowed to do. It issues signed JWTs, publishes the public keys that verify them (JWKS), and manages users, roles, permissions, and API keys through an API and a simple web UI. Go applications verify Quarterdeck tokens with the `auth.Authenticate` middleware in [gimlet](https://github.com/rotationalio/gimlet).

We are turning Quarterdeck into a full OpenID Connect (OIDC) provider. The [design](#design) and [plan](#plan) below describe where it is going; [Current state](#current-state) describes what the code does today.

Projects using Quarterdeck:

- [Endeavor](https://github.com/rotationalio/endeavor)
- [GDS](https://github.com/trisacrypto/directory)
- [Envoy](https://github.com/trisacrypto/envoy)

## Getting started

Quarterdeck is configured with environment variables prefixed with `QD_`. To list every setting, its environment variable, and its default:

```bash
go run ./cmd/quarterdeck config
```

The default database path is `/data/db/quarterdeck.db`. To run locally, point `QD_DATABASE_URL` at a writable location, create a user, and start the server:

```bash
export QD_DATABASE_URL=sqlite3:////tmp/quarterdeck.db
go run ./cmd/quarterdeck createuser --email you@example.com
go run ./cmd/quarterdeck serve
```

If `QD_AUTH_KEYS` is not set, Quarterdeck generates a temporary signing key at startup, and tokens signed with it stop verifying when the server restarts. To keep keys across restarts, generate one with `go run ./cmd/quarterdeck mkkey` and set `QD_AUTH_KEYS` to `<kid>:<path>`.

Run the tests with:

```bash
go test ./...
```

## Current state

Quarterdeck works today as a JWT issuer for one group of applications that share cookies:

- `POST /v1/login` checks a user's email and password, issues an access and refresh token, and sets both as cookies on every domain in the configured audience. Applications read those cookies instead of receiving an authorization code.
- API keys authenticate with `POST /v1/authenticate`, and refresh tokens are exchanged at `POST /v1/reauthenticate`.
- Tokens are signed with Ed25519 (EdDSA) only. Refresh tokens can't be revoked.
- Roles and permissions are global, so every token carries all of the user's roles and permissions.
- `/.well-known/openid-configuration` and `/v1/oidc/userinfo` exist, but there is no authorization code flow behind them, so standard OIDC client libraries can't use Quarterdeck yet.

## CSRF Protection

Quarterdeck applies Gimlet's `csrf/secfetch` middleware globally to application routes (health probes remain outside application middleware). No client or frontend CSRF management or tokens need to be tracked or implemented, however CSRF errors will still be captured and displayed to the user as a toast. `QD_CSRF_COOKIE_DOMAIN`, `QD_CSRF_COOKIE_TTL`, and `QD_CSRF_SECRET` have been removed; authentication cookies are unchanged.

Verified bearer tokens are accepted only through Gimlet's `WithFallback` check, not as an unconditional bypass. The fallback runs only when `Sec-Fetch-Site`, `Origin`, and `Referer` are all absent and configured fetch mode/destination checks have passed. It verifies the token without cookie refresh; header presence alone is insufficient. Protected routes still perform their normal authentication and authorization.

Defaults allow `GET`, `HEAD`, and `OPTIONS`, and allow same-origin mutations. Same-site mutations require an exact trusted Origin. Missing or unknown Fetch Metadata requires a trusted Origin/Referer; requests with no site, origin, or referer can instead pass verified bearer fallback. Cross-site mutations are rejected regardless of bearer authentication, and `none` mutations are rejected by default. Bearer fallback cannot override other metadata or origin rejections. Proxies must forward Fetch Metadata headers unchanged; browser clients should use HTTPS (or localhost).

Configure comma-separated exact browser-facing origins with `QD_CSRF_EXPECTED_ORIGINS`, e.g. `https://app.example.com,https://auth.example.com`. This trust list is separate from `QD_ALLOW_ORIGINS` (CORS); cross-origin browser clients may need both configured.

| Environment variable                 | Default                                                      |
| ------------------------------------ | ------------------------------------------------------------ |
| `QD_CSRF_DISABLED`                   | `false`; `true` logs would-be rejections without blocking    |
| `QD_CSRF_NAMESPACE`                  | `quarterdeck` (`X-Quarterdeck-CSRF-Error`)                   |
| `QD_CSRF_SAFE_HTTP_METHODS`          | `GET,HEAD,OPTIONS` (only these safe methods can be exempted) |
| `QD_CSRF_EXPECTED_ORIGINS`           | Empty                                                        |
| `QD_CSRF_ALLOW_MISSING_METADATA`     | `false`                                                      |
| `QD_CSRF_ALLOW_UNKNOWN_SITE`         | `false`                                                      |
| `QD_CSRF_ALLOW_SITE_NONE`            | `false`                                                      |
| `QD_CSRF_ALLOWED_FETCH_MODES`        | Empty (unrestricted)                                         |
| `QD_CSRF_ALLOWED_FETCH_DESTINATIONS` | Empty (unrestricted)                                         |
| `QD_CSRF_REQUIRE_FETCH_MODE`         | `false`                                                      |
| `QD_CSRF_REQUIRE_FETCH_DESTINATION`  | `false`                                                      |

Leave compatibility relaxations disabled unless needed. Rejections return HTTP 403 and the namespaced CSRF error header. The UI shows a toast asking the user to fully reload the page and contact support if the failure persists; it does not retry automatically.

## Design

This is the target design. None of it is implemented yet unless the [plan](#plan) says so.

### Applications

Quarterdeck serves a fixed set of applications. Each application is defined in a YAML file that Quarterdeck loads at boot, and Quarterdeck refuses to start if the file is invalid. The API can't create or change applications.

An application definition contains everything Quarterdeck needs to sign users in to it:

- its `client_id`, name, description, logo, and links to its home page, terms of service, and privacy policy
- whether it is a confidential or public client, its allowed grant types and scopes, and its redirect and post-logout redirect URIs
- its preferred signing algorithms, which must include a classical fallback such as RS256 or ES256
- the domains allowed for CORS and Referer checks
- its permissions and roles, the default roles for new users, and the permissions API keys may hold
- its registration policy: `automatic` or `reject`
- whether it is a trusted first-party application, which skips the consent screen

Client secrets are stored in the file as argon2 hashes, never in plaintext. A CLI command generates a `client_id`, a secret, and its hash. Quarterdeck is defined as an application in the same file, so its admin UI uses the same roles and permissions model.

### Users and access

There is one `users` table. A user can have several email addresses. Each address is unique across all users and is verified on its own, and one address is the user's primary address.

A user can be registered with zero or more applications, and has separate roles in each one. When a user signs in to an application they aren't registered with, the application's registration policy decides what happens. With `automatic`, Quarterdeck registers them with the application's default roles. With `reject`, it refuses and shows an error page. A token issued for an application carries only that application's roles and permissions.

Each API key belongs to one application and holds a subset of the permissions that application allows API keys to have.

### Sign-in

Users sign in with the OIDC authorization code flow and PKCE (`S256`):

1. The application sends the browser to Quarterdeck's authorization endpoint. Quarterdeck requires an exact match against a registered redirect URI.
2. If the user has no Quarterdeck session, they sign in. The session cookie is set only on Quarterdeck's own domain.
3. Quarterdeck applies the application's registration policy.
4. Unless the application is trusted, the user approves the requested scopes on a consent screen. Quarterdeck remembers the consent and asks again only when the application requests more scopes.
5. Quarterdeck redirects back with a short-lived, single-use authorization code.
6. The application exchanges the code at the token endpoint for an access token, an ID token, and a refresh token.

Machines use the `client_credentials` grant with an API key's `client_id` and secret, and receive only an access token.

Quarterdeck also provides:

- UserInfo, which returns only the claims allowed by the token's scopes
- refresh token rotation, with the whole token family revoked if an old refresh token is reused
- token revocation (RFC 7009)
- RP-initiated logout
- a discovery document that advertises only what Quarterdeck actually implements

### Tokens and signing keys

Quarterdeck keeps an active signing key for each algorithm it supports (EdDSA, ES256, and RS256), and publishes all of them in its JWKS. We also plan to add a post-quantum algorithm (ML-DSA) once we've chosen a Go implementation and a JOSE algorithm identifier. Each token is signed with the requesting application's preferred algorithm. The access token's audience is that application's `client_id`.

The issuer never handles raw private keys. It signs through a key interface and finds keys through a key store interface. Today the key store loads PEM files. Later, a Raft-replicated, encrypted secrets store will implement the same interface, so signing keys can be replicated and rotated without changing the issuer.

### Storage

Quarterdeck stores data in a SQLite database and a LevelDB key-value store. Short-lived data, such as sessions and authorization codes, goes in the key-value store. Both will eventually be replicated with Raft, and Quarterdeck will manage its own disk and disk encryption.

So that the stores can be replicated later, the server uses them only through interfaces, and every write is deterministic: IDs, timestamps, and random values are generated in Go before the write, never inside SQL.

## Plan

The work is tracked in the Quarterdeck OIDC epic, which runs from December 23, 2026 to January 31, 2027. Work in the same phase can proceed in parallel.

1. **Foundations:**
   - decide what happens to data when an application is removed from the YAML file
   - choose an ML-DSA implementation and algorithm identifier
   - replace the signing key interface with a signer and key store
   - add the storage interfaces and a LevelDB key-value store
   - load application definitions from YAML
   - support multiple email addresses per user
   - remove dynamic OIDC client registration
2. **Access model and keys:**
   - scope roles and permissions to applications
   - register users with applications and enforce registration policies
   - make API keys belong to an application
   - sign with several algorithms, and update gimlet to verify them
   - add ML-DSA signing
   - add the Quarterdeck session
   - build CORS and Referer checks from the application definitions
3. **Sign-in flow:**
   - the authorization endpoint and authorization codes
   - the consent screen
   - the token endpoint and ID tokens
   - refresh token rotation and revocation
   - the `client_credentials` grant
   - scope-based claims and UserInfo
   - RP-initiated logout
4. **Verification:** make the discovery document accurate, then test the whole flow end to end with `coreos/go-oidc`.
5. **Adoption:** move Endeavor to OIDC, then remove the webhook user sync that OIDC replaces. The current cookie-based login keeps working until Endeavor has moved.

Not in this plan, but coming later:

- Raft replication and disk encryption
- Raft replication and scheduled rotation of signing keys
- an encrypted secrets store served over an HTTP/2 API, unlocked by a bootstrap process

## License

This project is licensed under the BSD 3-Clause License. See [`LICENSE.txt`](./LICENSE.txt) for details. Please feel free to use Quarterdeck in your own projects and applications.

## About Rotational Labs

Quarterdeck is developed by [Rotational Labs](https://rotational.io), a team of engineers and scientists building AI infrastructure for serious work.

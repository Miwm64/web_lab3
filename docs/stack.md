# Stack

| Assignment technology | Go equivalent |
| --- | --- |
| JSF | chi router, templ templates, custom handlers, and a CSS preprocessor. The htmx decision is deferred. |
| `@ViewScoped` | `sessionStorage` and hidden fields |
| `ControllerServlet`, `AreaCheckServlet`, `HistoryExportServlet` | `net/http` handlers |
| JPA | pgx for PostgreSQL and sqlc to generate Go code from SQL queries |
| JTA `@Transactional` | Custom helper with explicit begin, commit, and rollback |
| WebSocket | `github.com/coder/websocket` |
| Validation | Custom validation helpers shared by single-point and batch handlers |
| Jakarta Security | Argon2id password hashing from `golang.org/x/crypto/argon2` and custom `RequireRole` |
| CSRF | `net/http.CrossOriginProtection` and a custom CSRF token |
| Facelets | Automatic escaping in templ |
| Flyway | goose migrations |
| JNDI | pgxpool |
| WAR on WildFly | One Go binary in Docker |

| Feature | Transport |
| --- | --- |
| Point checks and batch uploads | HTTP under `/api/*`, JSON-RPC 2.0 |
| History export | Streamed CSV over HTTP |
| Live history updates | WebSocket, with history reloaded on reconnect |

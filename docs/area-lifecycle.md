# Area lifecycle

- **Draft.** Admins can move and rotate the area. Reject stale saves and notify the admin.
- **Publish.** Publishing creates an immutable version and makes it active on commit.
- **Check.** New checks use the active version and the user's radius. Every point in a batch uses the same version.
- **Displayed version.** The point form and plot send `expectedAreaVersionId` with `checkHit`. If it differs from the active version, the server returns HTTP 409, saves nothing, and the page refreshes the plot for a new submission. Clients that omit the field use the active version.
- **History.** Save X, Y, R, the hit or miss, and the version ID. Reopen a result using its saved version and radius.

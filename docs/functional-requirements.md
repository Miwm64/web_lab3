# Functional requirements

## Accounts and roles

- Login and registration pages.
- Users can check points and view their own history.
- Admins have equal permissions. They can manage areas, promote regular users to admin, and demote themselves. Demoting another admin requires the owner role.
- The owner page lets the owner promote regular users, demote admins, and delete regular user or admin accounts.

### Pages
- Show the student name, group, and variant in the header.

### User check page

- Let users check a point against the active area version.
- Validate inputs on the client and server. The reusable Y field displays its current value and inline validation errors. 
- Form state is independent per tab.
- Draw the area on an interactive plot. A click submits a check without reload and snaps Y to the nearest 0.01.
- Show the user's own history with server-side pagination, sorting, and filters for area, hit or miss, and time. Let users revisit the area version used for each result and export their history as CSV.
- Refresh history across open tabs after results are saved and reload it when the connection is restored.

### Admin draft page

- Let admins translate and rotate the area draft.
- Detect stale saves when the draft changes in another tab. Reject the save and tell the admin that the draft has changed.
- Let admins publish the draft as a new immutable version. New checks use the published version once publishing succeeds. Past results retain their original area version for viewing.

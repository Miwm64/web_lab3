import { rpc } from "../core/rpc.js";

const loading = document.getElementById("users-loading");
const workspace = document.getElementById("users-workspace");

const search = document.getElementById("users-search");
const roleFilter = document.getElementById("users-role");
const refresh = document.getElementById("refresh-users");

const body = document.getElementById("users-body");
const count = document.getElementById("users-count");

const error = document.getElementById("users-error");
const status = document.getElementById("users-status");

let currentUser = null;
let users = [];
let busy = false;

function showError(message) {
    error.textContent = message;
    error.hidden = false;
}

function showStatus(message) {
    status.textContent = message;
    status.hidden = false;
}

function clearMessages() {
    error.hidden = true;
    status.hidden = true;
}

function isAdministrator(user) {
    return user &&
        (user.role === "admin" || user.role === "owner");
}

function canPromote(user) {
    return isAdministrator(currentUser) &&
        user.role === "user";
}

function canDemote(user) {
    return user.role === "admin" &&
        (
            currentUser.role === "owner" ||
            (
                currentUser.role === "admin" &&
                currentUser.id === user.id
            )
        );
}

function canDelete(user) {
    return currentUser.role === "owner" &&
        user.role !== "owner";
}

function filteredUsers() {
    const query = search.value.trim().toLowerCase();
    const role = roleFilter.value;

    return users.filter(user => {
        const matchesSearch =
            user.name.toLowerCase().includes(query) ||
            String(user.id).includes(query);

        const matchesRole =
            role === "" || user.role === role;

        return matchesSearch && matchesRole;
    });
}

function createCell(value) {
    const cell = document.createElement("td");
    cell.textContent = String(value);
    return cell;
}

function createButton(label, handler, destructive = false) {
    const button = document.createElement("button");

    button.type = "button";
    button.textContent = label;
    button.className = destructive
        ? "button-secondary button-danger"
        : "button-secondary";

    button.disabled = busy;
    button.addEventListener("click", handler);

    return button;
}

function createUserRow(user) {
    const row = document.createElement("tr");

    row.appendChild(createCell(user.id));

    const name = currentUser.id === user.id
        ? `${user.name} (you)`
        : user.name;

    row.appendChild(createCell(name));

    const role = createCell(user.role);
    role.className = "user-role";

    row.appendChild(role);

    const actions = document.createElement("td");
    const controls = document.createElement("div");

    controls.className = "user-actions";

    if (canPromote(user)) {
        controls.appendChild(
            createButton("Promote", () => {
                changeRole(user, "admin");
            })
        );
    }

    if (canDemote(user)) {
        controls.appendChild(
            createButton("Demote", () => {
                changeRole(user, "user");
            })
        );
    }

    if (canDelete(user)) {
        controls.appendChild(
            createButton(
                "Delete",
                () => removeUser(user),
                true
            )
        );
    }

    if (controls.childElementCount === 0) {
        controls.textContent = "—";
    }

    actions.appendChild(controls);
    row.appendChild(actions);

    return row;
}

function render() {
    const visible = filteredUsers();
    const fragment = document.createDocumentFragment();

    for (const user of visible) {
        fragment.appendChild(createUserRow(user));
    }

    if (visible.length === 0) {
        const row = document.createElement("tr");
        const cell = document.createElement("td");

        cell.colSpan = 4;
        cell.className = "empty-table";
        cell.textContent = "No users found.";

        row.appendChild(cell);
        fragment.appendChild(row);
    }

    body.replaceChildren(fragment);

    count.textContent =
        `${visible.length} of ${users.length} users`;
}

function setBusy(value) {
    busy = value;
    refresh.disabled = value;

    render();
}

async function checkAccess() {
    currentUser = await rpc("getUserInfo");

    if (!currentUser) {
        location.replace("/login");
        return false;
    }

    if (!isAdministrator(currentUser)) {
        location.replace("/");
        return false;
    }

    return true;
}

async function loadUsers() {
    if (!(await checkAccess())) {
        return false;
    }

    users = await rpc("listUsers");

    render();

    return true;
}

async function refreshUsers() {
    if (busy) {
        return;
    }

    clearMessages();
    setBusy(true);

    try {
        await loadUsers();
    } catch (err) {
        showError(err.message);
    } finally {
        setBusy(false);
    }
}

async function changeRole(user, newRole) {
    if (busy) {
        return;
    }

    if (
        (newRole === "admin" && !canPromote(user)) ||
        (newRole === "user" && !canDemote(user))
    ) {
        return;
    }

    const action = newRole === "admin"
        ? "Promote"
        : "Demote";

    let message =
        `${action} "${user.name}" to ${newRole}?`;

    if (user.id === currentUser.id) {
        message += "\nYou will lose administrator access.";
    }

    if (!window.confirm(message)) {
        return;
    }

    clearMessages();
    setBusy(true);

    try {
        const result = await rpc("updateUserRole", {
            id: user.id,
            role: newRole
        });

        if (result !== true) {
            throw new Error("Role was not updated.");
        }

        if (await loadUsers()) {
            showStatus(`Role updated for "${user.name}".`);
        }
    } catch (err) {
        showError(err.message);
    } finally {
        setBusy(false);
    }
}

async function removeUser(user) {
    if (busy || !canDelete(user)) {
        return;
    }

    if (
        !window.confirm(
            `Permanently delete "${user.name}"?\n` +
            "This action cannot be undone."
        )
    ) {
        return;
    }

    clearMessages();
    setBusy(true);

    try {
        const result = await rpc("removeUser", {
            name: user.name
        });

        if (result !== true) {
            throw new Error("User was not deleted.");
        }

        if (await loadUsers()) {
            showStatus(`User "${user.name}" deleted.`);
        }
    } catch (err) {
        showError(err.message);
    } finally {
        setBusy(false);
    }
}

search.addEventListener("input", render);
roleFilter.addEventListener("change", render);
refresh.addEventListener("click", refreshUsers);

window.addEventListener("pageshow", event => {
    if (event.persisted) {
        location.reload();
    }
});

async function initialize() {
    try {
        if (!(await loadUsers())) {
            return;
        }

        loading.hidden = true;
        workspace.hidden = false;
    } catch (err) {
        loading.textContent = err.message;
    }
}

initialize();

import { rpc } from "../core/rpc.js";

const loading = document.getElementById("account-loading");
const workspace = document.getElementById("account-workspace");

const username = document.getElementById("account-username");
const role = document.getElementById("account-role");

const form = document.getElementById("password-form");
const error = document.getElementById("account-error");

const submit = form.querySelector('button[type="submit"]');
const logout = document.getElementById("account-logout");

let currentUser = null;
let busy = false;

function showError(message) {
    error.textContent = message;
    error.hidden = false;
}

function clearError() {
    error.hidden = true;
}

function setBusy(value) {
    busy = value;

    submit.disabled = value;
    logout.disabled = value;
}

function redirectToLogin() {
    form.reset();

    sessionStorage.removeItem(
        `point-form:${currentUser.id}`
    );

    sessionStorage.removeItem(
        `area-draft:${currentUser.id}`
    );

    location.replace("/login");
}

async function changePassword(event) {
    event.preventDefault();

    if (busy) {
        return;
    }

    clearError();

    const currentPassword = form.elements.currentPassword.value;
    const newPassword = form.elements.newPassword.value;
    const confirmPassword = form.elements.confirmPassword.value;

    if (!currentPassword || !newPassword) {
        showError("All password fields are required.");
        return;
    }

    if (newPassword !== confirmPassword) {
        showError("New passwords do not match.");
        return;
    }

    if (currentPassword === newPassword) {
        showError("The new password must be different.");
        return;
    }

    setBusy(true);
    submit.textContent = "Changing password...";

    try {
        const result = await rpc("updatePassword", {
            currentPassword,
            newPassword
        });

        if (result !== true) {
            throw new Error("Password was not changed.");
        }

        redirectToLogin();
    } catch (err) {
        showError(err.message);
    } finally {
        setBusy(false);
        submit.textContent = "Change password";
    }
}

async function signOut() {
    if (busy) {
        return;
    }

    clearError();

    setBusy(true);
    logout.textContent = "Signing out...";

    try {
        const result = await rpc("logout");

        if (result !== true) {
            throw new Error("Sign out failed.");
        }

        redirectToLogin();
    } catch (err) {
        showError(err.message);
    } finally {
        setBusy(false);
        logout.textContent = "Sign out";
    }
}

form.addEventListener("submit", changePassword);
form.addEventListener("input", clearError);

logout.addEventListener("click", signOut);

window.addEventListener("pageshow", event => {
    if (event.persisted) {
        location.reload();
    }
});

async function initialize() {
    try {
        currentUser = await rpc("getUserInfo");

        if (!currentUser) {
            location.replace("/login");
            return;
        }

        username.textContent = currentUser.name;
        role.textContent = currentUser.role;

        loading.hidden = true;
        workspace.hidden = false;
    } catch (err) {
        loading.textContent = err.message;
    }
}

initialize();
import { rpc } from "../core/rpc.js";

const form = document.getElementById("login-form");
const error = document.getElementById("login-error");
const submit = form.querySelector('button[type="submit"]');

form.addEventListener("submit", async (event) => {
    event.preventDefault();

    error.hidden = true;

    const name = form.elements.name.value.trim();
    const password = form.elements.password.value;

    if (name.length === 0 || password.length === 0) {
        showError("Username and password are required.");
        return;
    }

    submit.disabled = true;
    submit.textContent = "Signing in...";

    try {
        const result = await rpc("login", {
            name,
            password
        });

        if (result !== true) {
            throw new Error("Sign in failed");
        }

        window.location.replace("/");
    } catch (err) {
        showError(err.message);
    } finally {
        submit.disabled = false;
        submit.textContent = "Sign in";
    }
});

function showError(message) {
    error.textContent = message;
    error.hidden = false;
}
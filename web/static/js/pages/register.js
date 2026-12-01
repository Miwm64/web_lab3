import { rpc } from "../core/rpc.js";

const form = document.getElementById("register-form");
const error = document.getElementById("register-error");
const submit = form.querySelector('button[type="submit"]');

form.addEventListener("submit", async (event) => {
    event.preventDefault();

    if (submit.disabled) {
        return;
    }

    error.hidden = true;

    const name = form.elements.name.value.trim();
    const password = form.elements.password.value;
    const confirmPassword = form.elements.confirmPassword.value;

    if (!name || !password) {
        showError("Username and password are required.");
        return;
    }

    if (password !== confirmPassword) {
        showError("Passwords do not match.");
        return;
    }

    submit.disabled = true;
    submit.textContent = "Registering...";

    try {
        const result = await rpc("createUser", {
            name,
            password
        });

        if (result !== true) {
            throw new Error("Registration failed.");
        }

        window.location.replace("/login");
    } catch (err) {
        showError(err.message);
    } finally {
        submit.disabled = false;
        submit.textContent = "Register";
    }
});

function showError(message) {
    error.textContent = message;
    error.hidden = false;
}
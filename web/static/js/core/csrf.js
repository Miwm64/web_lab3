let token = null;
let pending = null;

export async function getCSRFToken() {
    if (token !== null) {
        return token;
    }

    if (pending === null) {
        pending = fetchToken().finally(() => {
            pending = null;
        });
    }

    return pending;
}

export async function refreshCSRFToken() {
    if (pending !== null) {
        await pending;
    }

    token = null;
    return getCSRFToken();
}

async function fetchToken() {
    const response = await fetch("/api/csrf", {
        credentials: "same-origin",
        cache: "no-store"
    });

    if (!response.ok) {
        throw new Error("Failed to obtain CSRF token");
    }

    const data = await response.json();

    if (typeof data.token !== "string" || data.token.length === 0) {
        throw new Error("Invalid CSRF token");
    }

    token = data.token;
    return token;
}

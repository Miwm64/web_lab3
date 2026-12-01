import { rpc } from "../core/rpc.js";
import { NotificationClient } from "../core/websocket.js";
import { Plot } from "../components/plot.js";
import { POINT_LIMITS, DEFAULT_RADIUS } from "../config.js";

const loading = document.getElementById("admin-loading");
const workspace = document.getElementById("admin-workspace");
const error = document.getElementById("admin-error");

const form = document.getElementById("area-editor");

const offsetX = form.elements.namedItem("offsetX");
const offsetY = form.elements.namedItem("offsetY");
const rotation = form.elements.namedItem("rotation");

const radius = document.getElementById("preview-radius");

const saveButton = document.getElementById("save-draft");
const reloadButton = document.getElementById("reload-draft");
const resetButton = document.getElementById("reset-transformations");
const publishButton = document.getElementById("publish-draft");

const draftRevision = document.getElementById("draft-revision");
const activeVersion = document.getElementById("active-version");

const draftStatus = document.getElementById("draft-status");
const publicationStatus = document.getElementById("publication-status");

const plotVersion = document.getElementById("plot-version");
const plotStatus = document.getElementById("plot-status");

const connectionStatus = document.getElementById("connection-status");

const plot = new Plot(
    document.getElementById("admin-plot")
);

const notifications = new NotificationClient();

const geometryInputs = [offsetX, offsetY, rotation];

let currentUser = null;
let savedDraft = null;
let baseRevision = null;

let busy = false;
let draftRequest = 0;
let activeRequest = 0;

radius.min = POINT_LIMITS.rMin;
radius.max = POINT_LIMITS.rMax;
radius.value = String(DEFAULT_RADIUS);

function toDegrees(radians) {
    return radians * 180 / Math.PI;
}

function toRadians(degrees) {
    return degrees * Math.PI / 180;
}

function showError(message) {
    error.textContent = message;
    error.hidden = false;
}

function clearError() {
    error.hidden = true;
}

function readGeometry() {
    const x = offsetX.valueAsNumber;
    const y = offsetY.valueAsNumber;
    const angle = rotation.valueAsNumber;

    if (![x, y, angle].every(Number.isFinite)) {
        return null;
    }

    const radians = savedDraft &&
    angle === toDegrees(savedDraft.rotationRadians)
        ? savedDraft.rotationRadians
        : toRadians(angle);

    if (!Number.isFinite(radians)) {
        return null;
    }

    return {
        offsetX: x,
        offsetY: y,
        rotationRadians: radians
    };
}

function isStale() {
    return savedDraft !== null &&
        baseRevision !== savedDraft.revision;
}

function isDirty() {
    if (!savedDraft) {
        return false;
    }

    const geometry = readGeometry();

    return isStale() ||
        geometry === null ||
        geometry.offsetX !== savedDraft.offsetX ||
        geometry.offsetY !== savedDraft.offsetY ||
        geometry.rotationRadians !== savedDraft.rotationRadians;
}

function storageKey() {
    return `area-draft:${currentUser.id}`;
}

function persistLocalDraft() {
    if (!currentUser || !savedDraft) {
        return;
    }

    if (!isDirty()) {
        sessionStorage.removeItem(storageKey());
        return;
    }

    sessionStorage.setItem(
        storageKey(),
        JSON.stringify({
            revision: baseRevision,
            offsetX: offsetX.value,
            offsetY: offsetY.value,
            rotation: rotation.value
        })
    );
}

function restoreLocalDraft() {
    const raw = sessionStorage.getItem(storageKey());

    if (raw === null) {
        return;
    }

    try {
        const state = JSON.parse(raw);

        if (
            !Number.isSafeInteger(state.revision) ||
            typeof state.offsetX !== "string" ||
            typeof state.offsetY !== "string" ||
            typeof state.rotation !== "string"
        ) {
            throw new Error("Invalid stored draft");
        }

        baseRevision = state.revision;

        offsetX.value = state.offsetX;
        offsetY.value = state.offsetY;
        rotation.value = state.rotation;
    } catch {
        sessionStorage.removeItem(storageKey());
    }
}

function applyDraft(draft) {
    savedDraft = draft;
    baseRevision = draft.revision;

    offsetX.value = String(draft.offsetX);
    offsetY.value = String(draft.offsetY);
    rotation.value = String(
        toDegrees(draft.rotationRadians)
    );
}

function updatePreview() {
    const geometry = readGeometry();
    const r = radius.valueAsNumber;

    if (!geometry) {
        plotStatus.textContent =
            "Enter valid transformation values.";

        return;
    }

    if (
        !Number.isFinite(r) ||
        r < POINT_LIMITS.rMin ||
        r > POINT_LIMITS.rMax
    ) {
        plotStatus.textContent =
            "Enter a valid preview radius.";

        return;
    }

    plot.setArea(geometry);
    plot.setRadius(r);

    plotVersion.textContent = baseRevision !== null
        ? `Revision ${baseRevision}`
        : "";

    plotStatus.textContent = "Local draft preview.";
}

function updateControls() {
    const dirty = isDirty();
    const stale = isStale();
    const valid = readGeometry() !== null;

    for (const input of geometryInputs) {
        input.disabled = busy || !savedDraft;
    }

    resetButton.disabled = busy || !savedDraft;
    reloadButton.disabled = busy;

    saveButton.disabled =
        busy || !savedDraft || !dirty || stale || !valid;

    publishButton.disabled =
        busy || !savedDraft || dirty || !valid;

    draftRevision.textContent = savedDraft
        ? String(savedDraft.revision)
        : "—";

    if (!savedDraft) {
        draftStatus.textContent = "No draft loaded.";
    } else if (stale) {
        draftStatus.textContent =
            "A newer draft exists. Local changes are preserved. Reload before saving.";
    } else if (dirty) {
        draftStatus.textContent = "Unsaved changes.";
    } else {
        draftStatus.textContent = "All changes saved.";
    }

    draftStatus.classList.toggle(
        "draft-warning",
        dirty || stale
    );

    publicationStatus.textContent = savedDraft
        ? `Publish saved revision ${savedDraft.revision}.`
        : "Only saved drafts can be published.";
}

function updateEditor() {
    updatePreview();
    updateControls();
}

async function refreshDraft() {
    const request = ++draftRequest;

    try {
        const draft = await rpc("getAreaDraft");

        if (request !== draftRequest || busy) {
            return;
        }

        if (
            savedDraft &&
            draft.revision < savedDraft.revision
        ) {
            return;
        }

        if (!savedDraft || !isDirty()) {
            applyDraft(draft);
        } else {
            savedDraft = draft;
        }

        updateEditor();
        persistLocalDraft();
    } catch (err) {
        if (request === draftRequest) {
            showError(err.message);
        }
    }
}

async function refreshActiveArea() {
    const request = ++activeRequest;

    try {
        const area = await rpc("loadActiveArea");

        if (request !== activeRequest) {
            return;
        }

        activeVersion.textContent = String(area.id);
    } catch (err) {
        if (request !== activeRequest) {
            return;
        }

        activeVersion.textContent = "—";

        if (err.code !== -32020) {
            showError(err.message);
        }
    }
}

async function saveDraft() {
    if (busy || !savedDraft || isStale() || !isDirty()) {
        return;
    }

    const geometry = readGeometry();

    if (!geometry) {
        showError("Invalid transformation values.");
        return;
    }

    clearError();

    busy = true;
    updateControls();

    saveButton.textContent = "Saving...";

    try {
        const draft = await rpc("saveAreaDraft", {
            expectedRevision: baseRevision,
            ...geometry
        });

        applyDraft(draft);
        persistLocalDraft();
    } catch (err) {
        showError(err.message);
    } finally {
        busy = false;
        saveButton.textContent = "Save draft";

        updateEditor();
        await refreshDraft();
    }
}

async function reloadDraft() {
    if (busy) {
        return;
    }

    if (
        isDirty() &&
        !window.confirm("Discard unsaved changes?")
    ) {
        return;
    }

    clearError();

    busy = true;
    updateControls();

    try {
        const draft = await rpc("getAreaDraft");

        applyDraft(draft);
        persistLocalDraft();
    } catch (err) {
        showError(err.message);
    } finally {
        busy = false;

        updateEditor();
        await refreshDraft();
    }
}

async function publishDraft() {
    if (busy || !savedDraft || isDirty()) {
        return;
    }

    const revision = savedDraft.revision;

    if (
        !window.confirm(`Publish revision ${revision}?`)
    ) {
        return;
    }

    clearError();

    busy = true;
    updateControls();

    publishButton.textContent = "Publishing...";

    try {
        const version = await rpc("publishAreaDraft", {
            revision
        });

        activeVersion.textContent = String(version.id);
    } catch (err) {
        showError(err.message);
    } finally {
        busy = false;
        publishButton.textContent = "Publish";

        updateEditor();

        await Promise.all([
            refreshDraft(),
            refreshActiveArea()
        ]);
    }
}

form.addEventListener("submit", event => {
    event.preventDefault();
    saveDraft();
});

for (const input of geometryInputs) {
    input.addEventListener("input", () => {
        clearError();

        updateEditor();
        persistLocalDraft();
    });
}

radius.addEventListener("input", updatePreview);

resetButton.addEventListener("click", () => {
    offsetX.value = "0";
    offsetY.value = "0";
    rotation.value = "0";

    updateEditor();
    persistLocalDraft();
});

reloadButton.addEventListener("click", reloadDraft);
publishButton.addEventListener("click", publishDraft);

notifications.subscribe("draftChanged", refreshDraft);

notifications.subscribe(
    "activeAreaChanged",
    refreshActiveArea
);

notifications.subscribe("connectionOpened", async () => {
    connectionStatus.textContent = "Connected";

    await Promise.all([
        refreshDraft(),
        refreshActiveArea()
    ]);
});

notifications.subscribe("connectionClosed", async () => {
    connectionStatus.textContent =
        "Disconnected. Reconnecting...";

    try {
        const user = await rpc("getUserInfo");

        if (!user) {
            notifications.disconnect();
            location.replace("/login");
            return;
        }

        if (user.role !== "admin" && user.role !== "owner") {
            notifications.disconnect();
            location.replace("/");
        }
    } catch {
        // Allow reconnection after temporary network failures.
    }
});

window.addEventListener("pagehide", () => {
    notifications.disconnect();
});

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

        if (
            currentUser.role !== "admin" &&
            currentUser.role !== "owner"
        ) {
            location.replace("/");
            return;
        }

        const draft = await rpc("getAreaDraft");

        applyDraft(draft);
        restoreLocalDraft();

        loading.hidden = true;
        workspace.hidden = false;

        plot.canvas.style.cursor = "default";

        updateEditor();

        await refreshActiveArea();

        notifications.connect();
    } catch (err) {
        loading.textContent = err.message;
    }
}

initialize();
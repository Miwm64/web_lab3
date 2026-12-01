import { rpc } from "../core/rpc.js";
import { NotificationClient } from "../core/websocket.js";

import { Plot } from "../components/plot.js";
import { PointForm } from "../components/point-form.js";
import { History } from "../components/history.js";

import { DEFAULT_RADIUS } from "../config.js";

const status = document.getElementById("workspace-status");
const workspace = document.getElementById("workspace");
const error = document.getElementById("workspace-error");

const username = document.getElementById("current-username");

const adminLink = document.getElementById("admin-link");
const accountLink = document.getElementById("account-link");

const plotVersion = document.getElementById("plot-version");
const plotStatus = document.getElementById("plot-status");

const connectionStatus = document.getElementById("connection-status");

const returnActive = document.getElementById("return-active-area");

const plot = new Plot(
    document.getElementById("geometry-plot")
);

const pointForm = new PointForm(
    document.getElementById("point-form")
);

const history = new History();
const notifications = new NotificationClient();

let currentUser = null;
let activeArea = null;
let historicalMode = false;

let areaRequest = 0;
let selectionRequest = 0;

function showError(message) {
    error.textContent = message;
    error.hidden = false;
}

function clearError() {
    error.hidden = true;
}

function refreshPlotPoints() {
    if (!activeArea || historicalMode) {
        return;
    }

    const radius = pointForm.getRadius();

    const points = history.records.filter(hit => {
        return hit.areaVersionId === activeArea.id &&
            hit.r === radius;
    });

    plot.setPoints(points);
}

async function loadActiveArea() {
    const request = ++areaRequest;

    try {
        const area = await rpc("loadActiveArea");

        if (request !== areaRequest) {
            return;
        }

        activeArea = area;

        if (!historicalMode) {
            displayActiveArea();
        }
    } catch (err) {
        if (request !== areaRequest) {
            return;
        }

        activeArea = null;

        if (!historicalMode) {
            plot.setArea(null);
            plot.setPoints([]);

            plotVersion.textContent = "";
            plotStatus.textContent = err.message;

            pointForm.setEnabled(false);
        }
    }
}

function displayActiveArea() {
    historicalMode = false;
    returnActive.hidden = true;

    plot.setArea(activeArea);

    plot.setRadius(
        pointForm.getRadius() ?? DEFAULT_RADIUS
    );

    if (!activeArea) {
        plot.setPoints([]);

        plotVersion.textContent = "";
        plotStatus.textContent = "No active area available.";

        pointForm.setEnabled(false);
        return;
    }

    plotVersion.textContent = `Version ${activeArea.id}`;
    plotStatus.textContent = "Click the plot to check a point.";

    pointForm.setEnabled(true);

    refreshPlotPoints();
}

async function showHistoricalHit(hit) {
    const request = ++selectionRequest;

    clearError();

    try {
        const area = await rpc("loadAreaVersion", {
            id: hit.areaVersionId
        });

        if (request !== selectionRequest) {
            return;
        }

        historicalMode = true;

        pointForm.setEnabled(false);

        plot.setArea(area);
        plot.setRadius(hit.r);
        plot.setPoints([hit]);

        plotVersion.textContent = `Version ${area.id}`;

        plotStatus.textContent =
            `Historical point: (${hit.x}, ${hit.y}), R = ${hit.r}`;

        returnActive.hidden = false;
    } catch (err) {
        if (request === selectionRequest) {
            showError(err.message);
        }
    }
}

pointForm.onSubmit(async point => {
    const result = await rpc("checkHit", point);

    pointForm.saveState(currentUser.id);

    if (
        !activeArea ||
        result.areaVersionId !== activeArea.id
    ) {
        await loadActiveArea();
    }

    await history.load();

    if (
        !historicalMode &&
        activeArea &&
        result.areaVersionId === activeArea.id &&
        result.r === pointForm.getRadius()
    ) {
        const points = plot.points.filter(
            hit => hit.id !== result.id
        );

        plot.setPoints([...points, result]);
    }

    return result;
});

pointForm.onRadiusChange(radius => {
    if (!historicalMode) {
        plot.setRadius(radius);
        refreshPlotPoints();
    }
});

pointForm.form.addEventListener("input", () => {
    if (currentUser) {
        pointForm.saveState(currentUser.id);
    }
});

plot.onClick((x, y) => {
    if (!historicalMode) {
        pointForm.submitCanvasPoint(x, y);
    }
});

history.onLoad(refreshPlotPoints);
history.onSelect(showHistoricalHit);

returnActive.addEventListener("click", () => {
    selectionRequest++;
    displayActiveArea();
});

notifications.subscribe("historyChanged", () => {
    return history.load();
});

notifications.subscribe("activeAreaChanged", () => {
    return loadActiveArea();
});

notifications.subscribe("connectionOpened", async () => {
    connectionStatus.textContent = "Connected";

    await Promise.all([
        loadActiveArea(),
        history.load()
    ]);
});

notifications.subscribe("connectionClosed", async () => {
    connectionStatus.textContent =
        "Disconnected. Reconnecting...";

    try {
        const valid = await rpc("checkToken");

        if (!valid) {
            notifications.disconnect();
            location.replace("/login");
        }
    } catch {
        // Allow reconnection after temporary network failures.
    }
});

document.getElementById("logout").addEventListener(
    "click",
    async event => {
        const button = event.currentTarget;

        button.disabled = true;
        clearError();

        try {
            const result = await rpc("logout");

            if (result !== true) {
                throw new Error("Sign out failed.");
            }

            notifications.disconnect();

            sessionStorage.removeItem(
                `point-form:${currentUser.id}`
            );

            location.replace("/login");
        } catch (err) {
            showError(err.message);
            button.disabled = false;
        }
    }
);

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

        username.textContent = currentUser.name;

        accountLink.hidden = false;

        adminLink.hidden =
            currentUser.role !== "admin" &&
            currentUser.role !== "owner";

        pointForm.restoreState(currentUser.id);

        status.hidden = true;
        workspace.hidden = false;

        await Promise.all([
            loadActiveArea(),
            history.load()
        ]);

        notifications.connect();
    } catch (err) {
        status.textContent = err.message;
    }
}

initialize();

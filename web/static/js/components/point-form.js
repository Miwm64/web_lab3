import {
    POINT_LIMITS,
    DEFAULT_RADIUS
} from "../config.js";

function decimalValue(input) {
    const text = input.value.trim();
    return /^[+-]?(?:\d+\.?\d*|\.\d+)(?:e[+-]?\d+)?$/i.test(text) ? Number(text) : NaN;
}

export class PointForm {
    constructor(form) {
        this.form = form;

        this.x = form.elements.namedItem("x");
        this.y = form.elements.namedItem("y");
        this.r = form.elements.namedItem("r");

        this.error = document.getElementById("point-error");
        this.result = document.getElementById("point-result");

        this.yError = form.querySelector("[data-y-error]");
        this.submit = form.querySelector('button[type="submit"]');

        this.enabled = false;
        this.busy = false;

        this.submitHandler = null;
        this.radiusHandler = null;

        form.addEventListener("submit", (event) => {
            event.preventDefault();
            this.submitPoint();
        });

        form.addEventListener("input", () => {
            this.clearError();
        });

        this.r.addEventListener("input", () => {
            const radius = this.getRadius();

            if (radius !== null) {
                this.radiusHandler?.(radius);
            }
        });
    }

    getRadius() {
        const value = decimalValue(this.r);

        if (
            !Number.isFinite(value) ||
            value < POINT_LIMITS.rMin ||
            value > POINT_LIMITS.rMax
        ) {
            return null;
        }

        return value;
    }

    getPoint() {
        const x = Number(this.x.value);
        const y = decimalValue(this.y);
        const r = this.getRadius();

        if (this.x.value === "") {
            throw new Error("Select an X value from −5 to 3.");
        }

        const { min, max } = this.y.dataset;
        if (!Number.isFinite(y) || y < Number(min) || y > Number(max)) {
            this.yError.textContent = `Enter a Y value between ${min} and ${max}.`;
            this.yError.hidden = false;

            throw new Error("Invalid Y coordinate.");
        }

        if (r === null) {
            throw new Error(`Enter an R value between ${POINT_LIMITS.rMin} and ${POINT_LIMITS.rMax}.`);
        }

        return { x, y, r };
    }

    async submitCanvasPoint(x, y) {
        if (!this.enabled || this.busy) {
            return;
        }

        this.x.value = String(Math.round(x));
        this.y.value = y.toFixed(2);

        await this.submitPoint();
    }

    async submitPoint() {
        if (!this.enabled || this.busy) {
            return;
        }

        this.clearError();

        let point;

        try {
            point = this.getPoint();
        } catch (error) {
            this.showError(error.message);
            return;
        }

        this.busy = true;
        this.submit.disabled = true;
        this.submit.textContent = "Checking...";

        try {
            const result = await this.submitHandler(point);

            this.result.textContent = result.isHit
                ? "Hit — point is inside the area."
                : "Miss — point is outside the area.";

            this.result.className = result.isHit
                ? "point-result hit"
                : "point-result miss";
        } catch (error) {
            this.showError(error.message);
        } finally {
            this.busy = false;
            this.submit.disabled = !this.enabled;
            this.submit.textContent = "Check point";
        }
    }

    setEnabled(enabled) {
        this.enabled = enabled;
        this.submit.disabled = !enabled || this.busy;
    }

    onSubmit(handler) {
        this.submitHandler = handler;
    }

    onRadiusChange(handler) {
        this.radiusHandler = handler;
    }

    showError(message) {
        this.error.textContent = message;
        this.error.hidden = false;
    }

    clearError() {
        this.error.hidden = true;
        this.yError.hidden = true;
    }

    saveState(userID) {
        sessionStorage.setItem(
            `point-form:${userID}`,
            JSON.stringify({
                x: this.x.value,
                y: this.y.value,
                r: this.r.value
            })
        );
    }

    restoreState(userID) {
        const raw = sessionStorage.getItem(
            `point-form:${userID}`
        );

        if (raw === null) {
            this.r.value = String(DEFAULT_RADIUS);
            return;
        }

        try {
            const state = JSON.parse(raw);

            this.x.value = state.x ? String(Number(state.x)) : "";
            this.r.value = state.r ?? DEFAULT_RADIUS;
            this.y.value = state.y ?? "0";
        } catch {
            this.r.value = String(DEFAULT_RADIUS);
        }
    }
}

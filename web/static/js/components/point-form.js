import {
    POINT_LIMITS,
    DEFAULT_RADIUS
} from "../config.js";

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

        this.yValues = Array.from(this.y.options)
            .map(option => Number(option.value));

        this.enabled = false;
        this.busy = false;

        this.x.min = POINT_LIMITS.xMin;
        this.x.max = POINT_LIMITS.xMax;

        this.r.min = POINT_LIMITS.rMin;
        this.r.max = POINT_LIMITS.rMax;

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
        const value = this.r.valueAsNumber;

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
        const x = this.x.valueAsNumber;
        const y = Number(this.y.value);
        const r = this.getRadius();

        if (
            !Number.isFinite(x) ||
            x < POINT_LIMITS.xMin ||
            x > POINT_LIMITS.xMax
        ) {
            throw new Error(
                `X must be between ${POINT_LIMITS.xMin} and ${POINT_LIMITS.xMax}.`
            );
        }

        if (
            this.y.value === "" ||
            !this.yValues.includes(y)
        ) {
            this.yError.textContent = "Select a valid Y value.";
            this.yError.hidden = false;

            throw new Error("Invalid Y coordinate.");
        }

        if (r === null) {
            throw new Error("Select a valid R value.");
        }

        return { x, y, r };
    }

    nearestY(value) {
        return this.yValues.reduce((nearest, current) => {
            return Math.abs(current - value) <
            Math.abs(nearest - value)
                ? current
                : nearest;
        });
    }

    async submitCanvasPoint(x, y) {
        if (!this.enabled || this.busy) {
            return;
        }

        if (this.getRadius() === null) {
            this.showError("Select a valid R before checking a point.");
            return;
        }

        this.x.value = String(x);
        this.y.value = this.nearestY(y).toFixed(1);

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

            this.x.value = state.x ?? "";
            this.r.value = state.r ?? DEFAULT_RADIUS;

            if (
                state.y != null &&
                this.yValues.includes(Number(state.y))
            ) {
                this.y.value = Number(state.y).toFixed(1);
            }
        } catch {
            this.r.value = String(DEFAULT_RADIUS);
        }
    }
}

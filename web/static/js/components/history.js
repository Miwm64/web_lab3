import { rpc } from "../core/rpc.js";
import { DEFAULT_PAGE_SIZE } from "../config.js";

export class History {
    constructor() {
        this.form = document.getElementById("history-filters");
        this.body = document.getElementById("history-body");

        this.error = document.getElementById("history-error");

        this.prev = document.getElementById("history-prev");
        this.next = document.getElementById("history-next");
        this.page = document.getElementById("history-page");

        this.offset = 0;
        this.pageSize = DEFAULT_PAGE_SIZE;
        this.requestNumber = 0;

        this.records = [];
        this.selectHandler = null;
        this.loadHandler = null;

        this.filters = {
            pageSize: DEFAULT_PAGE_SIZE,
            pageOffset: 0,
            oldestFirst: false
        };

        this.form.addEventListener("submit", (event) => {
            event.preventDefault();

            try {
                this.filters = this.readFilters();
                this.offset = 0;
                this.load();
            } catch (error) {
                this.showError(error.message);
            }
        });

        this.form.addEventListener("reset", () => {
            queueMicrotask(() => {
                this.filters = this.readFilters();
                this.offset = 0;
                this.load();
            });
        });

        this.prev.addEventListener("click", () => {
            this.offset = Math.max(
                0,
                this.offset - this.pageSize
            );

            this.load();
        });

        this.next.addEventListener("click", () => {
            this.offset += this.pageSize;
            this.load();
        });
    }

    readFilters() {
        const fields = this.form.elements;

        const params = {
            pageSize: Number(fields.pageSize.value),
            pageOffset: 0,
            oldestFirst: fields.oldestFirst.value === "true"
        };

        if (fields.areaVersionId.value !== "") {
            params.areaVersionId = Number(
                fields.areaVersionId.value
            );
        }

        if (fields.isHit.value !== "") {
            params.isHit = fields.isHit.value === "true";
        }

        if (fields.checkedFrom.value !== "") {
            params.checkedFrom = new Date(
                fields.checkedFrom.value
            ).toISOString();
        }

        if (fields.checkedUntil.value !== "") {
            params.checkedUntil = new Date(
                fields.checkedUntil.value
            ).toISOString();
        }

        if (
            params.checkedFrom &&
            params.checkedUntil &&
            params.checkedFrom >= params.checkedUntil
        ) {
            throw new Error(
                "The start time must precede the end time."
            );
        }

        return params;
    }

    async load() {
        const request = ++this.requestNumber;

        this.prev.disabled = true;
        this.next.disabled = true;

        this.error.hidden = true;

        try {
            const result = await rpc("getHistory", {
                ...this.filters,
                pageOffset: this.offset
            });

            if (request !== this.requestNumber) {
                return;
            }

            this.records = result.hits;
            this.pageSize = result.pageSize;
            this.offset = result.pageOffset;

            this.render();

            this.prev.disabled = this.offset === 0;
            this.next.disabled = !result.hasMore;

            this.page.textContent =
                `Page ${Math.floor(this.offset / this.pageSize) + 1}`;

            this.loadHandler?.(this.records);
        } catch (error) {
            if (request !== this.requestNumber) {
                return;
            }

            this.prev.disabled = this.offset === 0;
            this.showError(error.message);
        }
    }

    render() {
        const fragment = document.createDocumentFragment();

        for (const hit of this.records) {
            const row = document.createElement("tr");

            const values = [
                hit.x,
                hit.y,
                hit.r,
                hit.isHit ? "Hit" : "Miss",
                hit.areaVersionId,
                new Date(hit.checkedAt).toLocaleString()
            ];

            values.forEach((value, index) => {
                const cell = document.createElement("td");

                cell.textContent = String(value);

                if (index === 3) {
                    cell.className = hit.isHit
                        ? "hit"
                        : "miss";
                }

                row.appendChild(cell);
            });

            const action = document.createElement("td");
            const button = document.createElement("button");

            button.type = "button";
            button.className = "button-secondary";
            button.textContent = "View";

            button.addEventListener("click", () => {
                this.selectHandler?.(hit);
            });

            action.appendChild(button);
            row.appendChild(action);

            fragment.appendChild(row);
        }

        if (this.records.length === 0) {
            const row = document.createElement("tr");
            const cell = document.createElement("td");

            cell.colSpan = 7;
            cell.className = "empty-table";
            cell.textContent = "No results.";

            row.appendChild(cell);
            fragment.appendChild(row);
        }

        this.body.replaceChildren(fragment);
    }

    onSelect(handler) {
        this.selectHandler = handler;
    }

    onLoad(handler) {
        this.loadHandler = handler;
    }

    showError(message) {
        this.error.textContent = message;
        this.error.hidden = false;
    }
}

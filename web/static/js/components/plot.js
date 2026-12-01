export class Plot {
    constructor(canvas) {
        this.canvas = canvas;
        this.ctx = canvas.getContext("2d");

        this.area = null;
        this.radius = 2;
        this.points = [];

        this.extent = 3;
        this.width = 0;
        this.height = 0;
        this.scale = 1;

        this.clickHandler = null;

        canvas.addEventListener("click", (event) => {
            if (!this.clickHandler || !this.area) {
                return;
            }

            const rect = canvas.getBoundingClientRect();

            const x = (
                event.clientX - rect.left - this.width / 2
            ) / this.scale;

            const y = (
                this.height / 2 - event.clientY + rect.top
            ) / this.scale;

            this.clickHandler(x, y);
        });

        this.observer = new ResizeObserver(() => {
            this.draw();
        });

        this.observer.observe(canvas);
    }

    setArea(area) {
        this.area = area;
        this.draw();
    }

    setRadius(radius) {
        if (!Number.isFinite(radius) || radius <= 0) {
            return;
        }

        this.radius = radius;
        this.draw();
    }

    setPoints(points) {
        this.points = points;
        this.draw();
    }

    onClick(handler) {
        this.clickHandler = handler;
    }

    draw() {
        const rect = this.canvas.getBoundingClientRect();

        if (rect.width === 0 || rect.height === 0) {
            return;
        }

        const dpr = window.devicePixelRatio || 1;

        this.width = rect.width;
        this.height = rect.height;

        this.canvas.width = Math.round(rect.width * dpr);
        this.canvas.height = Math.round(rect.height * dpr);

        const offset = this.area
            ? Math.max(
                Math.abs(this.area.offsetX),
                Math.abs(this.area.offsetY)
            )
            : 0;

        this.extent = Math.max(
            this.radius * 1.5,
            offset + this.radius * Math.SQRT2 + 0.5
        );

        for (const point of this.points) {
            this.extent = Math.max(
                this.extent,
                Math.abs(point.x) + 0.5,
                Math.abs(point.y) + 0.5
            );
        }

        this.scale = Math.min(this.width, this.height) /
            (2 * this.extent);

        const ctx = this.ctx;

        ctx.setTransform(dpr, 0, 0, dpr, 0, 0);

        ctx.fillStyle = "#ffffff";
        ctx.fillRect(0, 0, this.width, this.height);

        this.drawGrid();

        if (this.area) {
            this.drawArea();
        }

        this.drawAxes();
        this.drawPoints();
    }

    toCanvas(x, y) {
        return {
            x: this.width / 2 + x * this.scale,
            y: this.height / 2 - y * this.scale
        };
    }

    drawGrid() {
        const ctx = this.ctx;

        const step = Math.pow(
            10,
            Math.ceil(Math.log10(this.extent / 10))
        );

        const start = Math.ceil(-this.extent / step);

        ctx.strokeStyle = "#eeeeee";
        ctx.lineWidth = 1;
        ctx.beginPath();

        for (let i = start; i * step <= this.extent; i++) {
            const value = i * step;
            const point = this.toCanvas(value, value);

            ctx.moveTo(point.x, 0);
            ctx.lineTo(point.x, this.height);

            ctx.moveTo(0, point.y);
            ctx.lineTo(this.width, point.y);
        }

        ctx.stroke();
    }

    drawArea() {
        const ctx = this.ctx;
        const r = this.radius;
        const half = r / 2;

        ctx.save();

        ctx.translate(this.width / 2, this.height / 2);
        ctx.scale(this.scale, -this.scale);

        ctx.translate(
            this.area.offsetX,
            this.area.offsetY
        );

        ctx.rotate(this.area.rotationRadians);

        ctx.fillStyle = "rgba(37, 99, 235, 0.20)";
        ctx.strokeStyle = "#2563eb";
        ctx.lineWidth = 1.5 / this.scale;

        ctx.beginPath();
        ctx.moveTo(0, 0);
        ctx.lineTo(0, half);
        ctx.arc(0, 0, half, Math.PI / 2, Math.PI);
        ctx.closePath();

        ctx.moveTo(0, 0);
        ctx.lineTo(-r, 0);
        ctx.lineTo(0, -r);
        ctx.closePath();

        ctx.rect(0, -half, r, half);

        ctx.fill();
        ctx.stroke();

        ctx.restore();
    }

    drawAxes() {
        const ctx = this.ctx;
        const origin = this.toCanvas(0, 0);

        ctx.strokeStyle = "#171717";
        ctx.fillStyle = "#171717";
        ctx.lineWidth = 1;

        ctx.beginPath();

        ctx.moveTo(10, origin.y);
        ctx.lineTo(this.width - 10, origin.y);

        ctx.moveTo(origin.x, this.height - 10);
        ctx.lineTo(origin.x, 10);

        ctx.stroke();

        ctx.font = "12px system-ui";
        ctx.fillText("X", this.width - 20, origin.y - 8);
        ctx.fillText("Y", origin.x + 8, 18);

        ctx.textAlign = "center";

        for (const value of [
            -this.radius,
            -this.radius / 2,
            this.radius / 2,
            this.radius
        ]) {
            const x = this.toCanvas(value, 0);
            const y = this.toCanvas(0, value);

            ctx.beginPath();

            ctx.moveTo(x.x, origin.y - 4);
            ctx.lineTo(x.x, origin.y + 4);

            ctx.moveTo(origin.x - 4, y.y);
            ctx.lineTo(origin.x + 4, y.y);

            ctx.stroke();

            const label = String(
                Number(value.toPrecision(6))
            );

            ctx.fillText(label, x.x, origin.y + 16);
            ctx.fillText(label, origin.x - 20, y.y + 4);
        }

        ctx.fillText("0", origin.x - 10, origin.y + 16);

        ctx.textAlign = "start";
    }

    drawPoints() {
        const ctx = this.ctx;

        for (const point of this.points) {
            const position = this.toCanvas(point.x, point.y);

            ctx.fillStyle = point.isHit
                ? "#15803d"
                : "#dc2626";

            ctx.beginPath();

            ctx.arc(
                position.x,
                position.y,
                4,
                0,
                Math.PI * 2
            );

            ctx.fill();
        }
    }

    destroy() {
        this.observer.disconnect();
    }
}

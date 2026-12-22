const radius = document.getElementById("radius");
const radiusError = document.getElementById("radius-error");
const decimal = /^[+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:e[+-]?\d+)?$/i;

radius.addEventListener("input", () => {
    const text = radius.value.trim();
    const value = Number(text);
    const valid = decimal.test(text) && value >= 1 && value <= 4;
    const message = valid ? "" : "Enter a radius from 1 to 4.";

    radius.setCustomValidity(message);
    radius.setAttribute("aria-invalid", String(!valid));
    radiusError.textContent = message;
    radiusError.hidden = valid;
});

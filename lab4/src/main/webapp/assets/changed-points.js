const changedPoints = document.getElementById("changed-points");
const selection = document.getElementById("selected-point");
let selectedRow;

function selectPoint(row) {
    if (!row) return;

    const marker = document.getElementById(row.dataset.marker);
    selection.setAttribute("cx", marker.getAttribute("cx"));
    selection.setAttribute("cy", marker.getAttribute("cy"));
    selection.setAttribute("visibility", "visible");
    selectedRow?.removeAttribute("aria-current");
    row.setAttribute("aria-current", "true");
    selectedRow = row;
}

changedPoints.addEventListener("click", event => {
    selectPoint(event.target.closest("tr[data-marker]"));
});

changedPoints.addEventListener("keydown", event => {
    if (event.key === "Enter" || event.key === " ") {
        event.preventDefault();
        selectPoint(event.target.closest("tr[data-marker]"));
    }
});

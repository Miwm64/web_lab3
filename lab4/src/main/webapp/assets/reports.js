const clearReports = document.getElementById("clear-reports");
document.getElementById("open-clear-reports").addEventListener("click", () => clearReports.showModal());

const reportTimes = document.querySelectorAll("time[data-local-time]");
const pad = number => String(number).padStart(2, "0");

function showLocalTimes() {
    for (const time of reportTimes) {
        const date = new Date(Number(time.dataset.localTime));
        const day = [date.getFullYear(), date.getMonth() + 1, date.getDate()].map(pad).join("-");
        const clock = [date.getHours(), date.getMinutes(), date.getSeconds()].map(pad).join(":");
        time.textContent = day + " " + clock;
    }
}

showLocalTimes();
window.addEventListener("focus", showLocalTimes);

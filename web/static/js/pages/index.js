import { rpc } from "../core/rpc.js";

const status = document.getElementById("workspace-status");
const workspace = document.getElementById("workspace");
const username = document.getElementById("current-username");

async function initialize() {
    try {
        const user = await rpc("getUserInfo");

        if (!user) {
            window.location.replace("/login");
            return;
        }

        username.textContent = user.name;

        status.hidden = true;
        workspace.hidden = false;
    } catch (err) {
        status.textContent = err.message;
    }
}

initialize();

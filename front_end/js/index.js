
import {
    login,
    register,
    logout,
    isAuthenticated,
    authenticatedFetch
} from "/js/auth.js";

const CHATROOM_API = "/chatrooms";

// DOM elements
const roomsElement = document.getElementById("rooms");
const statusElement = document.getElementById("status");
const authStatusElement = document.getElementById("auth-status");

const loginButton = document.getElementById("login-button");
const registerButton = document.getElementById("register-button");
const logoutButton = document.getElementById("logout-button");

const refreshButton = document.getElementById("refresh");
const createForm = document.getElementById("create-form");
const createButton = document.getElementById("create-button");
const createSection = document.getElementById("create-section");

function updateAuthenticationUI() {
    const authenticated = isAuthenticated();

    loginButton.hidden = authenticated;
    registerButton.hidden = authenticated;
    logoutButton.hidden = !authenticated;

    createSection.hidden = !authenticated;

    authStatusElement.textContent = authenticated
        ? "Authenticated"
        : "Log in to create or join chatrooms.";
}

async function request(
    url,
    options = {},
    requiresAuth = false
) {
    const response = requiresAuth
        ? await authenticatedFetch(url, options)
        : await fetch(url, options);

    if (!response.ok) {
        let detail = `HTTP ${response.status}`;

        try {
            const data = await response.json();
            detail = data.error || detail;
        } catch (_) {
            
        }

        throw new Error(detail);
    }

    if (response.status === 204) {
        return null;
    }

    return response.json();
}

async function loadRooms() {
    statusElement.className = "muted";
    statusElement.textContent = "Loading chatrooms...";

    roomsElement.replaceChildren();

    try {
        const rooms = await request(CHATROOM_API);

        statusElement.textContent = rooms.length
            ? ""
            : "No chatrooms available.";

        for (const room of rooms) {
            const row = createChatroomElement(room);
            roomsElement.appendChild(row);
        }

    } catch (error) {
        statusElement.className = "error";
        statusElement.textContent =
            `Could not load chatrooms: ${error.message}`;
    }
}

function createChatroomElement(room) {
    const row = document.createElement("div");
    row.className = "room";

    const details = document.createElement("div");

    const title = document.createElement("strong");
    title.textContent = room.name;

    const description = document.createElement("p");
    description.textContent =
        room.description || "No description";

    details.append(title, description);

    const joinButton = document.createElement("button");
    joinButton.type = "button";
    joinButton.textContent = "Join";

    joinButton.addEventListener("click", async () => {
        await joinChatroom(room.id, joinButton);
    });

    row.append(details, joinButton);

    return row;
}

async function joinChatroom(chatroomID, button) {
    if (!isAuthenticated()) {
        statusElement.className = "error";
        statusElement.textContent =
            "You must log in before joining a chatroom.";
        return;
    }

    button.disabled = true;

    try {
        
        await request(
            `/chatrooms/${chatroomID}/members`,
            {
                method: "POST"
            },
            true
        );

        
        window.location.href =
            `/chatroom.html?id=${encodeURIComponent(chatroomID)}`;

    } catch (error) {
        statusElement.className = "error";
        statusElement.textContent =
            `Could not join chatroom: ${error.message}`;

        button.disabled = false;
    }
}

async function createChatroom(event) {
    event.preventDefault();

    if (!isAuthenticated()) {
        statusElement.className = "error";
        statusElement.textContent =
            "You must log in to create a chatroom.";
        return;
    }

    const name = document.getElementById("name")
        .value.trim();

    const description = document.getElementById("description")
        .value.trim();

    if (!name) {
        statusElement.className = "error";
        statusElement.textContent =
            "Chatroom name cannot be empty.";
        return;
    }

    createButton.disabled = true;

    try {
        
        const room = await request(
            CHATROOM_API,
            {
                method: "POST",
                headers: {
                    "Content-Type": "application/json"
                },
                body: JSON.stringify({
                    name,
                    description
                })
            },
            true
        );

        createForm.reset();

        await loadRooms();

        statusElement.className = "muted";
        statusElement.textContent =
            `Created chatroom "${room.name}".`;

    } catch (error) {
        statusElement.className = "error";
        statusElement.textContent =
            `Could not create chatroom: ${error.message}`;

    } finally {
        createButton.disabled = false;
    }
}

loginButton.addEventListener("click", login);

registerButton.addEventListener("click", register);

logoutButton.addEventListener("click", logout);

refreshButton.addEventListener("click", loadRooms);

createForm.addEventListener("submit", createChatroom);

updateAuthenticationUI();
loadRooms();

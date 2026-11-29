
import {
    authenticatedFetch,
    isAuthenticated
} from "/js/auth.js";

// --------------------------------------------------
// Chatroom State
// --------------------------------------------------

const params = new URLSearchParams(window.location.search);
const roomID = params.get("id");

const statusElement = document.getElementById("status");
const roomNameElement = document.getElementById("room-name");
const messagesElement = document.getElementById("messages");

const input = document.getElementById("message-input");
const sendButton = document.getElementById("send-button");
const messageForm = document.getElementById("message-form");

let socket = null;
let currentUserID = null;
let leavingPage = false;

// --------------------------------------------------
// UI Helpers
// --------------------------------------------------

function setStatus(text, error = false) {
    statusElement.textContent = text;
    statusElement.className = error ? "error" : "";
}

function setMessagingEnabled(enabled) {
    input.disabled = !enabled;
    sendButton.disabled = !enabled;
}

function appendMessage(
    author,
    content,
    isMine = false,
    isSystem = false
) {
    const item = document.createElement("div");

    item.className =
        `message${isMine ? " mine" : ""}` +
        `${isSystem ? " system" : ""}`;

    if (!isSystem) {
        const label = document.createElement("small");
        label.textContent = author;
        item.append(label);
    }

    const text = document.createElement("span");
    text.textContent = content;

    item.append(text);

    messagesElement.append(item);
    messagesElement.scrollTop = messagesElement.scrollHeight;
}

// --------------------------------------------------
// Retrieve Authenticated User
// --------------------------------------------------

async function getCurrentUser() {
    const response = await authenticatedFetch("/users/me");

    if (!response.ok) {
        throw new Error(
            `Failed to retrieve current user: HTTP ${response.status}`
        );
    }

    return response.json();
}

// --------------------------------------------------
// Retrieve Chatroom Metadata
// --------------------------------------------------

async function getChatroom(chatroomID) {
    const response = await fetch(
        `/chatrooms/${encodeURIComponent(chatroomID)}`
    );

    if (!response.ok) {
        throw new Error(
            `Failed to retrieve chatroom: HTTP ${response.status}`
        );
    }

    return response.json();
}

// --------------------------------------------------
// Request WebSocket Authentication Ticket
// --------------------------------------------------

async function requestWebSocketTicket(chatroomID) {
    const response = await authenticatedFetch(
        `/chatrooms/${encodeURIComponent(chatroomID)}/ws-ticket`,
        {
            method: "POST"
        }
    );

    if (!response.ok) {
        const result = await response.json()
            .catch(() => ({}));

        throw new Error(
            result.error ||
            `Failed to obtain WebSocket ticket: HTTP ${response.status}`
        );
    }

    const result = await response.json();

    if (!result.ticket) {
        throw new Error("Server did not return a WebSocket ticket");
    }

    return result.ticket;
}

// --------------------------------------------------
// Establish WebSocket Connection
// --------------------------------------------------

async function connectToChatroom(chatroomID) {
    setStatus("Requesting WebSocket authentication...");
    setMessagingEnabled(false);

    // Obtain a short-lived ticket using the Cognito token.
    const ticket = await requestWebSocketTicket(chatroomID);

    if (leavingPage) {
        return;
    }

    const protocol = window.location.protocol === "https:"
        ? "wss:"
        : "ws:";

    const wsURL = new URL(
        `/chatrooms/${encodeURIComponent(chatroomID)}/ws`,
        window.location.origin
    );

    wsURL.protocol = protocol;
    wsURL.searchParams.set("ticket", ticket);

    socket = new WebSocket(wsURL.toString());

    // Connection established.
    socket.addEventListener("open", () => {
        if (leavingPage) {
            socket.close(1000, "Leaving page");
            return;
        }

        setStatus("Connected");
        setMessagingEnabled(true);
        input.focus();
    });

    // Incoming WebSocket event.
    socket.addEventListener("message", (event) => {
        try {
            const data = JSON.parse(event.data);

            switch (data.type) {
                case "chat_message":
                    handleChatMessage(data);
                    break;

                case "user_left":
                    handleUserLeft(data);
                    break;

                default:
                    console.warn(
                        "Unsupported WebSocket event:",
                        data.type
                    );
            }

        } catch (error) {
            appendMessage(
                "",
                "Received an invalid server message.",
                false,
                true
            );
        }
    });

    // WebSocket error.
    socket.addEventListener("error", () => {
        setStatus("WebSocket connection error.", true);
    });

    // WebSocket disconnected.
    socket.addEventListener("close", (event) => {
        setMessagingEnabled(false);

        if (!leavingPage) {
            setStatus(
                `Disconnected (code ${event.code})`,
                true
            );
        }
    });
}

// --------------------------------------------------
// Process Incoming Chat Message
// --------------------------------------------------

function handleChatMessage(data) {
    const isMine = data.user_id === currentUserID;

    const author = isMine
        ? "You"
        : data.username || `User ${data.user_id}`;

    appendMessage(
        author,
        data.content,
        isMine
    );
}

// --------------------------------------------------
// Process User Disconnection
// --------------------------------------------------

function handleUserLeft(data) {
    appendMessage(
        "",
        `User ${data.user_id} disconnected`,
        false,
        true
    );
}

// --------------------------------------------------
// Send Chat Message
// --------------------------------------------------

function sendMessage(event) {
    event.preventDefault();

    const content = input.value.trim();

    if (!content) {
        return;
    }

    if (!socket || socket.readyState !== WebSocket.OPEN) {
        setStatus("Not connected to chatroom.", true);
        return;
    }

    socket.send(
        JSON.stringify({
            type: "chat_message",
            content
        })
    );

    input.value = "";
    input.focus();
}

// --------------------------------------------------
// Initialize Chatroom
// --------------------------------------------------

async function initialize() {
    setMessagingEnabled(false);

    // Validate chatroom ID.
    if (
        !roomID ||
        !/^\d+$/.test(roomID) ||
        Number(roomID) <= 0
    ) {
        setStatus("Invalid chatroom ID.", true);
        return;
    }

    // Require Cognito authentication.
    if (!isAuthenticated()) {
        setStatus(
            "You must log in before joining a chatroom.",
            true
        );
        return;
    }

    try {
        setStatus("Loading chatroom...");

        // Retrieve the current authenticated user.
        const user = await getCurrentUser();

        currentUserID = user.id;

        // Retrieve chatroom metadata.
        const room = await getChatroom(roomID);

        roomNameElement.textContent = room.name;

        // Establish authenticated WebSocket connection.
        await connectToChatroom(roomID);

    } catch (error) {
        console.error("Chatroom initialization failed:", error);

        setStatus(
            `Could not connect: ${error.message}`,
            true
        );
    }
}

// --------------------------------------------------
// Event Listeners
// --------------------------------------------------

messageForm.addEventListener("submit", sendMessage);

window.addEventListener("pagehide", () => {
    leavingPage = true;

    if (socket) {
        socket.close(1000, "Leaving page");
    }
});

// --------------------------------------------------
// Start
// --------------------------------------------------

initialize();

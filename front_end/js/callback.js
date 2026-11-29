
import {
    handleCallback,
    authenticatedFetch
} from "/js/auth.js";

const statusElement = document.getElementById("status");

async function initializeUserProfile() {
    try {
        // Complete Cognito authorization-code exchange.
        await handleCallback();

        statusElement.textContent = "Checking Squirm profile...";

        // Check whether the Cognito identity already has
        // a PostgreSQL profile.
        const existingResponse = await authenticatedFetch(
            "/users/link",
            {
                method: "POST"
            }
        );

        // Existing profile found.
        if (existingResponse.ok) {
            const user = await existingResponse.json();

            console.log("Existing Squirm profile:", user);

            window.location.replace("/");
            return;
        }

        // The current LinkUser handler returns HTTP 400
        // when a new user has no profile and no JSON body.
        if (existingResponse.status !== 400) {
            const result = await existingResponse.json()
                .catch(() => ({}));

            throw new Error(
                result.error ||
                `Profile lookup failed: HTTP ${existingResponse.status}`
            );
        }

        // No profile exists. Request a username.
        const username = window.prompt(
            "Choose your Squirm username:"
        );

        if (!username || !username.trim()) {
            throw new Error("Username is required");
        }

        statusElement.textContent = "Creating Squirm profile...";

        // Create PostgreSQL profile linked to verified
        // Cognito identity.
        const createResponse = await authenticatedFetch(
            "/users/link",
            {
                method: "POST",
                headers: {
                    "Content-Type": "application/json"
                },
                body: JSON.stringify({
                    username: username.trim()
                })
            }
        );

        if (!createResponse.ok) {
            const result = await createResponse.json()
                .catch(() => ({}));

            throw new Error(
                result.error ||
                `Profile creation failed: HTTP ${createResponse.status}`
            );
        }

        const user = await createResponse.json();

        console.log("Created Squirm profile:", user);

        window.location.replace("/");

    } catch (error) {
        console.error("Authentication setup failed:", error);

        statusElement.textContent =
            "Authentication setup failed: " + error.message;
    }
}

initializeUserProfile();

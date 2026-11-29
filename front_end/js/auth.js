const AUTH_CONFIG = Object.freeze({
    domain: "https://us-east-2zdtsktiz1.auth.us-east-2.amazoncognito.com",
    clientId: "6ga4mfvkpj4lko3gi2o8ho2e1k",
    redirectUri: `${window.location.origin}/callback.html`,
    logoutUri: `${window.location.origin}/`,
    scopes: ["openid", "email", "profile"]
});

const TOKEN_STORAGE_KEY = "squirm_auth_tokens";
const PKCE_STORAGE_KEY = "squirm_pkce";

function generateRandomString(byteLength = 32) {
    const bytes = new Uint8Array(byteLength);

    crypto.getRandomValues(bytes);

    return base64UrlEncode(bytes);
}

function base64UrlEncode(bytes) {
    let binary = "";

    for (const byte of bytes) {
        binary += String.fromCharCode(byte);
    }

    return btoa(binary)
        .replace(/\+/g, "-")
        .replace(/\//g, "_")
        .replace(/=+$/, "");
}

async function generateCodeChallenge(codeVerifier) {
    const encoder = new TextEncoder();

    const encodedVerifier = encoder.encode(codeVerifier);

    const digest = await crypto.subtle.digest(
        "SHA-256",
        encodedVerifier
    );

    return base64UrlEncode(new Uint8Array(digest));
}

export async function login() {
    const codeVerifier = generateRandomString(32);
    const codeChallenge = await generateCodeChallenge(codeVerifier);
    const state = generateRandomString(32);

    sessionStorage.setItem(
        PKCE_STORAGE_KEY,
        JSON.stringify({
            codeVerifier,
            state
        })
    );

    const params = new URLSearchParams({
        response_type: "code",
        client_id: AUTH_CONFIG.clientId,
        redirect_uri: AUTH_CONFIG.redirectUri,
        scope: AUTH_CONFIG.scopes.join(" "),
        code_challenge: codeChallenge,
        code_challenge_method: "S256",
        state: state
    });

    window.location.assign(
        `${AUTH_CONFIG.domain}/oauth2/authorize?${params.toString()}`
    );
}

export async function register() {
    const codeVerifier = generateRandomString(32);
    const codeChallenge = await generateCodeChallenge(codeVerifier);
    const state = generateRandomString(32);

    sessionStorage.setItem(
        PKCE_STORAGE_KEY,
        JSON.stringify({
            codeVerifier,
            state
        })
    );

    const params = new URLSearchParams({
        response_type: "code",
        client_id: AUTH_CONFIG.clientId,
        redirect_uri: AUTH_CONFIG.redirectUri,
        scope: AUTH_CONFIG.scopes.join(" "),
        code_challenge: codeChallenge,
        code_challenge_method: "S256",
        state: state
    });

    window.location.assign(
        `${AUTH_CONFIG.domain}/signup?${params.toString()}`
    );
}

export async function handleCallback() {
    const url = new URL(window.location.href);

    const authorizationCode = url.searchParams.get("code");
    const returnedState = url.searchParams.get("state");
    const oauthError = url.searchParams.get("error");

    if (oauthError) {
        throw new Error(
            url.searchParams.get("error_description") || oauthError
        );
    }

    const storedPKCE = sessionStorage.getItem(PKCE_STORAGE_KEY);

    if (!storedPKCE) {
        throw new Error("Missing PKCE authentication state");
    }

    const { codeVerifier, state } = JSON.parse(storedPKCE);

    if (!returnedState || returnedState !== state) {
        throw new Error("OAuth state validation failed");
    }

    if (!authorizationCode) {
        throw new Error("Missing authorization code");
    }

    // Prevent reusing the same authorization transaction.
    sessionStorage.removeItem(PKCE_STORAGE_KEY);

    const tokenResponse = await exchangeAuthorizationCode(
        authorizationCode,
        codeVerifier
    );

    sessionStorage.setItem(
        TOKEN_STORAGE_KEY,
        JSON.stringify({
            accessToken: tokenResponse.access_token,
            idToken: tokenResponse.id_token,
            refreshToken: tokenResponse.refresh_token,
            expiresAt: Date.now() + tokenResponse.expires_in * 1000
        })
    );

    return tokenResponse;
}

async function exchangeAuthorizationCode(
    authorizationCode,
    codeVerifier
) {
    const body = new URLSearchParams({
        grant_type: "authorization_code",
        client_id: AUTH_CONFIG.clientId,
        code: authorizationCode,
        redirect_uri: AUTH_CONFIG.redirectUri,
        code_verifier: codeVerifier
    });

    const response = await fetch(
        `${AUTH_CONFIG.domain}/oauth2/token`,
        {
            method: "POST",
            headers: {
                "Content-Type": "application/x-www-form-urlencoded"
            },
            body: body.toString()
        }
    );

    if (!response.ok) {
        throw new Error(
            `Token exchange failed: HTTP ${response.status}`
        );
    }

    const tokens = await response.json();

    if (!tokens.access_token || !tokens.id_token) {
        throw new Error("Incomplete token response");
    }

    return tokens;
}

export function getAccessToken() {
    const storedTokens = sessionStorage.getItem(
        TOKEN_STORAGE_KEY
    );

    if (!storedTokens) {
        return null;
    }

    let tokens;

    try {
        tokens = JSON.parse(storedTokens);
    } catch {
        sessionStorage.removeItem(TOKEN_STORAGE_KEY);
        return null;
    }

    if (
        !tokens.accessToken ||
        !Number.isFinite(tokens.expiresAt) ||
        Date.now() >= tokens.expiresAt - 30000
    ) {
        return null;
    }

    return tokens.accessToken;
}

export function isAuthenticated() {
    return getAccessToken() !== null;
}

export async function authenticatedFetch(url, options = {}) {
    const accessToken = getAccessToken();

    if (!accessToken) {
        throw new Error("User is not authenticated");
    }

    const headers = new Headers(options.headers);

    headers.set(
        "Authorization",
        `Bearer ${accessToken}`
    );

    return fetch(url, {
        ...options,
        headers
    });
}

export function logout() {
    sessionStorage.removeItem(TOKEN_STORAGE_KEY);
    sessionStorage.removeItem(PKCE_STORAGE_KEY);

    const params = new URLSearchParams({
        client_id: AUTH_CONFIG.clientId,
        logout_uri: AUTH_CONFIG.logoutUri
    });

    window.location.assign(
        `${AUTH_CONFIG.domain}/logout?${params.toString()}`
    );
}
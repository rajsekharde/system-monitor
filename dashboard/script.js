// 1. Define the SSE Endpoint and grab HTML elements
const SSE_URL = 'http://localhost:8000';
const statusEl = document.getElementById('status');
const metricAEl = document.getElementById('metric-a');
const metricBEl = document.getElementById('metric-b');
const timestampEl = document.getElementById('timestamp');

// 2. Initialize the EventSource connection
const eventSource = new EventSource(SSE_URL);

// 3. Handle Connection Lifecycle Updates
eventSource.onopen = () => {
    statusEl.textContent = "Connected to Live Stream";
    statusEl.className = "status connected";
};

eventSource.onerror = () => {
    statusEl.textContent = "Disconnected / Reconnecting...";
    statusEl.className = "status disconnected";
};

// 4. Handle Incoming Data
// Assumes your server sends JSON data like: {"metricA": 42, "metricB": 87}
eventSource.onmessage = (event) => {
    try {
        // Parse the incoming string payload into a JS object
        const data = JSON.parse(event.data);

        // Update the UI with the new values
        if (data.metricA !== undefined) metricAEl.textContent = data.metricA;
        if (data.metricB !== undefined) metricBEl.textContent = data.metricB;

        // Set a simple timestamp of when the last chunk arrived
        const now = new Date();
        timestampEl.textContent = now.toLocaleTimeString();

    } catch (error) {
        console.error("Error parsing SSE data:", error);
    }
};
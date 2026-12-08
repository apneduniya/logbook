// Package localapi is the agent's loopback HTTP server (ADR 0009). It serves:
//
//   - the WakaTime-compatible heartbeat endpoints wakatime-cli posts to
//     (POST /api/v1/users/current/heartbeats and .bulk, also under
//     /api/hackatime/v1), which queue heartbeats locally and answer
//     immediately, never waiting on the network;
//   - GET .../users/current/statusbar/today, proxied to the Logbook server
//     with a short timeout and a 30-second cache, falling back to a local
//     estimate so editors never see an error;
//   - POST /local/v1/events, where hook commands send wire.LocalEvent
//     batches, authenticated with the local token;
//   - GET / (the status page) and GET /local/v1/status (JSON for the CLI);
//   - POST /local/v1/submissions/preview and /confirm, where the Logbook
//     web app starts a submission (ADR 0009, "Browser submissions"); a
//     Submitter (package websubmit) runs it after redeeming the page's
//     grant;
//   - POST /v1/metrics and /v1/logs, Claude Code's OpenTelemetry export,
//     when an OTLP handler is injected (package otlp authenticates and
//     parses it).
//
// Every request must come from a loopback address with a Host header of
// 127.0.0.1:<port> or localhost:<port> (DNS-rebinding defence), and is
// refused if it carries another site's Origin or a browser marks it
// cross-site. The one exception is the paired Logbook web origin
// (config.WebOrigin of the server URL): with CORS, it may read the
// agent's version and capabilities from GET /local/v1/status, and call
// the two submission routes, which take no request without that origin
// and a grant. The API key stays inside the agent. It owns request
// parsing and validation only; storage is injected (Store), and so are
// the status source and the Submitter.
package localapi

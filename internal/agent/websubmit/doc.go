// Package websubmit runs the submissions the Logbook web app starts
// through the loopback agent (ADR 0009, "Browser submissions").
//
// Every step first redeems the page's grant with the server, using the
// agent's own API key, so no program on the computer can start a preview
// or an upload without the user's web session, and the agent acts only
// for the account its key belongs to. A preview builds this device's part
// with package submit, in memory, keeps only the SHA-256 of the request
// body under a random id, and returns the summary the page shows. A
// confirm names that preview: the agent builds the part again and uploads
// it only when the body is exactly the one previewed, so the user's click
// is consent to what the page showed. A preview is confirmed at most once,
// and only one preview or confirm runs at a time. Nothing is written to
// disk.
//
// It owns the preview records (in memory, PreviewTTL, at most maxPreviews)
// and what a confirm returns. It does not own the HTTP routes and the
// origin checks (internal/agent/localapi), building and uploading the part
// (internal/agent/submit), or the server calls (internal/agent/serverapi).
package websubmit

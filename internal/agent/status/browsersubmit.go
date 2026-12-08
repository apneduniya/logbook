package status

import (
	"fmt"

	"github.com/apneduniya/logbook/internal/agent/config"
)

// BrowserSubmitProblem says why the Logbook website can't submit hours
// through an agent that listens on listen with cfg, or "" when it can
// (ADR 0009, "Browser submissions"). website is the one address the
// website calls, config.DefaultLocalAddr: its CSP allows no other. The
// agent lets in only the website paired with its server
// (config.WebOrigin), and submitting needs the API key.
func BrowserSubmitProblem(listen, website string, cfg config.Config) string {
	switch {
	case listen != website:
		return fmt.Sprintf("it listens on %s, and the website calls only %s", listen, website)
	case config.WebOrigin(cfg.ServerURL) == "":
		return fmt.Sprintf("the server %s has no Logbook website", cfg.ServerURL)
	case cfg.APIKey == "":
		return "it isn't signed in"
	}
	return ""
}

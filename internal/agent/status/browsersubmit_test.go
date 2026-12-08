package status

import (
	"testing"

	"github.com/apneduniya/logbook/internal/agent/config"
)

func TestBrowserSubmitProblem(t *testing.T) {
	const website = config.DefaultLocalAddr
	signedIn := config.Config{ServerURL: config.DefaultServerURL, APIKey: "waka_key"}
	for _, tt := range []struct {
		name   string
		listen string
		cfg    config.Config
		want   string
	}{
		{"the website can use it", website, signedIn, ""},
		{"a self-hosted server's website", website,
			config.Config{ServerURL: "https://api.logbook.example.org", APIKey: "waka_key"}, ""},
		{"another port", "127.0.0.1:47300", signedIn,
			"it listens on 127.0.0.1:47300, and the website calls only 127.0.0.1:47231"},
		{"no website for the server", website,
			config.Config{ServerURL: "ftp://logbook.example.org", APIKey: "waka_key"},
			"the server ftp://logbook.example.org has no Logbook website"},
		{"not signed in", website, config.Config{ServerURL: config.DefaultServerURL}, "it isn't signed in"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := BrowserSubmitProblem(tt.listen, website, tt.cfg); got != tt.want {
				t.Fatalf("BrowserSubmitProblem = %q, want %q", got, tt.want)
			}
		})
	}
}

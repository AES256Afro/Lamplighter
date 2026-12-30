package agent

import (
	"strings"
	"testing"
)

func TestLamplighterRedactToolText(t *testing.T) {
	cases := []struct {
		name, tool, in string
		gone, kept     []string
	}{
		{
			name: "save input",
			tool: "save_task_credential",
			in:   `{"domain":"app.example","username":"amy","password":"S3cr\"et!","note":"made"}`,
			gone: []string{`S3cr`, `et!`},
			kept: []string{`"username":"amy"`, `"password":"[redacted]"`, `"note":"made"`},
		},
		{
			name: "list output",
			tool: "list_task_credentials",
			in:   `{"credentials":[{"username":"a","password": "one"},{"username":"b","password":""}]}`,
			gone: []string{`"one"`},
			kept: []string{`"password": "[redacted]"`, `"username":"b","password":""`},
		},
		{
			name: "a target's password field is evidence, not a secret of ours",
			tool: "Bash",
			in:   `{"command":"curl -d '{\"password\":\"admin\"}' https://t.example/login"}`,
			kept: []string{`admin`},
		},
		{
			name: "bbot key on the command line",
			tool: "Bash",
			in:   `{"command":"bbot -t example.com -c modules.shodan_dns.api_key=ABC123xyz --no-deps"}`,
			gone: []string{`ABC123xyz`},
			kept: []string{`modules.shodan_dns.api_key=[redacted]`, `--no-deps`},
		},
	}
	for _, c := range cases {
		got := lamplighterRedactToolText(c.tool, c.in)
		for _, s := range c.gone {
			if strings.Contains(got, s) {
				t.Errorf("%s: %q still in %q", c.name, s, got)
			}
		}
		for _, s := range c.kept {
			if !strings.Contains(got, s) {
				t.Errorf("%s: %q missing from %q", c.name, s, got)
			}
		}
	}
}

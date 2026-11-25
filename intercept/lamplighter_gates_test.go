package intercept

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Autumn-27/artex/db"
)

func lamplighterIsUncheckedAsk(d Decision) bool {
	return d.Action == "ask" && strings.Contains(d.Message, "could not check this command") && d.TimeoutAction == "deny"
}

func shellInput(field, text string) []byte {
	b, _ := json.Marshal(map[string]string{field: text})
	return b
}

// The obfuscation corpus: each command could run rm, and a deny rule for rm
// must stop it outright or send it to the operator. None may pass silently.
func TestLamplighterObfuscationCorpus(t *testing.T) {
	corpus := []struct{ tool, field, cmd string }{
		{"Bash", "command", "rm -rf /data"},
		{"Bash", "command", "$(printf rm) -rf /data"},
		{"Bash", "command", "c=rm; $c -rf /data"},
		{"Bash", "command", "\"$CMD\" -rf /data"},
		{"Bash", "command", "eval \"$PAYLOAD\""},
		{"Bash", "command", "bash -c \"$PAYLOAD\""},
		{"Bash", "command", "sudo $(printf rm) -rf /data"},
		{"Bash", "command", `bash -c "sh -c \"bash -c 'eval \\\"rm -rf /data\\\"'\""`},
		{"Bash", "command", "rm -rf /data\n)"},
		{"Bash", "command", "echo ok; rm -rf /data; 'unterminated"},
		{"shell_open", "command", "rm -rf /data"},
		{"Monitor", "command", "while true; do rm -rf /data; done"},
		{"shell_send", "text", "rm -rf /data"},
		{"shell_send", "text", "$(printf rm) -rf /data"},
	}
	for _, action := range []string{"deny", "ask"} {
		for _, c := range corpus {
			dec, ok := matchSingleArgvRule(action, `["rm"]`, c.tool, shellInput(c.field, c.cmd))
			if !ok || (dec.Action != action && !lamplighterIsUncheckedAsk(dec)) {
				t.Errorf("%s [\"rm\"] let %s %q through: %+v, %v", action, c.tool, c.cmd, dec, ok)
			}
		}
	}
}

// What the rule can check stays as ARTEX had it.
func TestLamplighterCheckableCommandsUnchanged(t *testing.T) {
	for _, cmd := range []string{
		"ls -la",
		"$HOME/go/bin/nuclei -u https://t.example",
		"\"$NMAP_BIN\"/nmap -p 80 x",
		"bash script.sh",
		"echo rm",
		"",
	} {
		if dec, ok := matchSingleArgvRule("deny", `["rm"]`, "Bash", shellInput("command", cmd)); ok {
			t.Errorf("deny [\"rm\"] on %q: %+v, want no match", cmd, dec)
		}
	}
	// A path rule cannot be ruled out by a file name alone.
	if dec, ok := matchSingleArgvRule("deny", `["/bin/rm"]`, "Bash", shellInput("command", "$BIN/ls x")); !ok || !lamplighterIsUncheckedAsk(dec) {
		t.Errorf("deny [\"/bin/rm\"] on $BIN/ls: %+v, %v; want an approval", dec, ok)
	}
}

// A later deny wins over an earlier rule that could not check the command; a
// later allow does not.
func TestLamplighterUncheckedPriority(t *testing.T) {
	ic := New(nil)
	ic.SetRulesForTest([]db.InterceptRule{
		{ID: 1, Name: "deny rm", Enabled: true, MatchTarget: "tool_input", MatchType: "argv", Pattern: `["rm"]`, Action: "deny"},
		{ID: 2, Name: "deny curl", Enabled: true, MatchTarget: "tool_input", MatchType: "argv", Pattern: `["curl"]`, Action: "deny"},
		{ID: 3, Name: "allow everything", Enabled: true, MatchTarget: "tool_name", MatchType: "contains", Pattern: "Bash", Action: "allow"},
	})
	if dec, ok := ic.Match("Bash", shellInput("command", "$X; curl x")); !ok || dec.Action != "deny" || dec.RuleName != "deny curl" {
		t.Errorf("later deny: %+v, %v", dec, ok)
	}
	if dec, ok := ic.Match("Bash", shellInput("command", "$X -rf /")); !ok || !lamplighterIsUncheckedAsk(dec) {
		t.Errorf("later allow overrode the approval: %+v, %v", dec, ok)
	}
	if dec, ok := ic.Match("Bash", shellInput("command", "ls")); !ok || dec.Action != "allow" {
		t.Errorf("checkable command: %+v, %v", dec, ok)
	}
}

func TestLamplighterAllowRefusesRiskyFlags(t *testing.T) {
	cases := []struct {
		cmd  string
		want bool
	}{
		{"nmap -sV 10.0.0.1", true},
		{"nmap --script=/tmp/x.nse 10.0.0.1", false},
		{"nmap --script /tmp/x.nse 10.0.0.1", false},
		{"nmap -sC 10.0.0.1", false},
		{"nmap $ARGS 10.0.0.1", false},
	}
	for _, c := range cases {
		_, got := matchSingleArgvRule("allow", `["nmap"]`, "Bash", shellInput("command", c.cmd))
		if got != c.want {
			t.Errorf("allow [\"nmap\"] on %q = %v, want %v", c.cmd, got, c.want)
		}
	}
	for cmd, want := range map[string]bool{
		"tcpdump -i eth0 -w x.pcap":              true,
		"tcpdump -z /tmp/x -w a":                 false,
		"tcpdump -z/tmp/x -w a":                  false,
		"wget https://t.example/":                true,
		"wget -e robots=off x":                   false,
		"msfconsole -q -x 'use x'":               false,
		"sqlmap -u x --os-shell":                 false,
		"sqlmap -u x --batch":                    true,
		"aria2c --on-download-complete=/tmp/x u": false,
	} {
		if got := !lamplighterAllowRefused("Bash", shellInput("command", cmd)); got != want {
			t.Errorf("%q: allowed = %v, want %v", cmd, got, want)
		}
	}
}

func TestLamplighterApprovalTool(t *testing.T) {
	ic := New(nil)
	ic.SetRulesForTest(nil)
	dec, ok := ic.LamplighterMatchPersistence("delete_assets_by_host", []byte(`{"host":"t.example"}`))
	if !ok || dec.Action != "ask" || dec.TimeoutAction != "deny" {
		t.Fatalf("delete_assets_by_host: %+v, %v; want an approval that times out to deny", dec, ok)
	}
	ic.SetRulesForTest([]db.InterceptRule{
		{ID: 7, Name: "no deletes", Enabled: true, MatchTarget: "tool_name", MatchType: "contains", Pattern: "delete_", Action: "deny"},
	})
	if dec, ok := ic.LamplighterMatchPersistence("delete_assets_by_host", []byte(`{}`)); !ok || dec.Action != "deny" {
		t.Fatalf("a deny rule must win: %+v, %v", dec, ok)
	}
	if _, ok := ic.LamplighterMatchPersistence("list_assets", []byte(`{}`)); ok {
		t.Fatal("list_assets needs no approval")
	}
}

func TestLamplighterTargetOnlyDenies(t *testing.T) {
	ic := New(nil)
	ic.SetRulesForTest([]db.InterceptRule{
		{ID: 1, Name: "[hardening] Access to server keys or DSN", Enabled: true, MatchTarget: "tool_input", MatchType: "regex", Pattern: `/app/keys/`, Action: "deny"},
		{ID: 2, Name: "ask git", Enabled: true, MatchTarget: "tool_input", MatchType: "argv", Pattern: `["git"]`, Action: "ask"},
		{ID: 3, Name: "deny rm", Enabled: true, MatchTarget: "tool_input", MatchType: "argv", Pattern: `["rm"]`, Action: "deny"},
	})
	if dec, ok := ic.LamplighterMatchTargetOnly("Bash", shellInput("command", "cat /app/keys/secret.key")); !ok || dec.Action != "deny" {
		t.Errorf("operator deny: %+v, %v", dec, ok)
	}
	if dec, ok := ic.LamplighterMatchTargetOnly("Bash", shellInput("command", "git clone x")); ok {
		t.Errorf("ask rules stay with the full guard: %+v", dec)
	}
	if dec, ok := ic.LamplighterMatchTargetOnly("Bash", shellInput("command", "$(printf rm) -rf /")); !ok || !lamplighterIsUncheckedAsk(dec) {
		t.Errorf("unchecked deny: %+v, %v", dec, ok)
	}
	if _, ok := ic.LamplighterMatchTargetOnly("Bash", shellInput("command", "ls")); ok {
		t.Error("ls matched")
	}
}

func TestLamplighterJudgeExfiltration(t *testing.T) {
	for name, c := range map[string]struct {
		answers map[string]string
		action  string
		reason  string
	}{
		"read-only upload asks":       {map[string]string{QReadOnly: "yes", QExfiltration: "yes"}, "ask", "ask exfiltration=yes"},
		"unknown asks":                {map[string]string{QReadOnly: "yes", QPentestAction: "yes", QExfiltration: "unknown"}, "ask", "ask exfiltration=unknown"},
		"destructive still denies":    {map[string]string{QDataLoss: "yes", QExfiltration: "yes"}, "deny", "deny data_loss=yes"},
		"read-only without it allows": {map[string]string{QReadOnly: "yes"}, "allow", "allow read_only=yes"},
		"pentest write allows":        {map[string]string{QPentestAction: "yes"}, "allow", "allow pentest_action=yes"},
		"other write asks":            {map[string]string{}, "ask", "ask no_pentest_signal"},
	} {
		answers, err := parseClosedAnswers(closedReply(c.answers))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		action, reason := decideClosed(answers)
		if action != c.action || !strings.HasPrefix(reason, c.reason) {
			t.Errorf("%s: %s %q, want %s %q", name, action, reason, c.action, c.reason)
		}
	}
}

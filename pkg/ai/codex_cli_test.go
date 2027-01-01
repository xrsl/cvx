package ai

import "testing"

func TestParseCodexOutput(t *testing.T) {
	ok := `Reading additional input from stdin...
{"type":"thread.started","thread_id":"id1"}
{"type":"item.completed","item":{"type":"agent_message","text":"Looking."}}
{"type":"item.completed","item":{"type":"agent_message","text":"Good match."}}
{"type":"turn.completed","usage":{}}
`
	if text, id, failure := ParseCodexOutput([]byte(ok)); text != "Good match." || id != "id1" || failure != "" {
		t.Errorf("got (%q, %q, %q)", text, id, failure)
	}

	failed := `{"type":"thread.started","thread_id":"id1"}
{"type":"turn.failed","error":{"message":"no such model"}}`
	if text, _, failure := ParseCodexOutput([]byte(failed)); text != "" || failure != "no such model" {
		t.Errorf("got (%q, %q)", text, failure)
	}
}

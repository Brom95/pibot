package contract

import "testing"

// The inputs are assistant texts quoted from the session files under
// ~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/ and from this run's own session.
func TestCallAsTextToolNameReadsTheNamesMeasuredInTheLiveRecords(t *testing.T) {
	cases := []struct {
		in   string
		want string
		note string
	}{
		{"<tool_call>\n<function=read>\n<parameter=path>\n/media/x/SKILL.md\n</parameter>\n</function>\n</tool_call>", "read", "the hidden tool a fresh daemon session reached for"},
		{"<tool_call>\n<function=tools.write>\n<parameter=path>\n/tmp/x.py\n</parameter>\n</function>\n</tool_call>", "tools.write", "a name carrying a separator inside it"},
		{"<tool_call>\n<function=code>\n<parameter=code>\nreturn 1;\n</parameter>\n</function>\n</tool_call>", "code", "the name the model invented in the daemon session"},
		{"<tool_call>\n<function=codecode_mode>\n<parameter=code>\nreturn 1;\n</parameter>\n</function>\n</tool_call>", "codecode_mode", "a name garbled past itself"},
		{"<tool_call>\n<function=code>\n<parameter=arguments>\n{\"code\": \"return 1;\"}\n</parameter>\n</function>\n</tool_call>", "code", "the spelling carrying a JSON body"},
		{"<tool_call>\n<parameter=code>\nreturn 1;\n</parameter>\n</tool_call>", "", "markup that carries no name"},
		{"an ordinary answer about the change, with no markup in it", "", "prose is not a request"},
	}
	for _, c := range cases {
		if got := CallAsTextToolName(c.in); got != c.want {
			t.Errorf("CallAsTextToolName(%q) = %q, want %q: %s", c.in, got, c.want, c.note)
		}
	}
}

// A run that wrote several requests as text wrote them all as text; the bridge reports the first, because
// that is the one the reader's closing line is about.
func TestCallAsTextToolNameStopsAtTheFirstRequest(t *testing.T) {
	two := "<function=bash>\nx</function>\n<function=read>\ny</function>"
	if got := CallAsTextToolName(two); got != "bash" {
		t.Fatalf("CallAsTextToolName of two requests = %q, want the first name the text carries", got)
	}
}

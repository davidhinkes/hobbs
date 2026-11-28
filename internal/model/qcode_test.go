package model

import "testing"

func TestDecodeQCode(t *testing.T) {
	cases := []struct {
		code, group, subject string
		ok                   bool
	}{
		{"QOBXX", QGroupOtherInformation, "obstacle", true}, // the KLAX cranes in issue #19
		{"QOBCE", QGroupOtherInformation, "obstacle", true},
		{"QOLAS", QGroupOtherInformation, "obstacle lights", true},
		{"QLPAS", QGroupLighting, "precision approach path indicator (PAPI)", true},
		{"QMRLC", QGroupMovementArea, "runway", true},
		{"QPICH", QGroupProcedures, "instrument approach procedure", true},
		{"QRTCA", QGroupRestrictions, "temporary restricted area", true},
		{"QGWXX", QGroupGNSS, "GNSS area-wide operations", true},
		{"qmxlc", QGroupMovementArea, "taxiway", true}, // case-insensitive
		{"QXXXX", QGroupPlainLanguage, "", true},       // the code says nothing: read the text
		{"QMZZZ", QGroupMovementArea, "", false},       // group known, subject not in the table
		{"QJJXX", "", "", false},                       // no such group
		{"OBXX", "", "", false},                        // malformed
		{"", "", "", false},
	}
	for _, c := range cases {
		g, s, ok := DecodeQCode(c.code)
		if g != c.group || s != c.subject || ok != c.ok {
			t.Errorf("DecodeQCode(%q) = %q, %q, %v; want %q, %q, %v", c.code, g, s, ok, c.group, c.subject, c.ok)
		}
	}
}

// Every subject in the table belongs to the group its first letter names, so
// a subject can never contradict its group.
func TestQSubjectsMatchTheirGroup(t *testing.T) {
	for subj := range qSubjects {
		if len(subj) != 2 {
			t.Errorf("subject key %q is not two letters", subj)
			continue
		}
		if _, ok := qGroups[subj[0]]; !ok {
			t.Errorf("subject %q has no group %q", subj, subj[:1])
		}
	}
}

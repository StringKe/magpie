package redact

import "testing"

// A value on the allowlist is one written out in full, or a pattern with
// * in it: a kind of host or route name a user adds as they meet it
// (*-singapore-*, binedge-*), rather than each one by name, which the list
// holds at most 200 of. A value the pattern doesn't match is masked still,
// and case is no matter, as it was.
func TestAllowWildcards(t *testing.T) {
	o := Options{Secrets: true, Allow: []string{"*-singapore-*", "binedge-*", "  Team.Inbox@kelvarn.io  "}}
	for _, v := range []string{
		"edge-singapore-01", "west-singapore-01", "*-SINGAPORE-*",
		"binedge-7b0pfgcdddd3", "binedge-a2wh214ke1r7",
		"team.inbox@KELVARN.io",
	} {
		if !o.allows(v) {
			t.Errorf("%q is on the allowlist, yet it goes as masked", v)
		}
	}
	for _, v := range []string{
		"edge-san-jose-01", // another route
		"binedge",          // the pattern names a prefix with its dash
		"other.person@kelvarn.io",
		"sk-proj-Al1oWq8Wm3Rt6YxN2vLp",
	} {
		if o.allows(v) {
			t.Errorf("%q is not on the allowlist, yet it goes as written", v)
		}
	}
}

// A pattern with no * is the value itself, and one * at either end is a
// prefix or a suffix.
func TestAllowWildcardEdges(t *testing.T) {
	o := Options{Allow: []string{"growth-*", "*-workspace"}}
	if !o.allows("billing-workspace") || !o.allows("growth-2") {
		t.Error("a prefix pattern didn't match")
	}
	if o.allows("growth") {
		t.Error("a prefix pattern matched a value without its dash")
	}
	if o.allows("growth2") {
		t.Error("a prefix pattern matched past its dash")
	}
	if !(Options{Allow: []string{"*.internal"}}).allows("db.internal") {
		t.Error("a suffix pattern didn't match")
	}
}

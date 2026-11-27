package redact

import (
	"strings"
	"testing"
)

// The local model takes a name in code for a secret: a host or a route's
// name, a class or a product's, an identifier, a user agent's version, a
// file's path, a field read through a class. Each went as a made-up key,
// and the agent read a key where a name was. None is one: a secret is
// given a secret's name (api_key=, password:) or has the shape of one.
func TestCodeWordsAreNoSecret(t *testing.T) {
	for _, v := range []string{
		"edge-san-jose-01",               // a route's host
		"edge-singapore-01",              // another
		"billing-workspace",              // a repository's
		"Illuminate",                     // a class's
		"Speechmatics",                   // a product's
		"JazzCash",                       // another
		"dev_worker5",                    // an identifier
		"Mozilla/5.0",                    // a user agent's version
		"config/service.key",             // a file's path
		"PaymentClient.merchant_api_key", // a field read through a class
	} {
		s := "see " + v + " here"
		a := strings.Index(s, v)
		if modelFits(s, a, a+len(v), "SECRET", false) {
			t.Errorf("%q is no name in code, yet it goes as a secret", v)
		}
	}
	// given a secret's name, each is masked: the name is what says it
	for _, v := range []string{"edge-san-jose-01", "Illuminate", "dev_worker5", "config/service.key"} {
		s := "api_key = " + v
		a := strings.Index(s, v)
		if !modelFits(s, a, a+len(v), "SECRET", false) {
			t.Errorf("%q given to api_key isn't masked", v)
		}
	}
}

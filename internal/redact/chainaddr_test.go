package redact

import (
	"strings"
	"testing"
)

// A public address on a chain anyone can read is no secret: USDT's TRON
// contract, and a Solana public key. The model took them for secrets, and
// the agent was told to rotate a contract every pair of others can read
// (0x0_air on X for an EVM one, before it was let go). A private key on
// the same chains is another shape and is masked still, and so is an
// address given a key's name.
func TestPublicChainAddressIsNoSecret(t *testing.T) {
	const tron = "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t"            // USDT's contract
	const solana = "So11111111111111111111111111111111111111112" // wrapped SOL's mint
	for _, v := range []string{tron, solana} {
		s := "address " + v + " received 10 USDT"
		a := strings.Index(s, v)
		if modelFits(s, a, a+len(v), "SECRET", false) {
			t.Errorf("%q is public, yet it goes as a secret", v)
		}
	}
	// given a key's name, an address is masked: the name is what says so
	for _, v := range []string{tron, solana} {
		s := "private key: " + v
		a := strings.Index(s, v)
		if !modelFits(s, a, a+len(v), "SECRET", false) {
			t.Errorf("%q given to a private key isn't masked", v)
		}
	}
	// a Solana private key is 64 bytes, 87 or 88 characters: not let go
	const private = "4wBqpZM9xaSheZzJSMawUKKwhdpChKbZ5eu5ky4Vigw8Mai2rpgRk2n1n6mHhqJ6zXZ3v9oZnQJVEqS4NfC8uW7e"
	s := "key " + private
	a := strings.Index(s, private)
	if !modelFits(s, a, a+len(private), "SECRET", false) {
		t.Errorf("a private key went as a public address: %q", private)
	}
}

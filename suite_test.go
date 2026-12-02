package gong

import (
	"testing"

	. "gopkg.in/check.v1"
)

// Test is the single gocheck entrypoint. Each TestingT call runs every
// registered suite, so a second entrypoint would run them all again.
func Test(t *testing.T) { TestingT(t) }

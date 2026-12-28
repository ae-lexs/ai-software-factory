package clock

import "testing"

// A live-check fixture of factory#289, never merged: it fails on macOS only, so
// the Linux checks stay green and only macos-native shows it.
func TestFixture289FailsOnMacOS(t *testing.T) {
	t.Fatal("factory#289's fixture: this test fails on macOS on purpose")
}

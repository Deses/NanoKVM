package vm

import "testing"

func TestSwapEntries(t *testing.T) {
	const other = "si10::sysinit:/sbin/swapon /other/swapfile\n"
	input := other + swapEntry + "\n" + swapEntry
	got := swapEntries(input, true)
	if got != other+swapEntry+"\n" || swapEntries(got, true) != got {
		t.Fatalf("enable: %q", got)
	}
	if disabled := swapEntries(got, false); disabled != other {
		t.Fatalf("disable: %q", disabled)
	}
}

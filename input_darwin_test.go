package main

import "testing"

// Verify the dynamically loaded CoreGraphics ABI without posting any input.
func TestQuartzPosition(t *testing.T) {
	d, e := openDevice()
	if e != nil {
		if e.Error() == "Accessibility permission required to post input" {
			t.Skip(e)
		}
		t.Fatal(e)
	}
	defer d.close()
	if _, e = d.position(); e != nil {
		t.Fatal(e)
	}
}

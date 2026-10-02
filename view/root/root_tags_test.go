package root

import "testing"

// Only <script> tags in RootTags got the nonce; an inline <style> there was
// blocked by CSPMode's policy.
func TestRootTagsGiveScriptsAndStylesTheNonce(t *testing.T) {
	got := InjectNonces([]string{
		`<script src="/app.js"></script>`,
		`<style>:root{--brand:red}</style>`,
		`<STYLE media="print">p{}</STYLE>`,
		`<style nonce="kept">p{}</style>`,
		`<meta name="x">`,
	}, "n0nce")
	want := []string{
		`<script src="/app.js" nonce="n0nce"></script>`,
		`<style nonce="n0nce">:root{--brand:red}</style>`,
		`<STYLE media="print" nonce="n0nce">p{}</STYLE>`,
		`<style nonce="kept">p{}</style>`,
		`<meta name="x">`,
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("tag %d = %s, want %s", i, got[i], want[i])
		}
	}
}

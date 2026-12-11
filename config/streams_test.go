package config

import (
	"testing"
	"time"
)

// A setting left at zero takes its default, and a negative limit or lifetime
// turns it off (0, which the broker reads as no limit).
func TestStreamsDefaultsAndOff(t *testing.T) {
	var unset IridiumConfig
	want := Streams{Max: 10000, PerClient: 32, AnonymousLifetime: 30 * time.Minute, Recheck: time.Minute}
	if got := unset.GetStreams(); got != want {
		t.Fatalf("defaults: got %+v, want %+v", got, want)
	}

	off := IridiumConfig{Streams: Streams{Max: -1, PerClient: -1, AnonymousLifetime: -1, Recheck: -1}}
	want = Streams{Recheck: time.Minute}
	if got := off.GetStreams(); got != want {
		t.Fatalf("turned off: got %+v, want %+v (Recheck can't be turned off)", got, want)
	}

	set := IridiumConfig{Streams: Streams{Max: 5, PerClient: 2, AnonymousLifetime: time.Second, Recheck: 3 * time.Second}}
	if got := set.GetStreams(); got != set.Streams {
		t.Fatalf("set: got %+v, want %+v", got, set.Streams)
	}
}

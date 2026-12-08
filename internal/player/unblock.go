package player

import (
	"errors"
	"netease-music-mygo/internal/netease"
)

// songHasNoURL identifies a catalog item whose own API returned no stream.
// Transient service outages are intentionally excluded.
func songHasNoURL(err error) bool {
	var e *netease.StreamError
	return errors.As(err, &e) && e.Song && e.Cause == nil
}

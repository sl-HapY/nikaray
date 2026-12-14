// Package portowner finds the program that listens on a TCP port of this
// computer: the upstream proxy on this computer, which the TUN mode must
// leave out (its own connections would come back into the VPN).
package portowner

import "errors"

// ErrNotFound: no program listens on the port, or its process cannot be
// looked at (another user's, on Linux).
var ErrNotFound = errors.New("no program found that listens on the port")

// Listener is the executable of the program that listens on TCP port,
// on any of this computer's addresses. errors.ErrUnsupported where it
// cannot be known (macOS).
func Listener(port uint16) (string, error) { return listener(port) }

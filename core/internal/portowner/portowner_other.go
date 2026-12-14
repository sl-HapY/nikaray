//go:build !windows && !linux

package portowner

import "errors"

// listener cannot tell here (macOS, where no program skips the TUN anyway).
func listener(uint16) (string, error) { return "", errors.ErrUnsupported }

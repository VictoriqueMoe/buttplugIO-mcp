package transcript

import "errors"

var ErrUnreadable = errors.New("some transcript lines could not be read and were skipped")

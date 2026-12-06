package hub

import "errors"

var (
	ErrNoToy        = errors.New("no toy goes by that name")
	ErrSeveralToys  = errors.New("more than one toy goes by that name")
	ErrNoPart       = errors.New("the toy has no such part")
	ErrSeveralParts = errors.New("more than one part fits, so name its motion or sense")
	ErrBeat         = errors.New("every beat needs a length above zero")
	ErrTooLong      = errors.New("the pattern runs longer than can be timed")
	ErrClosed       = errors.New("the app is shutting down")
)

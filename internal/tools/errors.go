package tools

import "errors"

var (
	ErrSeconds           = errors.New("seconds cannot be below zero")
	ErrNoBeats           = errors.New("a pattern needs at least one beat")
	ErrRounds            = errors.New("a pattern plays at least once")
	ErrKind              = errors.New("kind is movement or sensing")
	ErrFeatureWithoutToy = errors.New("a feature number needs the toy it belongs to")
)

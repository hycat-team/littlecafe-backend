package repositories

import "errors"

// ErrSlotFull is returned when a pickup slot has no remaining capacity.
var ErrSlotFull = errors.New("pickup slot is full")

// ErrReservationNotFound is returned when no active reservation exists.
var ErrReservationNotFound = errors.New("pickup slot reservation not found")

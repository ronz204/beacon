package thread

import "github.com/ronz204/beacon/source/kernel"

type SignalKind string

const (
	SignalBlocked    SignalKind = "blocked"
	SignalRed        SignalKind = "red"
	SignalUnscoped   SignalKind = "unscoped"
	SignalNotRunHere SignalKind = "not_run_here"
	SignalTension    SignalKind = "tension"
	SignalDrift      SignalKind = "drift"
	SignalStale      SignalKind = "stale"
	SignalNoGoal     SignalKind = "no_goal"
	SignalUnshaped   SignalKind = "unshaped"
)

type Signal struct {
	Kind     SignalKind
	Subject  kernel.RecordID
	Related  kernel.RecordID
	Relation RelationKind
}

package action

import (
	"github.com/ronz204/beacon/source/spider/internal/domain/ledger"
	"github.com/ronz204/beacon/source/spider/internal/domain/thread"
)

func shapeSignals(snapshot Snapshot) []thread.Signal {
	var signals []thread.Signal

	if len(activeGoals(snapshot.Goals)) == 0 {
		signals = append(signals, thread.Signal{Kind: thread.SignalNoGoal})
	}

	for _, capability := range snapshot.Capabilities {
		id, err := recordIDOf(capability.ID())
		if err != nil || !onlyProposed(capability.Promises()) {
			continue
		}

		signals = append(signals, thread.Signal{
			Kind:    thread.SignalUnshaped,
			Subject: id,
		})
	}

	return signals
}

func onlyProposed(promises []ledger.Promise) bool {
	if len(promises) == 0 {
		return false
	}

	for _, promise := range promises {
		if promise.Status() != ledger.PromiseProposed {
			return false
		}
	}

	return true
}

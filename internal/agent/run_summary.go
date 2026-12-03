package agent

import (
	"context"
	"errors"
)

// runOutcome is the single terminal state of a run. It is logged once, on the
// run_summary event, so a run that stops for any reason is distinguishable
// from one that stopped cleanly.
type runOutcome string

const (
	outcomeOK              runOutcome = "ok"
	outcomeFailed          runOutcome = "failed"
	outcomeError           runOutcome = "error"
	outcomeStopped         runOutcome = "stopped"
	outcomeBudgetExhausted runOutcome = "budget_exhausted"
	outcomeTimeout         runOutcome = "timeout"
)

type runPhase uint8

const (
	phaseRunning runPhase = iota
	phaseStopped
	phaseMalformed
	phaseCompleted
)

func (p runPhase) terminal() bool {
	return p == phaseStopped || p == phaseMalformed || p == phaseCompleted
}

func classifyOutcome(ctx context.Context, err error, exhausted bool, phase runPhase, status TaskStatusOutcome) runOutcome {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return outcomeTimeout
	}
	if err != nil {
		return outcomeError
	}
	if exhausted {
		return outcomeBudgetExhausted
	}
	if phase == phaseMalformed {
		return outcomeError
	}
	if phase == phaseStopped {
		return outcomeStopped
	}
	switch status.CompletedStatus {
	case TaskStatusCompleted:
		return outcomeOK
	case TaskStatusFailed:
		return outcomeFailed
	default:
		return outcomeError
	}
}

// runTotals is the per-run aggregate reported once by the run_summary event.
type runTotals struct {
	Iterations       int
	PromptTokens     int64
	CompletionTokens int64
	ReclaimedTokens  int64
	ToolCalls        int
	ToolFailures     int
}

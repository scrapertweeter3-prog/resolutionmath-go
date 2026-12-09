// Package resolutionmath computes cost per successful resolution for AI
// agents: what one completed task really costs once retries, model
// escalations, and timed-out self-correction loops ride on the same bill.
package resolutionmath

import "errors"

// Attempt is one agent invocation logged against a user task.
type Attempt struct {
	Cost             float64 // input + output + tool call spend for this call
	ResolutionStatus Status  // what this attempt ended in
}

// Status says how an attempt ended.
type Status int

const (
	StatusSuccess Status = iota
	StatusRetry
	StatusEscalation
	StatusToolFailure
	StatusTimeout
)

var (
	ErrNegativeCost   = errors.New("resolutionmath: attempt cost cannot be negative")
	ErrNoSuccesses    = errors.New("resolutionmath: at least one successful resolution required")
	ErrNoAttempts     = errors.New("resolutionmath: at least one attempt required")
)

// CPSR divides total spend across every attempt by the number of successful
// resolutions, the adjusted number finance should see instead of the naive
// spend-over-expected-successes figure.
func CPSR(attempts []Attempt) (float64, error) {
	if len(attempts) == 0 {
		return 0, ErrNoAttempts
	}
	var spend float64
	var successes float64
	for _, a := range attempts {
		if a.Cost < 0 {
			return 0, ErrNegativeCost
		}
		spend += a.Cost
		if a.ResolutionStatus == StatusSuccess {
			successes++
		}
	}
	if successes == 0 {
		return 0, ErrNoSuccesses
	}
	return spend / successes, nil
}

// NaiveCPSR is the number a dashboard usually reports: total spend divided by
// the successes the eval predicted, ignoring everything that went wrong along
// the way. Keeping it next to CPSR is how the gap becomes visible.
func NaiveCPSR(totalSpend, expectedSuccesses float64) (float64, error) {
	if totalSpend < 0 {
		return 0, ErrNegativeCost
	}
	if expectedSuccesses <= 0 {
		return 0, ErrNoSuccesses
	}
	return totalSpend / expectedSuccesses, nil
}

// FailureModes carries per-mode overrun spend: the share of tasks that hit the
// mode times the average extra cost each occurrence adds.
type FailureModes struct {
	RetryShare        float64 // share of tasks triggering at least one retry
	RetryCostEach     float64 // average added spend per retried task
	EscalationShare   float64
	EscalationCostEach float64
	ToolFailureShare  float64
	ToolFailureCostEach float64
	LongContextShare  float64
	LongContextCostEach float64
	SelfCorrectShare  float64
	SelfCorrectCostEach float64
	Tasks             float64 // tasks in the cohort
}

func (f FailureModes) validate() error {
	if f.Tasks <= 0 {
		return ErrNoAttempts
	}
	for _, share := range []float64{f.RetryShare, f.EscalationShare, f.ToolFailureShare,
		f.LongContextShare, f.SelfCorrectShare} {
		if share < 0 || share > 1 {
			return errors.New("resolutionmath: failure-mode shares are fractions of the cohort")
		}
	}
	for _, cost := range []float64{f.RetryCostEach, f.EscalationCostEach, f.ToolFailureCostEach,
		f.LongContextCostEach, f.SelfCorrectCostEach} {
		if cost < 0 {
			return ErrNegativeCost
		}
	}
	return nil
}

// Overrun returns the extra spend the five failure modes add on top of naive
// baseline spend, mode by mode.
func (f FailureModes) Overrun() (float64, float64, float64, float64, float64, error) {
	if err := f.validate(); err != nil {
		return 0, 0, 0, 0, 0, err
	}
	t := f.Tasks
	return t * f.RetryShare * f.RetryCostEach,
		t * f.EscalationShare * f.EscalationCostEach,
		t * f.ToolFailureShare * f.ToolFailureCostEach,
		t * f.LongContextShare * f.LongContextCostEach,
		t * f.SelfCorrectShare * f.SelfCorrectCostEach,
		nil
}

// AdjustedCPSR applies the five failure modes to a baseline: it returns
// adjusted cost per successful resolution together with the naive figure the
// cohort would have reported, so the caller sees both ends of the gap.
func (f FailureModes) AdjustedCPSR(baselineCostEach, expectedSuccesses float64) (float64, float64, error) {
	if baselineCostEach < 0 {
		return 0, 0, ErrNegativeCost
	}
	if expectedSuccesses <= 0 {
		return 0, 0, ErrNoSuccesses
	}
	if err := f.validate(); err != nil {
		return 0, 0, err
	}
	r, e, tf, lc, sc, err := f.Overrun()
	if err != nil {
		return 0, 0, err
	}
	adjusted := f.Tasks*baselineCostEach + r + e + tf + lc + sc
	adjustedCPSR := adjusted / expectedSuccesses
	naive, err := NaiveCPSR(f.Tasks*baselineCostEach, expectedSuccesses)
	if err != nil {
		return 0, 0, err
	}
	return adjustedCPSR, naive, nil
}

// HumanBenchmark converts a fully loaded hourly wage and tickets handled per
// hour into the cost per resolved ticket the agent has to beat.
func HumanBenchmark(hourlyWage, ticketsPerHour float64) (float64, error) {
	if hourlyWage < 0 || ticketsPerHour <= 0 {
		return 0, ErrNoSuccesses
	}
	return hourlyWage / ticketsPerHour, nil
}

// Verdict is the go/no-go call at one point of the sensitivity band.
type Verdict int

const (
	AgentWins Verdict = iota
	NeedsIteration
	AgentLoses
)

// Compare calls the break-even: beats the human benchmark outright, only wins
// in the best case, or loses outright.
func Compare(adjustedCPSR, humanCostPerTicket float64) Verdict {
	switch {
	case adjustedCPSR < humanCostPerTicket:
		return AgentWins
	case adjustedCPSR == humanCostPerTicket:
		return NeedsIteration
	default:
		return AgentLoses
	}
}

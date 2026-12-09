package resolutionmath

import "testing"

// articleCohort mirrors the worked example: 1,000 tickets at $0.06 baseline
// each, five failure modes stacked on top, roughly 950 successes.
func articleCohort() []Attempt {
	attempts := make([]Attempt, 0, 1000+150+80+50+30+20)
	for i := 0; i < 1000; i++ {
		// about 950 of the 1,000 tickets actually resolve; the other 50
		// time out but still spend the baseline $0.06.
		status := StatusSuccess
		if i >= 950 {
			status = StatusTimeout
		}
		attempts = append(attempts, Attempt{Cost: 0.06, ResolutionStatus: status})
	}
	for i := 0; i < 150; i++ {
		attempts = append(attempts, Attempt{Cost: 0.18, ResolutionStatus: StatusRetry})
	}
	for i := 0; i < 80; i++ {
		attempts = append(attempts, Attempt{Cost: 0.30, ResolutionStatus: StatusEscalation})
	}
	for i := 0; i < 50; i++ {
		attempts = append(attempts, Attempt{Cost: 0.12, ResolutionStatus: StatusToolFailure})
	}
	for i := 0; i < 30; i++ {
		attempts = append(attempts, Attempt{Cost: 0.40, ResolutionStatus: StatusTimeout})
	}
	for i := 0; i < 20; i++ {
		attempts = append(attempts, Attempt{Cost: 0.50, ResolutionStatus: StatusTimeout})
	}
	return attempts
}

func TestArticleCohort(t *testing.T) {
	got, err := CPSR(articleCohort())
	if err != nil {
		t.Fatal(err)
	}
	if got < 0.1462 || got > 0.1464 {
		t.Fatalf("CPSR = %v, want about 0.146", got)
	}
}

func TestNaiveCPSR(t *testing.T) {
	got, err := NaiveCPSR(60, 950)
	if err != nil {
		t.Fatal(err)
	}
	if got < 0.0631 || got > 0.0633 {
		t.Fatalf("naive = %v, want about 0.063", got)
	}
}

func TestAdjustedCPSR(t *testing.T) {
	f := FailureModes{
		RetryShare: 0.15, RetryCostEach: 0.18,
		EscalationShare: 0.08, EscalationCostEach: 0.30,
		ToolFailureShare: 0.05, ToolFailureCostEach: 0.12,
		LongContextShare: 0.03, LongContextCostEach: 0.40,
		SelfCorrectShare: 0.02, SelfCorrectCostEach: 0.50,
		Tasks: 1000,
	}
	adjusted, naive, err := f.AdjustedCPSR(0.06, 950)
	if err != nil {
		t.Fatal(err)
	}
	if adjusted < 0.1462 || adjusted > 0.1464 {
		t.Fatalf("adjusted = %v, want about 0.146", adjusted)
	}
	if naive < 0.0631 || naive > 0.0633 {
		t.Fatalf("naive = %v, want about 0.063", naive)
	}
	if adjusted/naive < 2.3 || adjusted/naive > 2.34 {
		t.Fatalf("gap ratio = %v, want about 2.3x", adjusted/naive)
	}
}

func TestHumanBenchmark(t *testing.T) {
	got, err := HumanBenchmark(35, 10)
	if err != nil {
		t.Fatal(err)
	}
	if got != 3.5 {
		t.Fatalf("benchmark = %v, want 3.5", got)
	}
}

func TestCompare(t *testing.T) {
	if Compare(0.146, 3.5) != AgentWins {
		t.Fatal("0.146 vs 3.5 should win")
	}
	if Compare(4.20, 3.5) != AgentLoses {
		t.Fatal("4.20 vs 3.5 should lose")
	}
}

func TestErrors(t *testing.T) {
	if _, err := CPSR(nil); err != ErrNoAttempts {
		t.Fatalf("want ErrNoAttempts, got %v", err)
	}
	if _, err := CPSR([]Attempt{{Cost: 1, ResolutionStatus: StatusRetry}}); err != ErrNoSuccesses {
		t.Fatalf("want ErrNoSuccesses, got %v", err)
	}
	if _, err := CPSR([]Attempt{{Cost: -1, ResolutionStatus: StatusSuccess}}); err != ErrNegativeCost {
		t.Fatalf("want ErrNegativeCost, got %v", err)
	}
	if _, err := NaiveCPSR(10, 0); err != ErrNoSuccesses {
		t.Fatalf("want ErrNoSuccesses, got %v", err)
	}
	f := FailureModes{RetryShare: 1.5, Tasks: 10}
	if _, _, err := f.AdjustedCPSR(0.06, 950); err == nil {
		t.Fatal("want share validation error")
	}
}

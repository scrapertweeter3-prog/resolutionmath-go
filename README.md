# resolutionmath-go

Cost per successful resolution for AI agents, in Go: what one completed task
really costs once retries, model escalations, tool failures, long-context
edge cases, and timed-out self-correction loops ride on the same bill.

The library re-implements the worked example from ["AI Agent Cost Per
Resolution Decides If It Ships"](https://pastagi.com/engineering/cost-per-successful-resolution-ai-agent/)
on [Pastagi](https://pastagi.com/): a cohort that looks like $0.063 per
success on the dashboard lands at $0.146 per success, a 2.3x gap, after the
five failure modes are priced in.

The same cost discipline powers the [Flat Rate Dev](https://poketdev.com/)
cost-per-use tools.

## Usage

```go
attempts := []resolutionmath.Attempt{
    {Cost: 0.06, ResolutionStatus: resolutionmath.StatusSuccess},
    {Cost: 0.18, ResolutionStatus: resolutionmath.StatusRetry},
    {Cost: 0.30, ResolutionStatus: resolutionmath.StatusEscalation},
}
cpsr, _ := resolutionmath.CPSR(attempts)

f := resolutionmath.FailureModes{
    RetryShare: 0.15, RetryCostEach: 0.18,
    EscalationShare: 0.08, EscalationCostEach: 0.30,
    Tasks: 1000,
}
adjusted, naive, _ := f.AdjustedCPSR(0.06, 950) // 0.146 vs 0.063
human, _ := resolutionmath.HumanBenchmark(35, 10)
verdict := resolutionmath.Compare(adjusted, human) // AgentWins
```

## API

- `CPSR(attempts)`: total spend across every attempt divided by successful resolutions
- `NaiveCPSR(totalSpend, expectedSuccesses)`: the dashboard number, kept next to the real one
- `FailureModes.AdjustedCPSR(baselineCostEach, expectedSuccesses)`: both figures with the five failure modes priced in
- `HumanBenchmark(hourlyWage, ticketsPerHour)`: the fully loaded cost per resolved ticket to beat
- `Compare(adjustedCPSR, humanCostPerTicket)`: wins outright, needs iteration, or loses outright

## Article cohort, verified

| Mode | Affected tickets | Additional spend |
| --- | --- | --- |
| Baseline (1,000 at $0.06) | - | $60 |
| Retry inflation | 150 | $27 |
| Escalation to larger model | 80 | $24 |
| Tool-call failures | 50 | $6 |
| Long-context edge cases | 30 | $12 |
| Non-converging self-correction | 20 | $10 |

Naive $0.063 per success, adjusted $0.146 per success, human benchmark $3.50.

MIT (c) Poket Dev LLC. Part of the Flat Rate Dev tool family.

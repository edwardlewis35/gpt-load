package accessquota

import (
	"testing"
	"time"
)

func TestRuntimeAlignsPeriodicWindowsToConfiguredStart(t *testing.T) {
	runtime := NewRuntime()
	anchor := time.Date(2026, time.August, 20, 0, 0, 0, 0, time.UTC)
	if err := runtime.Reconcile(map[uint][]Rule{1: {{
		ID: 70, Revision: 1, Kind: KindPeriodic, LimitNanoUSD: 20,
		PeriodSeconds: 24 * 60 * 60, PeriodStartAtMS: anchor.UnixMilli(),
	}}}); err != nil {
		t.Fatal(err)
	}

	firstAdmit := anchor.Add(10 * time.Hour)
	ticket, decision := runtime.Admit(1, firstAdmit)
	if !decision.Allowed || len(ticket.Rules) != 1 {
		t.Fatalf("Admit() = ticket %#v decision %#v", ticket, decision)
	}
	view := ruleViewByID(t, runtime.Snapshot(1, firstAdmit).Rules, 70)
	if view.WindowStartedAtMS == nil || *view.WindowStartedAtMS != anchor.UnixMilli() ||
		view.WindowEndsAtMS == nil || *view.WindowEndsAtMS != anchor.Add(24*time.Hour).UnixMilli() {
		t.Fatalf("anchored window = %#v", view)
	}
	runtime.Complete(ticket, 20)
	decision = runtime.Check(1, firstAdmit.Add(time.Hour))
	if decision.Allowed || decision.NextAvailableAtMS == nil ||
		*decision.NextAvailableAtMS != anchor.Add(24*time.Hour).UnixMilli() {
		t.Fatalf("Check(exhausted) = %#v", decision)
	}

	// 下一周期从锚点对齐，而不是从请求时刻开始。
	nextAdmit := anchor.Add(30 * time.Hour)
	nextTicket, decision := runtime.Admit(1, nextAdmit)
	if !decision.Allowed || len(nextTicket.Rules) != 1 {
		t.Fatalf("next Admit() = ticket %#v decision %#v", nextTicket, decision)
	}
	view = ruleViewByID(t, runtime.Snapshot(1, nextAdmit).Rules, 70)
	if view.WindowStartedAtMS == nil || *view.WindowStartedAtMS != anchor.Add(24*time.Hour).UnixMilli() ||
		view.WindowEndsAtMS == nil || *view.WindowEndsAtMS != anchor.Add(48*time.Hour).UnixMilli() ||
		view.UsedNanoUSD != 0 {
		t.Fatalf("aligned next window = %#v", view)
	}
	runtime.Complete(nextTicket, 3)
	// 旧窗口的票据不能再记入新窗口。
	runtime.Complete(ticket, 5)
	view = ruleViewByID(t, runtime.Snapshot(1, nextAdmit).Rules, 70)
	if view.UsedNanoUSD != 3 {
		t.Fatalf("new window used = %d, want 3", view.UsedNanoUSD)
	}

	// 跳过多个空周期后窗口仍与锚点对齐。
	later := anchor.Add(3*24*time.Hour + 5*time.Hour)
	laterTicket, decision := runtime.Admit(1, later)
	if !decision.Allowed || len(laterTicket.Rules) != 1 {
		t.Fatalf("later Admit() = ticket %#v decision %#v", laterTicket, decision)
	}
	view = ruleViewByID(t, runtime.Snapshot(1, later).Rules, 70)
	if view.WindowStartedAtMS == nil || *view.WindowStartedAtMS != anchor.Add(3*24*time.Hour).UnixMilli() ||
		view.WindowEndsAtMS == nil || *view.WindowEndsAtMS != anchor.Add(4*24*time.Hour).UnixMilli() {
		t.Fatalf("later window = %#v", view)
	}
}

func TestRuntimeDefersAnchoredPeriodUntilConfiguredStart(t *testing.T) {
	runtime := NewRuntime()
	anchor := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)
	if err := runtime.Reconcile(map[uint][]Rule{1: {{
		ID: 71, Revision: 1, Kind: KindPeriodic, LimitNanoUSD: 10,
		PeriodSeconds: 3600, PeriodStartAtMS: anchor.UnixMilli(),
	}}}); err != nil {
		t.Fatal(err)
	}
	before := anchor.Add(-time.Minute)
	view := ruleViewByID(t, runtime.Snapshot(1, before).Rules, 71)
	if view.Status != RuleStatusInactive || view.RemainingNanoUSD != 10 || view.WindowStartedAtMS != nil {
		t.Fatalf("before-start view = %#v", view)
	}
	ticket, decision := runtime.Admit(1, before)
	if !decision.Allowed || len(ticket.Rules) != 0 {
		t.Fatalf("before-start Admit() = ticket %#v decision %#v", ticket, decision)
	}
	runtime.Complete(ticket, 99)
	if used := ruleViewByID(t, runtime.Snapshot(1, before).Rules, 71).UsedNanoUSD; used != 0 {
		t.Fatalf("before-start used = %d, want 0", used)
	}

	atStart, decision := runtime.Admit(1, anchor)
	if !decision.Allowed || len(atStart.Rules) != 1 {
		t.Fatalf("at-start Admit() = ticket %#v decision %#v", atStart, decision)
	}
	view = ruleViewByID(t, runtime.Snapshot(1, anchor).Rules, 71)
	if view.Status != RuleStatusAvailable || view.WindowStartedAtMS == nil ||
		*view.WindowStartedAtMS != anchor.UnixMilli() ||
		view.WindowEndsAtMS == nil || *view.WindowEndsAtMS != anchor.Add(time.Hour).UnixMilli() {
		t.Fatalf("at-start view = %#v", view)
	}
	runtime.Complete(atStart, 4)
	if used := ruleViewByID(t, runtime.Snapshot(1, anchor).Rules, 71).UsedNanoUSD; used != 4 {
		t.Fatalf("at-start used = %d, want 4", used)
	}
}

func TestRuntimeRejectsInvalidPeriodStarts(t *testing.T) {
	for name, rule := range map[string]Rule{
		"total with start":   {ID: 72, Revision: 1, Kind: KindTotal, LimitNanoUSD: 10, PeriodStartAtMS: 1},
		"negative start":     {ID: 72, Revision: 1, Kind: KindPeriodic, LimitNanoUSD: 10, PeriodSeconds: 60, PeriodStartAtMS: -1},
		"start out of range": {ID: 72, Revision: 1, Kind: KindPeriodic, LimitNanoUSD: 10, PeriodSeconds: 60, PeriodStartAtMS: MaxPeriodStartAtMS + 1},
	} {
		t.Run(name, func(t *testing.T) {
			runtime := NewRuntime()
			if err := runtime.Reconcile(map[uint][]Rule{1: {rule}}); err == nil {
				t.Fatalf("Reconcile() error = nil for %#v", rule)
			}
		})
	}
}

func TestRuntimeReconcileDetectsPeriodStartChangeWithoutRevision(t *testing.T) {
	runtime := NewRuntime()
	rule := Rule{ID: 73, Revision: 1, Kind: KindPeriodic, LimitNanoUSD: 10, PeriodSeconds: 60, PeriodStartAtMS: 1000}
	if err := runtime.Reconcile(map[uint][]Rule{1: {rule}}); err != nil {
		t.Fatal(err)
	}
	rule.PeriodStartAtMS = 2000
	if err := runtime.Reconcile(map[uint][]Rule{1: {rule}}); err == nil {
		t.Fatal("Reconcile() error = nil after period start changed without revision")
	}
}

func TestRuntimeRestoreRequiresAlignedAnchoredWindow(t *testing.T) {
	anchor := time.Date(2026, time.August, 20, 0, 0, 0, 0, time.UTC)
	periodMS := int64(60_000)
	rule := Rule{ID: 74, Revision: 1, Kind: KindPeriodic, LimitNanoUSD: 10,
		PeriodSeconds: 60, PeriodStartAtMS: anchor.UnixMilli()}
	state := RestoredState{
		AccessKeyID: 1, RuleID: 74, RuleRevision: 1, UsedNanoUSD: 3,
		WindowStartedAtMS: ptrInt64(anchor.Add(2 * time.Minute).UnixMilli()),
		WindowEndsAtMS:    ptrInt64(anchor.Add(2*time.Minute).UnixMilli() + periodMS),
		WindowGeneration:  1, SnapshotVersion: 1,
	}
	runtime := NewRuntime()
	if err := runtime.Restore([]RestoredState{state}); err != nil {
		t.Fatal(err)
	}
	if err := runtime.Reconcile(map[uint][]Rule{1: {rule}}); err != nil {
		t.Fatalf("Reconcile(aligned anchor state) error = %v", err)
	}

	unaligned := state
	unaligned.WindowStartedAtMS = ptrInt64(anchor.Add(30 * time.Second).UnixMilli())
	unaligned.WindowEndsAtMS = ptrInt64(anchor.Add(30*time.Second).UnixMilli() + periodMS)
	runtime = NewRuntime()
	if err := runtime.Restore([]RestoredState{unaligned}); err != nil {
		t.Fatal(err)
	}
	if err := runtime.Reconcile(map[uint][]Rule{1: {rule}}); err == nil {
		t.Fatal("Reconcile() error = nil for unaligned anchored window")
	}
}

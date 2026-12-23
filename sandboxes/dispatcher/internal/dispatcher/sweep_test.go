package dispatcher

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	"github.com/anthropics/anthropic-cli/sandboxes/dispatcher/internal/cmaapi"
	"github.com/anthropics/anthropic-cli/sandboxes/dispatcher/internal/sandbox"
	"github.com/anthropics/anthropic-cli/sandboxes/dispatcher/internal/workitem"
)

func TestSweepRetention(t *testing.T) {
	sessions := fakeSessions{
		"session_old": cmaapi.SessionAlive, "session_new": cmaapi.SessionAlive, "session_unstamped": cmaapi.SessionAlive,
		"session_running": cmaapi.SessionAlive, "session_running_ended": cmaapi.SessionEnded, "session_gone": cmaapi.SessionGone,
		"session_running_archived": cmaapi.SessionArchived,
		"session_inflight":         cmaapi.SessionGone, "session_just_stamped": cmaapi.SessionAlive,
	}
	d, _, sandboxes := newDispatcher(t, sessions)
	d.Options.Retention = 24 * time.Hour
	d.inflight["session_inflight"] = struct{}{}
	now := d.Now()
	running := map[string]bool{"session_running": true, "session_running_ended": true, "session_running_archived": true}
	for id, lastActive := range map[string]time.Time{
		"session_old":              now.Add(-48 * time.Hour),
		"session_new":              now.Add(-time.Hour),
		"session_unstamped":        {},
		"session_running":          now.Add(-48 * time.Hour),
		"session_running_ended":    now,
		"session_running_archived": now,
		"session_gone":             now,
		"session_inflight":         now.Add(-48 * time.Hour),
		"session_just_stamped":     now.Add(-48 * time.Hour),
	} {
		claim, _ := sandboxes.EnsureClaim(context.Background(), id)
		claim.LastActive = lastActive
		sandboxes.sandboxes[claim.SandboxName] = &sandbox.Sandbox{Name: claim.SandboxName, Suspended: !running[id]}
	}
	// An exit report that stamps and suspends after the sweep listed the claims.
	sandboxes.onSandboxOf = func(claim *sandbox.SandboxClaim) {
		if claim.SessionID == "session_just_stamped" {
			claim.LastActive = now
		}
	}
	if err := d.Sweep(context.Background()); err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{sandbox.ClaimName("session_old"): true, sandbox.ClaimName("session_gone"): true, sandbox.ClaimName("session_running_ended"): true, sandbox.ClaimName("session_running_archived"): true}
	if len(sandboxes.deleted) != len(want) {
		t.Fatalf("deleted = %v, want %v", sandboxes.deleted, want)
	}
	for _, name := range sandboxes.deleted {
		if !want[name] {
			t.Errorf("deleted %s unexpectedly", name)
		}
	}
}

func TestSweepResolvesAReplacedPodTheWatchMissed(t *testing.T) {
	d, _, sandboxes := newDispatcher(t, fakeSessions{"session_1": cmaapi.SessionAlive})
	claim, _ := sandboxes.EnsureClaim(context.Background(), "session_1")
	pod := sandboxes.runningPod(claim, corev1.ContainerStatus{})
	d.watchHandoff(handoff{claim: *claim, sb: sandboxes.sandboxes[claim.SandboxName], podUID: "the-old-pod"})
	if err := d.Sweep(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(sandboxes.suspended) != 1 || sandboxes.suspended[0] != claim.SandboxName || len(d.watchedHandoffs()) != 0 {
		t.Errorf("the sweep must resolve %s in place of the old pod and suspend the sandbox: suspended = %v", pod.Name, sandboxes.suspended)
	}
}

func TestDeletingAClaimForgetsTheSession(t *testing.T) {
	d, _, sandboxes := newDispatcher(t, fakeSessions{"session_1": cmaapi.SessionGone})
	claim, _ := sandboxes.EnsureClaim(context.Background(), "session_1")
	d.watchHandoff(handoff{claim: *claim, sb: &sandbox.Sandbox{Name: claim.SandboxName}, podUID: "p"})
	d.workItems.Put("p", workitem.SessionWorkItem{SessionID: "session_1", WorkID: "work_1"})
	_, _ = d.workItems.Collect("p", func(workitem.SessionWorkItem) error { return nil })
	if err := d.Sweep(context.Background()); err != nil {
		t.Fatal(err)
	}
	_, handed := d.workItems.HandedWork("session_1")
	if len(d.watchedHandoffs()) != 0 || handed || len(sandboxes.deleted) != 1 {
		t.Errorf("watched = %v, handed = %v, deleted = %v", d.watchedHandoffs(), handed, sandboxes.deleted)
	}
}

func TestAClaimDeletedOutOfBandForgetsTheSession(t *testing.T) {
	d, _, sandboxes := newDispatcher(t, fakeSessions{"session_1": cmaapi.SessionAlive})
	claim, _ := sandboxes.EnsureClaim(context.Background(), "session_1")
	d.watchHandoff(handoff{claim: *claim, sb: &sandbox.Sandbox{Name: claim.SandboxName}, podUID: "p"})
	d.workItems.Put("p", workitem.SessionWorkItem{SessionID: "session_1", WorkID: "work_1"})
	_, _ = d.workItems.Collect("p", func(workitem.SessionWorkItem) error { return nil })
	// An operator deletes the claim; the dispatcher only finds it gone.
	delete(sandboxes.claims, claim.Name)
	if err := d.Sweep(context.Background()); err != nil {
		t.Fatal(err)
	}
	_, handed := d.workItems.HandedWork("session_1")
	if len(d.watchedHandoffs()) != 0 || handed || len(sandboxes.deleted) != 0 {
		t.Errorf("watched = %v, handed = %v, deleted = %v", d.watchedHandoffs(), handed, sandboxes.deleted)
	}
}

func TestSweepKeepsTheWatchOfAClaimCreatedAfterItsListing(t *testing.T) {
	d, _, sandboxes := newDispatcher(t, fakeSessions{"session_old": cmaapi.SessionAlive, "session_new": cmaapi.SessionAlive})
	d.Options.Retention = time.Hour
	old, _ := sandboxes.EnsureClaim(context.Background(), "session_old")
	sandboxes.runningPod(old, corev1.ContainerStatus{})
	d.watchHandoff(handoff{claim: sandbox.SandboxClaim{Name: sandbox.ClaimName("session_deleted"), SessionID: "session_deleted"}, sb: &sandbox.Sandbox{Name: "sb-deleted"}, podUID: "p-deleted"})
	newName := sandbox.ClaimName("session_new")
	sandboxes.onSandboxOf = func(*sandbox.SandboxClaim) {
		if _, ok := sandboxes.claims[newName]; ok {
			return
		}
		claim := &sandbox.SandboxClaim{Name: newName, SessionID: "session_new", SandboxName: "sb-" + newName}
		sandboxes.claims[newName] = claim
		d.watchHandoff(handoff{claim: *claim, sb: &sandbox.Sandbox{Name: claim.SandboxName}, podUID: "p-new"})
	}
	if err := d.Sweep(context.Background()); err != nil {
		t.Fatal(err)
	}
	watched := d.watchedHandoffs()
	if _, ok := watched["session_new"]; !ok {
		t.Error("a session handed off during the sweep must stay watched")
	}
	if _, ok := watched["session_deleted"]; ok {
		t.Error("a session whose claim is gone must be forgotten")
	}
}

// A proxy in front of the API that has no route to the server answers every
// request 404 with a page of its own. The sessions are still alive, so neither
// the start-up pass nor the sweep deletes a sandbox on that answer.
func TestAProxys404DeletesNoSandbox(t *testing.T) {
	// Given: two claimed sessions, and a CMA API client whose every request a
	// proxy answers 404.
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, "404 page not found\n")
	}))
	t.Cleanup(proxy.Close)
	d, _, sandboxes := newDispatcher(t, nil)
	d.sessions = cmaapi.New(proxy.URL, "env_1", "key-1", hangAfter)
	for _, id := range []string{"session_1", "session_2"} {
		_, _ = sandboxes.EnsureClaim(context.Background(), id)
	}

	// When: the dispatcher reconciles and then sweeps.
	if err := d.Reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := d.Sweep(context.Background()); err != nil {
		t.Fatal(err)
	}

	// Then: both claims are kept.
	if len(sandboxes.deleted) != 0 {
		t.Errorf("deleted = %v, want none", sandboxes.deleted)
	}
}

// readyPod gives the fake a running pod for the session's claim, ready since
// readySince, and returns the claim and the pod.
func readyPod(sandboxes *fakeSandboxes, sessionID string, readySince time.Time) (*sandbox.SandboxClaim, *corev1.Pod) {
	claim, _ := sandboxes.EnsureClaim(context.Background(), sessionID)
	pod := sandboxes.runningPod(claim, corev1.ContainerStatus{State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}}})
	pod.Status.Conditions = []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionTrue, LastTransitionTime: metav1.NewTime(readySince)}}
	return claim, pod
}

func requireSuspended(t *testing.T, sandboxes *fakeSandboxes, sessionIDs ...string) {
	t.Helper()
	want := map[string]bool{}
	for _, id := range sessionIDs {
		want["sb-"+sandbox.ClaimName(id)] = true
	}
	if len(sandboxes.suspended) != len(want) {
		t.Fatalf("suspended = %v, want %v", sandboxes.suspended, want)
	}
	for _, name := range sandboxes.suspended {
		if !want[name] {
			t.Errorf("suspended %s unexpectedly", name)
		}
	}
}

func TestSweepSuspendsASandboxItsSessionWasNeverHandedTo(t *testing.T) {
	sessions := fakeSessions{}
	ids := []string{"session_orphan", "session_handed", "session_young", "session_unready", "session_handed_since_listing", "session_resumed", "session_ended", "session_archived"}
	for _, id := range ids {
		sessions[id] = cmaapi.SessionAlive
	}
	sessions["session_ended"] = cmaapi.SessionEnded
	sessions["session_archived"] = cmaapi.SessionArchived
	d, _, sandboxes := newDispatcher(t, sessions)
	d.Options.HandoffWait = time.Minute
	d.Options.NeverHandedOffAfter = 30 * time.Minute
	now := d.Now()
	for _, id := range ids {
		readySince := now.Add(-time.Hour)
		if id == "session_young" {
			readySince = now.Add(-29 * time.Minute)
		}
		claim, pod := readyPod(sandboxes, id, readySince)
		switch id {
		case "session_unready":
			pod.Status.Conditions[0].Status = corev1.ConditionFalse
		case "session_handed":
			claim.HandoffPodUID = pod.UID
		case "session_resumed":
			// Handed to the pod before a suspend; the resumed pod never got the session.
			claim.HandoffPodUID = "pod-from-before-the-suspend"
		}
	}
	// A handoff that records itself after the sweep listed the claims.
	sandboxes.onSandboxOf = func(claim *sandbox.SandboxClaim) {
		if claim.SessionID == "session_handed_since_listing" {
			claim.HandoffPodUID = types.UID("pod-" + claim.Name)
		}
	}
	if err := d.Sweep(context.Background()); err != nil {
		t.Fatal(err)
	}
	requireSuspended(t, sandboxes, "session_orphan", "session_resumed")
	wantDeleted := map[string]bool{sandbox.ClaimName("session_ended"): true, sandbox.ClaimName("session_archived"): true}
	if len(sandboxes.deleted) != len(wantDeleted) || !wantDeleted[sandboxes.deleted[0]] || !wantDeleted[sandboxes.deleted[1]] {
		t.Errorf("deleted = %v, want only the ended and the archived sessions' claims", sandboxes.deleted)
	}
	if got := sandboxes.claims[sandbox.ClaimName("session_orphan")].LastActive; !got.Equal(now) {
		t.Errorf("orphan's last-active = %v, want %v so retention can reap it", got, now)
	}
}

// With NeverHandedOffAfter unset, the default, the sweep suspends nothing.
func TestSweepLeavesASandboxNeverHandedToWhenTheRuleIsOff(t *testing.T) {
	d, _, sandboxes := newDispatcher(t, fakeSessions{"session_orphan": cmaapi.SessionAlive})
	readyPod(sandboxes, "session_orphan", d.Now().Add(-24*time.Hour))
	if err := d.Sweep(context.Background()); err != nil {
		t.Fatal(err)
	}
	requireSuspended(t, sandboxes)
}

// A warm-pool pod was ready long before its session claimed it; the wait
// counts from the claim's creation.
func TestSweepCountsAWarmPodsWaitFromItsClaim(t *testing.T) {
	d, _, sandboxes := newDispatcher(t, fakeSessions{"session_fresh": cmaapi.SessionAlive, "session_stale": cmaapi.SessionAlive})
	d.Options.NeverHandedOffAfter = 30 * time.Minute
	now := d.Now()
	fresh, _ := readyPod(sandboxes, "session_fresh", now.Add(-3*time.Hour))
	fresh.CreatedAt = now.Add(-5 * time.Minute)
	stale, _ := readyPod(sandboxes, "session_stale", now.Add(-3*time.Hour))
	stale.CreatedAt = now.Add(-time.Hour)
	if err := d.Sweep(context.Background()); err != nil {
		t.Fatal(err)
	}
	requireSuspended(t, sandboxes, "session_stale")
}

// While the poll loop cannot take work (every handoff slot busy, a failed
// poll, a restart), a work item still owed to the session can come long after
// its pod is ready; the wait counts from the last such moment.
func TestSweepCountsTheWaitFromTheLastTimeTheDispatcherCouldNotTakeWork(t *testing.T) {
	for name, tc := range map[string]struct {
		full      bool
		freedAgo  time.Duration
		failedAgo time.Duration
		suspended bool
	}{
		"slots full now":             {full: true, suspended: false},
		"slots freed 10 minutes ago": {freedAgo: 10 * time.Minute, suspended: false},
		"slots freed 2 hours ago":    {freedAgo: 2 * time.Hour, suspended: true},
		"poll failed 10 minutes ago": {failedAgo: 10 * time.Minute, suspended: false},
		"poll failed 2 hours ago":    {failedAgo: 2 * time.Hour, suspended: true},
		"never blocked":              {suspended: true},
	} {
		t.Run(name, func(t *testing.T) {
			d, _, sandboxes := newDispatcher(t, fakeSessions{"session_orphan": cmaapi.SessionAlive})
			d.Options.NeverHandedOffAfter = 30 * time.Minute
			now := d.Now()
			readyPod(sandboxes, "session_orphan", now.Add(-3*time.Hour))
			at := func(ago time.Duration, f func()) {
				d.Now = func() time.Time { return now.Add(-ago) }
				f()
				d.Now = func() time.Time { return now }
			}
			if tc.freedAgo > 0 {
				at(tc.freedAgo, func() { d.setSlotsFull(true); d.setSlotsFull(false) })
			}
			if tc.failedAgo > 0 {
				at(tc.failedAgo, d.markBlocked)
			}
			if tc.full {
				d.setSlotsFull(true)
			}
			if err := d.Sweep(context.Background()); err != nil {
				t.Fatal(err)
			}
			if tc.suspended {
				requireSuspended(t, sandboxes, "session_orphan")
			} else {
				requireSuspended(t, sandboxes)
			}
		})
	}
}

// tickingClock is a Now that moves one second on each read.
func tickingClock() func() time.Time {
	var ticks atomic.Int64
	base := time.Date(2026, 9, 3, 12, 0, 0, 0, time.UTC)
	return func() time.Time { return base.Add(time.Duration(ticks.Add(1)) * time.Second) }
}

// The poll loop records when it starts, marks the slots full while it waits
// for one, and records when one frees.
func TestPollLoopRecordsWhenTheHandoffSlotsAreFull(t *testing.T) {
	d, _, sandboxes := newDispatcher(t, fakeSessions{"session_1": cmaapi.SessionAlive})
	d.Now = tickingClock()
	d.Options.MaxConcurrentHandoffs = 1
	d.Options.HandoffWait = 300 * time.Millisecond
	sandboxes.podReady = false // the handoff holds its slot until HandoffWait runs out
	d.queue = &oneItemQueue{item: &cmaapi.WorkItem{ID: "work_1", SessionID: "session_1"}}
	stop := runPollLoop(d)
	defer stop()
	waitFor(t, "the slots to be full", func() bool {
		d.mu.Lock()
		defer d.mu.Unlock()
		return d.slotsFull
	})
	d.mu.Lock()
	started := d.blockedAt
	d.mu.Unlock()
	if started.IsZero() {
		t.Error("the poll loop's start was not recorded")
	}
	waitFor(t, "a slot to free", func() bool {
		d.mu.Lock()
		defer d.mu.Unlock()
		return !d.slotsFull && d.blockedAt.After(started)
	})
}

// A failed poll takes no work, so it counts as a moment the dispatcher could
// not take work.
func TestPollLoopRecordsAFailedPoll(t *testing.T) {
	d, _, _ := newDispatcher(t, fakeSessions{})
	d.Now = tickingClock()
	queue := &failingQueue{entered: make(chan struct{}), release: make(chan struct{})}
	d.queue = queue
	stop := runPollLoop(d)
	defer stop()
	<-queue.entered // the loop has started and is in its first poll
	started := d.lastBlocked()
	close(queue.release)
	waitFor(t, "the failed poll to be recorded", func() bool { return d.lastBlocked().After(started) })
}

func runPollLoop(d *Dispatcher) (stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		d.pollLoop(ctx)
	}()
	return func() {
		cancel()
		<-done
	}
}

// failingQueue fails every poll; the first waits for release, after
// signalling entered.
type failingQueue struct {
	fakeQueue
	once    sync.Once
	entered chan struct{}
	release chan struct{}
}

func (q *failingQueue) Poll(ctx context.Context, _ string, _ time.Duration) (*cmaapi.WorkItem, error) {
	q.once.Do(func() { close(q.entered) })
	select {
	case <-q.release:
	case <-ctx.Done():
	}
	return nil, errors.New("queue unavailable")
}

// oneItemQueue hands out its item once and nothing after.
type oneItemQueue struct {
	fakeQueue
	mu   sync.Mutex
	item *cmaapi.WorkItem
}

func (q *oneItemQueue) Poll(context.Context, string, time.Duration) (*cmaapi.WorkItem, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	item := q.item
	q.item = nil
	return item, nil
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(hangAfter)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(time.Millisecond)
	}
}

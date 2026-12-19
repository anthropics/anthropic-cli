package dispatcher

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"

	"github.com/anthropics/anthropic-cli/sandboxes/dispatcher/internal/cmaapi"
	"github.com/anthropics/anthropic-cli/sandboxes/dispatcher/internal/workitem"
)

func TestHandleCountsRestartsFromTheHandoffOn(t *testing.T) {
	d, _, sandboxes := newDispatcher(t, fakeSessions{"session_1": cmaapi.SessionAlive})
	claim, _ := sandboxes.EnsureClaim(context.Background(), "session_1")
	pod := sandboxes.runningPod(claim, corev1.ContainerStatus{State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}}})
	done := make(chan error, 1)
	go func() { done <- d.Handle(context.Background(), &cmaapi.WorkItem{ID: "work_1", SessionID: "session_1"}) }()
	awaitHandoffRecorded(t, d, pod.UID, done)
	// The worker restarted while it waited for its token.
	sandboxes.mu.Lock()
	pod.Status.ContainerStatuses[0].RestartCount = 1
	sandboxes.mu.Unlock()
	collectWhenPending(t, d, pod.UID, done)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	d.PodChanged(context.Background(), pod)
	if len(sandboxes.suspended) != 0 {
		t.Errorf("a restart before the collection must not count as an exit: suspended = %v", sandboxes.suspended)
	}
}

func TestARestartBeforeTheCollectionKeepsTheAssignment(t *testing.T) {
	d, queue, sandboxes := newDispatcher(t, fakeSessions{"session_1": cmaapi.SessionAlive})
	claim, _ := sandboxes.EnsureClaim(context.Background(), "session_1")
	pod := sandboxes.runningPod(claim, corev1.ContainerStatus{State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}}})
	// The pod's first request cannot be confirmed: its ack does not reach the API.
	queue.mu.Lock()
	queue.ackFailures = 1
	queue.mu.Unlock()
	done := make(chan error, 1)
	go func() { done <- d.Handle(context.Background(), &cmaapi.WorkItem{ID: "work_1", SessionID: "session_1"}) }()
	if status, err := askUntilPending(t, d, pod.UID, done); status != workitem.Unconfirmed || err == nil {
		t.Fatalf("a request whose ack failed came to status %v, err = %v; want Unconfirmed and the ack's error", status, err)
	}

	restarted := pod.DeepCopy()
	restarted.Status.ContainerStatuses[0].RestartCount = 1
	d.PodChanged(context.Background(), restarted)
	if status, _ := d.workItems.Collect(pod.UID, func(workitem.SessionWorkItem) error { return nil }); status != workitem.Collected {
		t.Fatalf("collection after a restart during the handoff: status %v, want Collected", status)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if acked := queue.ackedIDs(); len(acked) != 1 {
		t.Errorf("acked = %v, want the collected item acked once", acked)
	}
}

// The ack comes before the work item's bytes, so the bytes can be lost after
// it. The item never comes again from the queue. The pod must get it on its
// next request.
func TestAWorkItemLostOnItsWayToThePodIsCollectedAgain(t *testing.T) {
	d, queue, sandboxes := newDispatcher(t, fakeSessions{"session_1": cmaapi.SessionAlive})
	claim, _ := sandboxes.EnsureClaim(context.Background(), "session_1")
	pod := sandboxes.runningPod(claim, corev1.ContainerStatus{State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}}})
	done := make(chan error, 1)
	go func() { done <- d.Handle(context.Background(), &cmaapi.WorkItem{ID: "work_1", SessionID: "session_1"}) }()
	lost := errors.New("connection reset")
	if err := deliverWhenPending(t, d, pod.UID, done, func(workitem.SessionWorkItem) error { return lost }); !errors.Is(err, lost) {
		t.Fatalf("collecting with a delivery that fails returned err = %v, want the delivery's error %v", err, lost)
	}
	if err := <-done; err != nil {
		t.Fatalf("err = %v, want nil; the handoff was stamped and acked", err)
	}
	var got workitem.SessionWorkItem
	if status, _ := d.workItems.Collect(pod.UID, func(w workitem.SessionWorkItem) error { got = w; return nil }); status != workitem.CollectedAgain || got.WorkID != "work_1" {
		t.Fatalf("the pod's next request = %v %+v; want the acked work item again", status, got)
	}
	if acked := queue.ackedIDs(); len(acked) != 1 {
		t.Errorf("acked = %v, want the item acked once", acked)
	}
}

// An acked item never redelivers, so the ack must wait for the handoff stamp
// to land on the claim: a dispatcher restarted before the stamp would judge
// the token-holding pod stale and suspend it mid-turn, losing the turn.
func TestHandleAcksOnlyOnceTheStampLands(t *testing.T) {
	d, queue, sandboxes := newDispatcher(t, fakeSessions{"session_1": cmaapi.SessionAlive})
	claim, _ := sandboxes.EnsureClaim(context.Background(), "session_1")
	pod := sandboxes.runningPod(claim, corev1.ContainerStatus{State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}}})
	// The claim store stays unreachable through the pod's first two requests.
	sandboxes.mu.Lock()
	sandboxes.stampFailures = 10
	sandboxes.mu.Unlock()
	queue.mu.Lock()
	queue.onAck = func() {
		sandboxes.mu.Lock()
		defer sandboxes.mu.Unlock()
		if c := sandboxes.claims[claim.Name]; c.HandoffPodUID != pod.UID || c.HandoffRestarts == nil {
			t.Errorf("acked with HandoffPodUID = %q, HandoffRestarts = %v; want the handoff on the claim before the ack", c.HandoffPodUID, c.HandoffRestarts)
		}
	}
	queue.mu.Unlock()
	item := &cmaapi.WorkItem{ID: "work_1", SessionID: "session_1"}
	done := make(chan error, 1)
	go func() { done <- d.Handle(context.Background(), item) }()
	for range 2 {
		if status, err := askUntilPending(t, d, pod.UID, done); status != workitem.Unconfirmed || err == nil {
			t.Fatalf("a request whose handoff stamp did not land came to status %v, err = %v; want Unconfirmed and an error", status, err)
		}
	}
	if acked := queue.ackedIDs(); len(acked) != 0 {
		t.Fatalf("acked = %v, want no ack while the claim carries no handoff stamp", acked)
	}
	// The outage ends: the pod's next request stamps the claim, then acks,
	// and only then is answered.
	if status, err := d.workItems.Collect(pod.UID, func(workitem.SessionWorkItem) error { return nil }); status != workitem.Collected || err != nil {
		t.Fatalf("the request after the outage came to status %v, err = %v; want Collected", status, err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if acked := queue.ackedIDs(); len(acked) != 1 {
		t.Fatalf("acked = %v, want the item acked once the stamp landed", acked)
	}
	stamped, _ := sandboxes.GetClaim(context.Background(), claim.Name)
	if stamped.HandoffPodUID != pod.UID || stamped.HandoffRestarts == nil {
		t.Fatalf("HandoffPodUID = %q, HandoffRestarts = %v; want the handoff on the claim before the ack", stamped.HandoffPodUID, stamped.HandoffRestarts)
	}
	// A dispatcher restarted now adopts the mid-turn pod instead of suspending it.
	restarted := New(queue, fakeSessions{"session_1": cmaapi.SessionAlive}, sandboxes, workitem.NewStore(), slog.New(slog.NewTextHandler(io.Discard, nil)), d.Options)
	restarted.Now = d.Now
	if err := restarted.Reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(sandboxes.suspended) != 0 {
		t.Errorf("suspended = %v; the stamped claim's mid-turn pod must be adopted, not suspended", sandboxes.suspended)
	}
	if h, ok := restarted.watchedHandoffs()["session_1"]; !ok || h.podUID != pod.UID {
		t.Errorf("watch = %+v, %v; want the mid-turn pod adopted after the restart", h, ok)
	}
}

// The queue redelivers an item whose ack it refused. The redelivery arrives
// minutes after the collection, when the worker may already have run the
// turn and exited into a kubelet restart. Its stamp must carry the baseline
// recorded at the collection: re-reading the count would absorb that exit
// and the watch would never end the session.
func TestARedeliveryStampsTheRecordedBaseline(t *testing.T) {
	d, queue, sandboxes := newDispatcher(t, fakeSessions{"session_1": cmaapi.SessionAlive})
	claim, _ := sandboxes.EnsureClaim(context.Background(), "session_1")
	pod := sandboxes.runningPod(claim, corev1.ContainerStatus{State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}}})
	queue.mu.Lock()
	queue.notQueued = 1
	queue.mu.Unlock()
	item := &cmaapi.WorkItem{ID: "work_1", SessionID: "session_1"}
	done := make(chan error, 1)
	go func() { done <- d.Handle(context.Background(), item) }()
	collectWhenPending(t, d, pod.UID, done)
	if err := <-done; !errors.Is(err, cmaapi.ErrNotQueued) {
		t.Fatalf("err = %v, want the queue's refusal of the ack", err)
	}
	// The worker runs the turn, exits, and the kubelet restarts it.
	sandboxes.mu.Lock()
	pod.Status.ContainerStatuses[0].RestartCount = 1
	pod.Status.ContainerStatuses[0].LastTerminationState = exitedAt(d.Now())
	sandboxes.mu.Unlock()
	if err := d.Handle(context.Background(), item); err != nil {
		t.Fatal(err)
	}
	if acked := queue.ackedIDs(); len(acked) != 1 {
		t.Fatalf("acked = %v", acked)
	}
	stamped, _ := sandboxes.GetClaim(context.Background(), claim.Name)
	if stamped.HandoffRestarts == nil {
		t.Fatal("HandoffRestarts = nil, want the handoff stamped before the ack")
	}
	if *stamped.HandoffRestarts != 0 {
		t.Fatalf("HandoffRestarts = %d, want the baseline recorded at the collection, not the post-exit count", *stamped.HandoffRestarts)
	}
	// The exit is still detected: the next pod event ends the session.
	d.PodChanged(context.Background(), pod)
	if len(sandboxes.suspended) != 1 {
		t.Errorf("suspended = %v; the worker's completed exit must still suspend the sandbox", sandboxes.suspended)
	}
	if status, _ := d.workItems.Collect(pod.UID, func(workitem.SessionWorkItem) error { return nil }); status != workitem.AlreadyCollected {
		t.Errorf("Collect = %v; the restarted worker must not be handed the acked turn again", status)
	}
}

// A worker restart during the token wait plus a failed re-read when the pod
// asks leaves the watch with a baseline from before the restart. The pod is
// sent nothing and the item stays unacked. That baseline must not read as
// the worker's exit: a false suspend would take the sandbox from a pod that
// is about to be handed its turn.
func TestAStaleBaselineNeverSuspendsThePodAwaitingItsWorkItem(t *testing.T) {
	d, queue, sandboxes := newDispatcher(t, fakeSessions{"session_1": cmaapi.SessionAlive})
	claim, _ := sandboxes.EnsureClaim(context.Background(), "session_1")
	pod := sandboxes.runningPod(claim, corev1.ContainerStatus{State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}}})
	item := &cmaapi.WorkItem{ID: "work_1", SessionID: "session_1"}
	done := make(chan error, 1)
	go func() { done <- d.Handle(context.Background(), item) }()
	awaitHandoffRecorded(t, d, pod.UID, done)
	// The worker restarts while it waits for its token, and the re-read
	// when the pod asks cannot reach the apiserver.
	sandboxes.mu.Lock()
	pod.Status.ContainerStatuses[0].RestartCount = 1
	pod.Status.ContainerStatuses[0].LastTerminationState = exitedAt(d.Now())
	sandboxes.podOfFailures = 5
	sandboxes.mu.Unlock()
	if status, err := askUntilPending(t, d, pod.UID, done); status != workitem.Unconfirmed || err == nil {
		t.Fatalf("a request whose handoff could not be recorded came to status %v, err = %v; want Unconfirmed and an error", status, err)
	}
	if acked := queue.ackedIDs(); len(acked) != 0 {
		t.Fatalf("acked = %v, want no ack while the handoff is not recorded", acked)
	}
	// The restart event arrives; the worker is waiting for its token and must be left alone.
	d.PodChanged(context.Background(), pod)
	if len(sandboxes.suspended) != 0 {
		t.Fatalf("suspended = %v; a baseline from before the collection must not read a running worker as exited", sandboxes.suspended)
	}
	// The pod's next request re-reads the healed apiserver, stamps, and acks.
	if status, err := d.workItems.Collect(pod.UID, func(workitem.SessionWorkItem) error { return nil }); status != workitem.Collected || err != nil {
		t.Fatalf("the request after the outage came to status %v, err = %v; want Collected", status, err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if acked := queue.ackedIDs(); len(acked) != 1 {
		t.Fatalf("acked = %v, want the item acked once its handoff was recorded", acked)
	}
	stamped, _ := sandboxes.GetClaim(context.Background(), claim.Name)
	if stamped.HandoffRestarts == nil || *stamped.HandoffRestarts != 1 {
		t.Fatalf("HandoffRestarts = %v, want the re-read count of the run that holds the token", stamped.HandoffRestarts)
	}
	// The worker really exits; the exit is detected against the healed baseline.
	sandboxes.mu.Lock()
	pod.Status.ContainerStatuses[0].State = exitedAt(d.Now())
	sandboxes.mu.Unlock()
	d.PodChanged(context.Background(), pod)
	if len(sandboxes.suspended) != 1 {
		t.Errorf("suspended = %v, want the sandbox suspended after the real exit", sandboxes.suspended)
	}
}

// The queue's work id is its session id, so a message to a session whose
// worker exited on idle delivers the id the session already ran. That
// delivery must wake the session, not be acked as already done.
func TestAMessageToAnIdleSessionWakesIt(t *testing.T) {
	d, queue, sandboxes := newDispatcher(t, fakeSessions{"session_1": cmaapi.SessionAlive})
	claim, _ := sandboxes.EnsureClaim(context.Background(), "session_1")
	pod := sandboxes.runningPod(claim, corev1.ContainerStatus{State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}}})
	pod.UID = "the-old-pod"
	claim.HandoffPodUID, claim.HandoffRestarts = pod.UID, ptr(int32(0))
	d.watchHandoff(handoff{claim: *claim, sb: sandboxes.sandboxes[claim.SandboxName], podUID: pod.UID})
	mustPut(t, d, pod.UID, workitem.SessionWorkItem{SessionID: "session_1", WorkID: "session_1"})
	if status, _ := d.workItems.Collect(pod.UID, func(workitem.SessionWorkItem) error { return nil }); status != workitem.Collected {
		t.Fatal("setup: collect")
	}
	// The worker exits on idle and the sandbox is suspended.
	sandboxes.mu.Lock()
	pod.Status.ContainerStatuses[0].State = exitedAt(d.Now())
	sandboxes.mu.Unlock()
	d.PodChanged(context.Background(), pod)
	if len(sandboxes.suspended) != 1 || len(d.watchedHandoffs()) != 0 {
		t.Fatalf("setup: suspended = %v, watched = %v", sandboxes.suspended, d.watchedHandoffs())
	}

	// A message to the session puts its item back on the queue.
	done := make(chan error, 1)
	go func() {
		done <- d.Handle(context.Background(), &cmaapi.WorkItem{ID: "session_1", SessionID: "session_1"})
	}()
	collectWhenPending(t, d, types.UID("pod-"+claim.Name), done)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if len(sandboxes.resumed) != 1 || len(queue.ackedIDs()) != 1 {
		t.Errorf("resumed = %v, acked = %v; want the sandbox resumed and the item acked once its pod holds it", sandboxes.resumed, queue.ackedIDs())
	}
}

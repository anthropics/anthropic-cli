package dispatcher

import (
	"context"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"

	"github.com/anthropics/anthropic-cli/sandboxes/dispatcher/internal/sandbox"
)

func (d *Dispatcher) sweepLoop(ctx context.Context) {
	ticker := time.NewTicker(d.Options.SweepInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := d.Sweep(ctx); err != nil && ctx.Err() == nil {
				d.logger.Error("sweep", "error", err)
			}
		}
	}
}

// Sweep deletes every managed claim whose session is over, running pod
// included, and, under a retention limit, suspended claims idle past it;
// with NeverHandedOffAfter set, it suspends every running sandbox whose pod
// the session was never handed to and that has waited past it; then it checks every watched session whose pod change the watch may have
// missed. A session is claimed for the duration of its check, so a handoff
// never runs against it at the same time.
func (d *Dispatcher) Sweep(ctx context.Context) error {
	claims, err := d.sandboxes.ListClaims(ctx)
	if err != nil {
		return fmt.Errorf("listing sandbox claims: %w", err)
	}
	claimed := map[string]bool{}
	for i := range claims {
		claim := &claims[i]
		claimed[claim.SessionID] = true
		if !d.claimInflight(claim.SessionID) {
			continue
		}
		switch {
		case d.deleteIfSessionOver(ctx, claim):
		case d.Options.Retention > 0 && d.suspendedPastRetention(ctx, claim):
			d.deleteClaim(ctx, claim, "idle past retention")
		case d.Options.NeverHandedOffAfter > 0:
			d.suspendIfNeverHandedOff(ctx, claim)
		}
		d.releaseInflight(claim.SessionID)
	}
	for sessionID, h := range d.watchedHandoffs() {
		if !claimed[sessionID] {
			d.forgetIfClaimGone(ctx, h)
			continue
		}
		pod, err := d.sandboxes.PodOf(ctx, h.sb)
		switch {
		case apierrors.IsNotFound(err):
			if h.podUID != "" {
				d.PodGone(h.podUID)
			}
		case err != nil:
			d.logger.Warn("could not read a watched session's pod", "pod", h.sb.PodName, "session_id", sessionID, "error", err)
		default:
			if h.podUID != "" && h.podUID != pod.UID {
				d.PodGone(h.podUID)
			}
			d.PodChanged(ctx, pod)
		}
	}
	return nil
}

// suspendedPastRetention reads the sandbox and then the claim's last-active
// stamp fresh, in that order: the listing may predate a suspend that stamped
// the claim and then suspended the sandbox.
func (d *Dispatcher) suspendedPastRetention(ctx context.Context, claim *sandbox.SandboxClaim) bool {
	sb, err := d.sandboxes.SandboxOf(ctx, claim)
	if err != nil {
		d.warnUnlessAbsent(err, "could not read the claim's sandbox; leaving it", claim)
		return false
	}
	if !sb.Suspended {
		return false
	}
	fresh, err := d.sandboxes.GetClaim(ctx, claim.Name)
	if err != nil {
		d.logger.Warn("could not re-read the claim; leaving it", "claim", claim.Name, "error", err)
		return false
	}
	return !fresh.LastActive.IsZero() && d.Now().Sub(fresh.LastActive) > d.Options.Retention
}

// suspendIfNeverHandedOff suspends a running sandbox whose pod has waited
// longer than NeverHandedOffAfter without the session ever being handed to
// it. That happens when the pod comes up after the queue stopped
// redelivering the session's work item, for example while the cluster had no
// room to schedule it: no handoff will reach the pod, and its worker, which
// never ran a session, never exits, so the exit rule never suspends it and
// the pod holds its node until the session is messaged again.
//
// The wait counts from the latest of three times: the pod's readiness; the
// claim's creation, since a warm-pool pod was ready before its session
// claimed it; and the last moment the poll loop could not take work (it
// started, a poll failed, or every handoff slot was busy), since a work item
// still owed to the session can then arrive long after its pod is ready. If
// the session is messaged later, its handoff resumes the sandbox.
func (d *Dispatcher) suspendIfNeverHandedOff(ctx context.Context, claim *sandbox.SandboxClaim) {
	sb, err := d.sandboxes.SandboxOf(ctx, claim)
	if err != nil {
		d.warnUnlessAbsent(err, "could not read the claim's sandbox; leaving it", claim)
		return
	}
	if sb.Suspended {
		return
	}
	pod, err := d.sandboxes.PodOf(ctx, sb)
	if err != nil {
		d.warnUnlessAbsent(err, "could not read the sandbox's pod; leaving it", claim)
		return
	}
	readySince, ready := podReadySince(pod)
	if !ready {
		return
	}
	waitingSince := latest(readySince, claim.CreatedAt, d.lastBlocked())
	if d.Now().Sub(waitingSince) <= d.Options.NeverHandedOffAfter {
		return
	}
	if h := d.handoffOfSession(claim.SessionID); h != nil && h.podUID == pod.UID {
		return
	}
	// The listing may predate a handoff that finished before this sweep
	// claimed the session.
	fresh, err := d.sandboxes.GetClaim(ctx, claim.Name)
	if err != nil {
		d.warnUnlessAbsent(err, "could not re-read the claim; leaving it", claim)
		return
	}
	if fresh.HandoffPodUID == pod.UID {
		return
	}
	d.logger.Info("suspending a sandbox its session was never handed to", "sandbox", sb.Name, "session_id", claim.SessionID, "ready_since", readySince, "waiting_since", waitingSince)
	if d.suspendSandbox(ctx, fresh, sb) {
		d.forgetHandoff(claim.SessionID)
	}
}

// podReadySince reports when the pod last became ready, and whether it is
// ready now.
func podReadySince(pod *corev1.Pod) (time.Time, bool) {
	for _, c := range pod.Status.Conditions {
		if c.Type == corev1.PodReady {
			return c.LastTransitionTime.Time, c.Status == corev1.ConditionTrue
		}
	}
	return time.Time{}, false
}

func latest(times ...time.Time) time.Time {
	var t time.Time
	for _, c := range times {
		if c.After(t) {
			t = c
		}
	}
	return t
}

// forgetIfClaimGone stops watching a session the sweep's listing lacks once a
// fresh read finds its claim gone. It also drops the session's workItems
// record, which nothing else drops for a claim deleted out of band.
func (d *Dispatcher) forgetIfClaimGone(ctx context.Context, h handoff) {
	if !d.claimInflight(h.claim.SessionID) {
		return
	}
	defer d.releaseInflight(h.claim.SessionID)
	if _, err := d.sandboxes.GetClaim(ctx, h.claim.Name); apierrors.IsNotFound(err) {
		d.forgetHandoff(h.claim.SessionID)
		d.workItems.ForgetSession(h.claim.SessionID)
	}
}

package workitem

import (
	"errors"
	"testing"
	"time"

	"k8s.io/apimachinery/pkg/types"
)

func mustPut(t *testing.T, s *Store, podUID types.UID, a SessionWorkItem) {
	t.Helper()
	if _, ok := s.Put(podUID, a); !ok {
		t.Fatalf("Put for pod %s refused", podUID)
	}
}

func collect(s *Store, podUID types.UID) (SessionWorkItem, Status, error) {
	var got SessionWorkItem
	status, err := s.Collect(podUID, func(a SessionWorkItem) error { got = a; return nil })
	return got, status, err
}

func TestStoreHandsOffOnTheFirstCollect(t *testing.T) {
	s := NewStore()
	if _, status, _ := collect(s, "pod-1"); status != NotPending {
		t.Fatalf("before Put: status %v", status)
	}
	taken, _ := s.Put("pod-1", SessionWorkItem{SessionID: "session_1", WorkID: "work_1"})
	select {
	case <-taken:
		t.Fatal("taken closed before Collect")
	default:
	}
	got, status, err := collect(s, "pod-1")
	if err != nil || status != Collected || got.SessionID != "session_1" {
		t.Fatalf("Collect = %+v, %v, %v", got, status, err)
	}
	select {
	case <-taken:
	default:
		t.Error("taken not closed after Collect")
	}
	if workID, ok := s.HandedWork("session_1"); !ok || workID != "work_1" {
		t.Errorf("HandedWork = %q, %v", workID, ok)
	}
	if s.Drop("pod-1") {
		t.Error("Drop after a collection must report nothing pending")
	}
	if got, status, _ := collect(s, "pod-1"); status != CollectedAgain || got.WorkID != "work_1" {
		t.Errorf("Collect after Drop of a collected work item = %+v, %v; want it still open", got, status)
	}
}

func TestSamePodCollectsAgainUntilClose(t *testing.T) {
	s := NewStore()
	want := SessionWorkItem{SessionID: "session_1", WorkID: "work_1", Secret: "secret_1"}
	mustPut(t, s, "pod-1", want)
	if _, status, _ := collect(s, "pod-1"); status != Collected {
		t.Fatalf("first Collect: status %v", status)
	}
	got, status, err := collect(s, "pod-1")
	if err != nil || status != CollectedAgain || got != want {
		t.Errorf("second Collect = %+v, %v, %v; want the same work item again", got, status, err)
	}
	if got, status, _ := collect(s, "pod-2"); status != NotPending || got != (SessionWorkItem{}) {
		t.Errorf("another pod's Collect = %+v, %v; want nothing", got, status)
	}
	s.Close("pod-1")
	if _, status, _ := collect(s, "pod-1"); status != AlreadyCollected {
		t.Errorf("Collect after Close: status %v, want AlreadyCollected", status)
	}
}

func TestCloseLeavesAnUncollectedWorkItemForDrop(t *testing.T) {
	s := NewStore()
	taken, _ := s.Put("pod-1", SessionWorkItem{SessionID: "session_1"})
	s.Close("pod-1")
	if _, status, _ := collect(s, "pod-1"); status != Collected {
		t.Fatalf("Collect after Close of an uncollected work item: status %v, want Collected", status)
	}
	<-taken
}

func TestForgetPodLeavesAnUncollectedWorkItemForDrop(t *testing.T) {
	s := NewStore()
	mustPut(t, s, "pod-1", SessionWorkItem{SessionID: "session_1"})
	s.ForgetPod("pod-1")
	if !s.Drop("pod-1") {
		t.Error("Drop after ForgetPod of an uncollected work item reported nothing pending; the handoff would ack work the pod never received")
	}
}

func TestForgetSessionClosesItsWorkItems(t *testing.T) {
	s := NewStore()
	mustPut(t, s, "pod-1", SessionWorkItem{SessionID: "session_1"})
	mustPut(t, s, "pod-2", SessionWorkItem{SessionID: "session_2"})
	_, _, _ = collect(s, "pod-1")
	_, _, _ = collect(s, "pod-2")
	s.ForgetSession("session_1")
	if _, status, _ := collect(s, "pod-1"); status != AlreadyCollected {
		t.Errorf("pod-1 after ForgetSession: status %v", status)
	}
	if _, status, _ := collect(s, "pod-2"); status != CollectedAgain {
		t.Errorf("pod-2 of another session: status %v", status)
	}
}

func TestStoreKeepsTheWorkItemWhenDeliveryFails(t *testing.T) {
	s := NewStore()
	taken, _ := s.Put("pod-1", SessionWorkItem{SessionID: "session_1"})
	status, err := s.Collect("pod-1", func(SessionWorkItem) error { return errors.New("write failed") })
	if err == nil || status != Collected {
		t.Fatalf("Collect = %v, %v", status, err)
	}
	select {
	case <-taken:
		t.Fatal("taken closed after a failed delivery")
	default:
	}
	if _, status, _ := collect(s, "pod-1"); status != Collected {
		t.Errorf("retry status %v", status)
	}
}

func TestStoreDrop(t *testing.T) {
	s := NewStore()
	mustPut(t, s, "pod-1", SessionWorkItem{SessionID: "session_1"})
	if !s.Drop("pod-1") {
		t.Error("Drop of a pending work item must report it")
	}
	if _, status, _ := collect(s, "pod-1"); status != NotPending {
		t.Errorf("Collect after Drop: status %v", status)
	}
}

func TestDeliveryRunsOutsideTheLockAndDropWaitsForIt(t *testing.T) {
	s := NewStore()
	mustPut(t, s, "pod-1", SessionWorkItem{WorkID: "work_1"})
	mustPut(t, s, "pod-2", SessionWorkItem{WorkID: "work_2"})
	started, release := make(chan struct{}), make(chan struct{})
	go func() {
		_, _ = s.Collect("pod-1", func(SessionWorkItem) error { close(started); <-release; return nil })
	}()
	<-started
	// Another pod's collection must not wait on pod-1's delivery.
	if _, status, _ := collect(s, "pod-2"); status != Collected {
		t.Errorf("pod-2 status %v", status)
	}
	dropped := make(chan bool, 1)
	go func() { dropped <- s.Drop("pod-1") }()
	select {
	case got := <-dropped:
		t.Fatalf("Drop returned %v while the delivery was in flight", got)
	case <-time.After(20 * time.Millisecond):
	}
	close(release)
	if got := <-dropped; got {
		t.Error("Drop after the delivery succeeded must report nothing pending")
	}
}

func TestHandoffRecordIsKeptBySession(t *testing.T) {
	s := NewStore()
	mustPut(t, s, "pod-1", SessionWorkItem{SessionID: "session_1", WorkID: "work_1"})
	_, _, _ = collect(s, "pod-1")
	s.ForgetPod("pod-1")
	mustPut(t, s, "pod-2", SessionWorkItem{SessionID: "session_1", WorkID: "work_2"})
	if workID, ok := s.HandedWork("session_1"); !ok || workID != "work_1" {
		t.Errorf("HandedWork after the pod was replaced = %q, %v; want the first collection still recorded", workID, ok)
	}
	if !s.Drop("pod-2") {
		t.Error("the second work item was pending and must be reported so")
	}
	s.ForgetSession("session_1")
	if _, ok := s.HandedWork("session_1"); ok {
		t.Error("ForgetSession must drop the record")
	}
}

func TestPutLeavesAnOpenDeliveredWorkItem(t *testing.T) {
	s := NewStore()
	mustPut(t, s, "pod-1", SessionWorkItem{SessionID: "session_1", WorkID: "work_1"})
	if _, _, err := collect(s, "pod-1"); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Put("pod-1", SessionWorkItem{SessionID: "session_1", WorkID: "work_2"}); ok {
		t.Fatal("Put over an open delivered work item must refuse; the worker is still running the first one")
	}
	if got, status, _ := collect(s, "pod-1"); status != CollectedAgain || got.WorkID != "work_1" {
		t.Errorf("Collect = %+v, %v; want the first work item still served", got, status)
	}
	s.Close("pod-1")
	if _, ok := s.Put("pod-1", SessionWorkItem{SessionID: "session_1", WorkID: "work_2"}); !ok {
		t.Error("Put after Close must open the new work item")
	}
}

func TestAConfirmationRunsBeforeTheFirstDeliveryOnly(t *testing.T) {
	s := NewStore()
	var order []string
	taken, ok := s.PutWithConfirmation("pod-1", SessionWorkItem{SessionID: "session_1", WorkID: "work_1"}, func() error {
		order = append(order, "confirm")
		return nil
	})
	if !ok {
		t.Fatal("PutWithConfirmation refused")
	}
	deliver := func(SessionWorkItem) error { order = append(order, "deliver"); return nil }
	if status, err := s.Collect("pod-1", deliver); status != Collected || err != nil {
		t.Fatalf("first Collect = %v, %v", status, err)
	}
	select {
	case <-taken:
	default:
		t.Error("taken not closed after the confirmed Collect")
	}
	if status, err := s.Collect("pod-1", deliver); status != CollectedAgain || err != nil {
		t.Fatalf("second Collect = %v, %v", status, err)
	}
	if want := []string{"confirm", "deliver", "deliver"}; len(order) != len(want) || order[0] != want[0] || order[1] != want[1] || order[2] != want[2] {
		t.Errorf("order = %v, want %v: the confirmation runs once, before anything is delivered", order, want)
	}
}

func TestAFailedConfirmationDeliversNothingAndRunsAgain(t *testing.T) {
	s := NewStore()
	refused := errors.New("not confirmed")
	confirmations := 0
	taken, _ := s.PutWithConfirmation("pod-1", SessionWorkItem{SessionID: "session_1", WorkID: "work_1"}, func() error {
		confirmations++
		if confirmations == 1 {
			return refused
		}
		return nil
	})
	delivered := 0
	deliver := func(SessionWorkItem) error { delivered++; return nil }
	if status, err := s.Collect("pod-1", deliver); status != Unconfirmed || !errors.Is(err, refused) {
		t.Fatalf("Collect with a failing confirmation = %v, %v; want Unconfirmed and the confirmation's error", status, err)
	}
	if delivered != 0 {
		t.Fatal("a work item whose confirmation failed was delivered")
	}
	select {
	case <-taken:
		t.Fatal("taken closed by an unconfirmed Collect")
	default:
	}
	if _, handed := s.HandedWork("session_1"); handed {
		t.Error("an unconfirmed work item must not count as handed")
	}
	if status, err := s.Collect("pod-1", deliver); status != Collected || err != nil || delivered != 1 || confirmations != 2 {
		t.Fatalf("the retry = %v, %v with %d deliveries and %d confirmations; want it confirmed again and delivered", status, err, delivered, confirmations)
	}
	if s.Drop("pod-1") {
		t.Error("Drop after the confirmed collection must report nothing pending")
	}
}

func TestAnUnconfirmedWorkItemIsStillDroppable(t *testing.T) {
	s := NewStore()
	s.PutWithConfirmation("pod-1", SessionWorkItem{SessionID: "session_1"}, func() error { return errors.New("not confirmed") })
	if _, status, _ := collect(s, "pod-1"); status != Unconfirmed {
		t.Fatalf("Collect: status %v, want Unconfirmed", status)
	}
	if !s.Drop("pod-1") {
		t.Fatal("Drop of an unconfirmed work item must report it was pending")
	}
	if _, status, _ := collect(s, "pod-1"); status != NotPending {
		t.Errorf("Collect after Drop: status %v, want NotPending", status)
	}
}

// What the confirmation did cannot be undone, so once it succeeds the work
// item is the pod's, even when its bytes do not arrive.
func TestAConfirmedWorkItemIsHandedOffEvenWhenItsDeliveryFails(t *testing.T) {
	s := NewStore()
	confirmations := 0
	taken, _ := s.PutWithConfirmation("pod-1", SessionWorkItem{SessionID: "session_1", WorkID: "work_1"}, func() error { confirmations++; return nil })
	lost := errors.New("connection reset")
	if status, err := s.Collect("pod-1", func(SessionWorkItem) error { return lost }); status != Collected || !errors.Is(err, lost) {
		t.Fatalf("Collect with a failing delivery = %v, %v; want Collected and the delivery's error", status, err)
	}
	select {
	case <-taken:
	default:
		t.Error("taken not closed by the confirmation")
	}
	if s.Drop("pod-1") {
		t.Error("Drop must not take a confirmed work item from its pod")
	}
	if _, ok := s.Put("pod-1", SessionWorkItem{SessionID: "session_1", WorkID: "work_2"}); ok {
		t.Error("Put must not replace a confirmed work item")
	}
	got, status, err := collect(s, "pod-1")
	if status != CollectedAgain || err != nil || got.WorkID != "work_1" || confirmations != 1 {
		t.Errorf("the retry = %+v, %v, %v with %d confirmations; want the same work item, confirmed once", got, status, err, confirmations)
	}
}

// Without a confirmation nothing is owed to the pod until it has the bytes.
func TestAFailedFirstDeliveryWithoutAConfirmationStaysPending(t *testing.T) {
	s := NewStore()
	taken, _ := s.Put("pod-1", SessionWorkItem{SessionID: "session_1", WorkID: "work_1"})
	lost := errors.New("connection reset")
	if status, err := s.Collect("pod-1", func(SessionWorkItem) error { return lost }); status != Collected || !errors.Is(err, lost) {
		t.Fatalf("Collect with a failing delivery = %v, %v", status, err)
	}
	select {
	case <-taken:
		t.Fatal("taken closed by a delivery that failed")
	default:
	}
	if !s.Drop("pod-1") {
		t.Error("Drop must report the undelivered work item as pending")
	}
}

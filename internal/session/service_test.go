package session

import (
	"errors"
	"github.com/Lc9real/Taketori/internal/identity"
	"github.com/Lc9real/Taketori/internal/testutil"
	"github.com/Lc9real/Taketori/internal/user"
	"testing"
)

func TestMatchingDigits(t *testing.T) {
	for _, v := range []struct{ a, b, w int }{{0, 0, 8}, {12345678, 12345678, 8}, {12345678, 87654321, 0}, {123, 124, 7}, {0, 1, 7}, {12345678, 12340000, 4}} {
		if got := countMatchingDigits(v.a, v.b); got != v.w {
			t.Errorf("%+v: %d", v, got)
		}
	}
}
func TestSessionLifecycle(t *testing.T) {
	d := testutil.DB(t)
	ctx := testutil.Context(t)
	ur := user.NewRepository(d.DB)
	id, e := ur.CreateUser(ctx, "alice", "hash")
	testutil.OK(t, e)
	other, e := ur.CreateUser(ctx, "bob", "hash")
	testutil.OK(t, e)
	u := identity.UserContext{Id: id}
	b := identity.UserContext{Id: other}
	r := NewRepository(d.DB)
	s := NewService(r)
	first, e := s.startSession(ctx, u)
	testutil.OK(t, e)
	if first.Number < 0 || first.Number >= 100000000 {
		t.Fatal(first)
	}
	if _, e = s.finishSession(ctx, FinishSessionRequest{SessionId: first.SessionId}, u); e == nil {
		t.Fatal("premature finish")
	}
	if _, e = s.getSession(ctx, first.SessionId, b); !errors.Is(e, ErrNoAccess) {
		t.Fatal(e)
	}
	if _, e = s.getSessions(ctx, id, b); !errors.Is(e, ErrNoAccess) {
		t.Fatal(e)
	}
	req := FinishTrialRequest{SessionId: first.SessionId, LearningTimeMs: 100, RecallTimeMs: 200, RecalledNumber: first.Number}
	bad := req
	bad.LearningTimeMs = -1
	if _, e = s.finishTrialCreateNext(ctx, bad, u); !errors.Is(e, ErrInvalidInput) {
		t.Fatal(e)
	}
	if _, e = s.finishTrialCreateNext(ctx, req, b); !errors.Is(e, ErrNoAccess) {
		t.Fatal(e)
	}
	next, e := s.finishTrialCreateNext(ctx, req, u)
	testutil.OK(t, e)
	if _, e = s.finishTrialCreateNext(ctx, req, u); !errors.Is(e, ErrAlreadyProcessed) {
		t.Fatal(e)
	}
	done, e := s.finishSession(ctx, FinishSessionRequest{SessionId: first.SessionId, LearningTimeMs: 100, RecallTimeMs: 200, RecalledNumber: next.Number}, u)
	testutil.OK(t, e)
	if done.Status != "completed" {
		t.Fatal(done)
	}
	for _, tr := range done.Trials {
		if tr.CorrectDigits == nil || *tr.CorrectDigits != 8 || tr.RecallTimeMs == nil || *tr.RecallTimeMs != 200 {
			t.Fatal(tr)
		}
	}
	old, e := s.startSession(ctx, u)
	testutil.OK(t, e)
	foreign, e := s.startSession(ctx, b)
	testutil.OK(t, e)
	fresh, e := s.startSession(ctx, u)
	testutil.OK(t, e)
	for _, v := range []struct {
		id     int64
		status string
	}{{first.SessionId, "completed"}, {old.SessionId, "abandoned"}, {fresh.SessionId, "in_progress"}, {foreign.SessionId, "in_progress"}} {
		ss, e := r.GetSessionById(ctx, v.id)
		testutil.OK(t, e)
		if ss.Status != v.status {
			t.Fatal(ss)
		}
	}
	ss, e := r.GetSessionById(ctx, old.SessionId)
	testutil.OK(t, e)
	if e = r.FinishTrialAndCreateNext(ctx, ss.Trials[0].Id, ss.Id, 1, 0, 0, 1, 123); !errors.Is(e, ErrAlreadyProcessed) {
		t.Fatal(e)
	}
	list, e := s.getSessions(ctx, 0, u)
	testutil.OK(t, e)
	if len(list.Sessions) != 3 {
		t.Fatal(list)
	}
	if _, e = s.getSession(ctx, foreign.SessionId, identity.UserContext{Roles: []identity.Role{identity.RoleAdmin}}); e != nil {
		t.Fatal(e)
	}
}

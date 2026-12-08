package auth

import (
	"encoding/base64"
	"errors"
	"github.com/Lc9real/Taketori/internal/identity"
	"github.com/Lc9real/Taketori/internal/testutil"
	"github.com/Lc9real/Taketori/internal/user"
	"testing"
)

func TestHashes(t *testing.T) {
	const want = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if HashPassword("abc") != want || HashToken("abc") != want {
		t.Fatal("incorrect SHA256")
	}
}
func TestGenerateToken(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		v, e := GenerateToken()
		testutil.OK(t, e)
		b, e := base64.RawURLEncoding.DecodeString(v)
		testutil.OK(t, e)
		if len(b) != 32 || seen[v] {
			t.Fatal("invalid or repeated token")
		}
		seen[v] = true
	}
}
func TestLoginLogout(t *testing.T) {
	d := testutil.DB(t)
	ctx := testutil.Context(t)
	r := user.NewRepository(d.DB)
	s := NewService(r)
	id, e := r.CreateUser(ctx, "alice", "client-hash")
	testutil.OK(t, e)
	for _, p := range [][2]string{{"alice", "wrong"}, {"missing", "client-hash"}} {
		if _, _, e = s.Login(ctx, p[0], p[1]); !errors.Is(e, ErrInvalidCredentials) {
			t.Fatal(e)
		}
	}
	a, got, e := s.Login(ctx, "alice", "client-hash")
	testutil.OK(t, e)
	if got != id {
		t.Fatal(got)
	}
	b, _, e := s.Login(ctx, "alice", "client-hash")
	testutil.OK(t, e)
	if a == b {
		t.Fatal("token reused")
	}
	if _, e = r.GetByToken(ctx, HashToken(a)); e == nil {
		t.Fatal("old token accepted")
	}
	testutil.OK(t, s.Logout(ctx, identity.UserContext{Id: id, TokenHash: HashToken(a)}))
	if _, e = r.GetByToken(ctx, HashToken(b)); e != nil {
		t.Fatal("stale logout revoked new token", e)
	}
	testutil.OK(t, s.Logout(ctx, identity.UserContext{Id: id, TokenHash: HashToken(b)}))
	if _, e = r.GetByToken(ctx, HashToken(b)); e == nil {
		t.Fatal("logout failed")
	}
}

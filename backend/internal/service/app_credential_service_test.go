package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/authora/backend/internal/domain"
)

type fakeCredRepo struct {
	byID       map[string]*domain.ApplicationCredential
	byClientID map[string]*domain.ApplicationCredential
	seq        int
}

func newFakeCredRepo() *fakeCredRepo {
	return &fakeCredRepo{byID: map[string]*domain.ApplicationCredential{}, byClientID: map[string]*domain.ApplicationCredential{}}
}
func (r *fakeCredRepo) Create(_ context.Context, c *domain.ApplicationCredential) error {
	r.seq++
	if c.ID == "" {
		c.ID = "cred-" + string(rune('0'+r.seq))
	}
	cp := *c
	r.byID[c.ID] = &cp
	r.byClientID[c.ClientID] = &cp
	return nil
}
func (r *fakeCredRepo) FindByID(_ context.Context, id string) (*domain.ApplicationCredential, error) {
	c, ok := r.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *c
	return &cp, nil
}
func (r *fakeCredRepo) FindByClientID(_ context.Context, clientID string) (*domain.ApplicationCredential, error) {
	c, ok := r.byClientID[clientID]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *c
	return &cp, nil
}
func (r *fakeCredRepo) ListByApplicationID(_ context.Context, appID string, opt domain.ListOptions) ([]domain.ApplicationCredential, error) {
	var out []domain.ApplicationCredential
	for _, c := range r.byID {
		if c.ApplicationID == appID {
			out = append(out, *c)
		}
	}
	if opt.Offset > len(out) {
		out = []domain.ApplicationCredential{}
	} else {
		out = out[opt.Offset:]
	}
	if opt.Limit > 0 && len(out) > opt.Limit {
		out = out[:opt.Limit]
	}
	return out, nil
}
func (r *fakeCredRepo) CountByApplicationID(_ context.Context, appID string, opt domain.ListOptions) (int64, error) {
	var n int64
	for _, c := range r.byID {
		if c.ApplicationID == appID {
			n++
		}
	}
	return n, nil
}
func (r *fakeCredRepo) UpdateSecretHash(_ context.Context, id string, secretHash string, at time.Time) (*domain.ApplicationCredential, error) {
	c, ok := r.byID[id]
	if !ok || c.Status == domain.AppCredentialRevoked {
		return nil, domain.ErrNotFound
	}
	c.SecretHash = secretHash
	c.UpdatedAt = at
	c.Status = domain.AppCredentialActive
	c.RevokedAt = nil
	cp := *c
	r.byClientID[c.ClientID] = &cp
	return &cp, nil
}
func (r *fakeCredRepo) UpdateStatus(_ context.Context, id string, status domain.AppCredentialStatus, at time.Time) (*domain.ApplicationCredential, error) {
	c, ok := r.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	c.Status = status
	c.UpdatedAt = at
	if status == domain.AppCredentialRevoked {
		c.RevokedAt = &at
	}
	cp := *c
	r.byClientID[c.ClientID] = &cp
	return &cp, nil
}
func (r *fakeCredRepo) TouchLastUsedAt(_ context.Context, id string, at time.Time) error {
	c, ok := r.byID[id]
	if !ok {
		return domain.ErrNotFound
	}
	c.LastUsedAt = &at
	cp := *c
	r.byClientID[c.ClientID] = &cp
	return nil
}

type fakeAppLookup struct{ app *domain.Application }

func (f *fakeAppLookup) FindApplicationByID(_ context.Context, id string) (*domain.Application, error) {
	if f.app == nil || f.app.ID != id {
		return nil, domain.ErrNotFound
	}
	cp := *f.app
	return &cp, nil
}

func TestAppCredentialService_CreateListRotate(t *testing.T) {
	repo := newFakeCredRepo()
	app := &domain.Application{ID: "app1", Code: "demo", Name: "Demo", Status: domain.AppStatusActive}
	hasher := fakeHasher{}
	audit := &fakeAudit{}
	seq := 0
	svc := NewAppCredentialService(repo, &fakeAppLookup{app: app}, hasher, audit, func(int) (string, error) { seq++; return "gen-" + string(rune('a'+seq-1)), nil })
	sub := domain.Subject{UserID: "u1"}

	cred, secret, err := svc.Create(context.Background(), sub, "app1", "My Cred", nil)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if secret == "" || cred.ClientID == "" {
		t.Fatalf("expected secret and client_id")
	}
	if cred.Name == nil || *cred.Name != "My Cred" {
		t.Fatalf("expected name: %v", cred.Name)
	}
	if cred.SecretHash == secret {
		t.Fatalf("secret should not be stored plain")
	}
	ok, _ := hasher.Verify(secret, cred.SecretHash)
	if !ok {
		t.Fatalf("secret hash mismatch")
	}

	list, total, err := svc.List(context.Background(), "app1", domain.ListOptions{Limit: 20, Offset: 0})
	if err != nil || len(list) != 1 || total != 1 {
		t.Fatalf("list: %v %d %d", err, len(list), total)
	}
	if list[0].SecretHash == "" {
		t.Fatalf("repo stores hash")
	} // repo has it but handler won't expose

	cred2, secret2, err := svc.Rotate(context.Background(), sub, "app1", cred.ID)
	if err != nil {
		t.Fatalf("rotate: %v", err)
	}
	if secret2 == secret {
		t.Fatalf("expected new secret")
	}
	ok, _ = hasher.Verify(secret2, cred2.SecretHash)
	if !ok {
		t.Fatalf("new secret should verify")
	}
	ok, _ = hasher.Verify(secret, cred2.SecretHash)
	if ok {
		t.Fatalf("old secret should be invalid")
	}
}

func TestAppCredentialService_DisableRevoke(t *testing.T) {
	repo := newFakeCredRepo()
	app := &domain.Application{ID: "app1", Code: "demo", Name: "Demo", Status: domain.AppStatusActive}
	seq := 0
	svc := NewAppCredentialService(repo, &fakeAppLookup{app: app}, fakeHasher{}, &fakeAudit{}, func(int) (string, error) { seq++; return "s-" + string(rune('a'+seq-1)), nil })
	sub := domain.Subject{UserID: "u1"}
	cred, _, _ := svc.Create(context.Background(), sub, "app1", "Cred2", nil)

	disabled, err := svc.Disable(context.Background(), sub, "app1", cred.ID)
	if err != nil || disabled.Status != domain.AppCredentialDisabled {
		t.Fatalf("disable: %v %+v", err, disabled)
	}
	revoked, err := svc.Revoke(context.Background(), sub, "app1", cred.ID)
	if err != nil || revoked.Status != domain.AppCredentialRevoked {
		t.Fatalf("revoke: %v %+v", err, revoked)
	}
	_, _, err = svc.Rotate(context.Background(), sub, "app1", cred.ID)
	if !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("rotate revoked should fail: %v", err)
	}
}

func TestAppCredentialService_CreateRequiresName(t *testing.T) {
	repo := newFakeCredRepo()
	app := &domain.Application{ID: "app1", Code: "demo", Name: "Demo", Status: domain.AppStatusActive}
	svc := NewAppCredentialService(repo, &fakeAppLookup{app: app}, fakeHasher{}, &fakeAudit{}, func(int) (string, error) { return "tok", nil })
	_, _, err := svc.Create(context.Background(), domain.Subject{UserID: "u1"}, "app1", "  ", nil)
	if !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("expected invalid argument, got %v", err)
	}
}

func TestAppCredentialService_AuthenticateClient_TouchesLastUsed(t *testing.T) {
	repo := newFakeCredRepo()
	app := &domain.Application{ID: "app1", Code: "demo", Name: "Demo", Status: domain.AppStatusActive}
	hasher := fakeHasher{}
	seq := 0
	svc := NewAppCredentialService(repo, &fakeAppLookup{app: app}, hasher, &fakeAudit{}, func(int) (string, error) { seq++; return "s-" + string(rune('a'+seq-1)), nil })
	sub := domain.Subject{UserID: "u1"}
	cred, secret, _ := svc.Create(context.Background(), sub, "app1", "Cred", nil)

	got, err := svc.AuthenticateClient(context.Background(), cred.ClientID, secret)
	if err != nil {
		t.Fatalf("auth: %v", err)
	}
	if got.LastUsedAt == nil {
		t.Fatalf("expected last_used_at to be set")
	}
	stored, _ := repo.FindByID(context.Background(), cred.ID)
	if stored.LastUsedAt == nil {
		t.Fatalf("expected stored last_used_at")
	}
}

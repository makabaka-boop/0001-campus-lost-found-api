package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
	"sync"
	"time"

	"campus-lost-found/internal/errs"
	"campus-lost-found/internal/model"
	"campus-lost-found/internal/store"
)

// hashSaltLen is the byte length of the per-user password salt.
const hashSaltLen = 16

// tokenTTL is how long a session token remains valid.
const tokenTTL = 24 * time.Hour

// session maps an opaque token to the owning user's identity and expiry.
type session struct {
	userID   int64
	role     string
	username string
	expires  time.Time
}

// sessionManager is an in-memory token store guarded by a mutex.
type sessionManager struct {
	mu       sync.Mutex
	sessions map[string]session
}

func newSessionManager() *sessionManager {
	return &sessionManager{sessions: make(map[string]session)}
}

func (m *sessionManager) issue(userID int64, username, role string) (string, time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	tok := randomToken(32)
	exp := nowTime().Add(tokenTTL)
	m.sessions[tok] = session{userID: userID, role: role, username: username, expires: exp}
	return tok, exp
}

func (m *sessionManager) resolve(tok string) (session, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[tok]
	if !ok {
		return session{}, false
	}
	if nowTime().After(s.expires) {
		delete(m.sessions, tok)
		return session{}, false
	}
	return s, true
}

func (m *sessionManager) revoke(tok string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, tok)
}

// hashPassword produces a salted SHA-256 digest of the given password,
// returned as "salt:hexdigest" for storage. The password is never stored.
func hashPassword(password string) (string, error) {
	salt := make([]byte, hashSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	sum := sha256.Sum256(append(salt, []byte(password)...))
	return hex.EncodeToString(salt) + ":" + hex.EncodeToString(sum[:]), nil
}

// verifyPassword compares a candidate password against a stored hash using a
// constant-time comparison to avoid timing side channels.
func verifyPassword(password, stored string) bool {
	parts := strings.SplitN(stored, ":", 2)
	if len(parts) != 2 {
		return false
	}
	salt, err := hex.DecodeString(parts[0])
	if err != nil {
		return false
	}
	want, err := hex.DecodeString(parts[1])
	if err != nil {
		return false
	}
	sum := sha256.Sum256(append(salt, []byte(password)...))
	return subtle.ConstantTimeCompare(sum[:], want) == 1
}

// randomToken returns a hex-encoded random string of the requested byte length.
func randomToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}

// AuthService exposes account registration, login and session resolution.
type AuthService struct {
	store    store.Store
	sessions *sessionManager
}

// NewAuthService builds an AuthService backed by the given store.
func NewAuthService(s store.Store) *AuthService {
	return &AuthService{store: s, sessions: newSessionManager()}
}

// Register creates a new account and returns the created user (without hash).
func (a *AuthService) Register(ctx context.Context, in model.RegisterInput) (*model.User, error) {
	if d := in.Validate(); len(d) > 0 {
		return nil, errs.Validation(d)
	}
	exists, err := a.store.UsernameExists(ctx, in.Username)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errs.Conflict("username already taken")
	}
	hash, err := hashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	u := &model.User{
		Username:     in.Username,
		DisplayName:  in.DisplayName,
		PasswordHash: hash,
		Role:         model.RoleUser,
		CreatedAt:    nowTime(),
	}
	if err := a.store.CreateUser(ctx, u); err != nil {
		return nil, err
	}
	u.PasswordHash = ""
	return u, nil
}

// Login verifies credentials and issues a session token.
func (a *AuthService) Login(ctx context.Context, in model.LoginInput) (token string, user *model.User, err error) {
	if d := in.Validate(); len(d) > 0 {
		return "", nil, errs.Validation(d)
	}
	u, err := a.store.GetUserByUsername(ctx, in.Username)
	if err != nil {
		return "", nil, errs.Unauthorized("invalid credentials")
	}
	if !verifyPassword(in.Password, u.PasswordHash) {
		return "", nil, errs.Unauthorized("invalid credentials")
	}
	tok, _ := a.sessions.issue(u.ID, u.Username, u.Role)
	u.PasswordHash = ""
	return tok, u, nil
}

// ResolveToken returns the actor associated with a valid session token.
func (a *AuthService) ResolveToken(tok string) (model.Actor, bool) {
	s, ok := a.sessions.resolve(tok)
	if !ok {
		return model.Actor{}, false
	}
	return model.Actor{ID: s.username, Name: s.username, Role: s.role}, true
}

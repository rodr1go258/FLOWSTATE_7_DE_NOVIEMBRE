//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"flowstate/api/internal/db"
	"flowstate/api/internal/handler"
	"flowstate/api/internal/model"
	"flowstate/api/internal/platform/postgres"
	"flowstate/api/internal/repository"
	"flowstate/api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

const (
	testJWTSecret = "integration-test-secret"
	testPassword  = "Password123!"
	migrationFile = "20260623172511_flowstate-init.sql"
)

var (
	testRouter    *gin.Engine
	testPool      *pgxpool.Pool
	testMail      *fakeMailer
	testNotifRepo repository.NotificationRepository
	testSchema    string

	alice      model.User
	aliceToken string
	bob        model.User
	bobToken   string
	carol      model.User
	carolToken string
)

// fakeMailer captures the verification code instead of sending an email so the
// tests can complete the verification flow deterministically.
type fakeMailer struct {
	mu          sync.Mutex
	codes       map[string]string
	rejectEmail string
}

func (m *fakeMailer) SendVerificationCode(to, code string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if to == m.rejectEmail {
		return errors.New("test mailer unavailable")
	}
	m.codes[to] = code
	return nil
}

func (m *fakeMailer) codeFor(email string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.codes[email]
}

type authResponse = model.AuthResponse

type errorEnvelope struct {
	Error model.APIError `json:"error"`
}

func TestMain(m *testing.M) {
	databaseURL := os.Getenv("INTEGRATION_DATABASE_URL")
	if databaseURL == "" {
		fmt.Println("integration: INTEGRATION_DATABASE_URL not set, skipping integration suite")
		os.Exit(0)
	}

	ctx := context.Background()

	adminPool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		fatalf("connect admin pool: %v", err)
	}
	if _, err := adminPool.Exec(ctx, "CREATE EXTENSION IF NOT EXISTS pg_trgm"); err != nil {
		fatalf("enable pg_trgm: %v", err)
	}

	testSchema = "it_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
	if _, err := adminPool.Exec(ctx, "CREATE SCHEMA "+testSchema); err != nil {
		fatalf("create schema: %v", err)
	}

	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		fatalf("parse database url: %v", err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = testSchema + ",public"
	cfg.MaxConns = 10
	testPool, err = pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		fatalf("create test pool: %v", err)
	}

	if err := applyMigrations(ctx, testPool); err != nil {
		fatalf("apply migrations: %v", err)
	}
	for range 2 {
		if err := postgres.EnsureTeamInvitations(ctx, testPool); err != nil {
			fatalf("apply team invitation migration: %v", err)
		}
	}

	if err := buildTestRouter(); err != nil {
		fatalf("build test router: %v", err)
	}

	if err := seedFixtures(ctx); err != nil {
		fatalf("seed fixtures: %v", err)
	}

	code := m.Run()

	testPool.Close()
	if _, err := adminPool.Exec(ctx, "DROP SCHEMA IF EXISTS "+testSchema+" CASCADE"); err != nil {
		fmt.Fprintf(os.Stderr, "integration: drop schema: %v\n", err)
	}
	adminPool.Close()
	os.Exit(code)
}

func fatalf(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "integration: "+format+"\n", args...)
	os.Exit(1)
}

func applyMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	candidates := []string{
		filepath.Join("..", "..", "..", "migrations", migrationFile),
		filepath.Join("migrations", migrationFile),
	}
	var raw []byte
	var err error
	for _, candidate := range candidates {
		raw, err = os.ReadFile(candidate)
		if err == nil {
			break
		}
	}
	if err != nil {
		return fmt.Errorf("read migration: %w", err)
	}

	for _, statement := range strings.Split(string(raw), ";") {
		if strings.TrimSpace(statement) == "" {
			continue
		}
		if _, err := pool.Exec(ctx, statement); err != nil {
			return fmt.Errorf("apply statement %q: %w", preview(statement), err)
		}
	}
	return nil
}

func preview(statement string) string {
	compact := strings.Join(strings.Fields(statement), " ")
	if len(compact) > 80 {
		return compact[:80] + "..."
	}
	return compact
}

func buildTestRouter() error {
	queries := db.New(testPool)
	userRepo := repository.NewUserRepository(queries)
	verificationRepo := repository.NewVerificationRepository(testPool)
	testMail = &fakeMailer{codes: make(map[string]string)}

	teamRepo := repository.NewTeamRepository(queries, testPool)
	noteRepo := repository.NewNoteRepository(queries)
	goalRepo := repository.NewGoalRepository(queries)
	taskRepo := repository.NewTaskRepository(queries, testPool)
	testNotifRepo = repository.NewNotificationRepository(queries, testPool)
	graphRepo := repository.NewGraphRepository(testPool)

	authSvc := service.NewAuthService(userRepo, verificationRepo, testMail, testJWTSecret, 15*time.Minute, 168*time.Hour, "")
	noteSvc := service.NewNoteService(noteRepo, teamRepo)
	teamSvc := service.NewTeamService(teamRepo, userRepo, testJWTSecret)
	goalSvc := service.NewGoalService(goalRepo)
	taskSvc := service.NewTaskService(taskRepo)
	notifSvc := service.NewNotificationService(testNotifRepo)
	graphSvc := service.NewGraphService(graphRepo)
	userSvc := service.NewUserService(userRepo)

	gin.SetMode(gin.TestMode)
	testRouter = gin.New()
	handler.RegisterRoutes(
		testRouter,
		authSvc,
		noteSvc,
		teamSvc,
		goalSvc,
		taskSvc,
		notifSvc,
		graphSvc,
		userSvc,
		testJWTSecret,
		zap.NewNop(),
	)
	return nil
}

func seedFixtures(ctx context.Context) error {
	queries := db.New(testPool)
	userRepo := repository.NewUserRepository(queries)
	mail := &fakeMailer{codes: make(map[string]string)}
	verificationRepo := repository.NewVerificationRepository(testPool)
	authSvc := service.NewAuthService(userRepo, verificationRepo, mail, testJWTSecret, 15*time.Minute, 168*time.Hour, "")

	var err error
	alice, aliceToken, err = seedUser(ctx, userRepo, authSvc, mail, "alice")
	if err != nil {
		return err
	}
	bob, bobToken, err = seedUser(ctx, userRepo, authSvc, mail, "bob")
	if err != nil {
		return err
	}
	carol, carolToken, err = seedUser(ctx, userRepo, authSvc, mail, "carol")
	return err
}

func seedUser(ctx context.Context, userRepo repository.UserRepository, authSvc *service.AuthService, mail *fakeMailer, name string) (model.User, string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(testPassword), 10)
	if err != nil {
		return model.User{}, "", err
	}
	email := name + "@integration.flowstate.test"
	user, err := userRepo.Create(ctx, email, strings.Title(name)+" Integration", string(hash))
	if err != nil {
		return model.User{}, "", err
	}
	if err := userRepo.MarkVerified(ctx, user.ID); err != nil {
		return model.User{}, "", err
	}
	user.Verified = true

	resp, err := authSvc.Login(ctx, model.LoginRequest{Email: email, Password: testPassword})
	if err != nil {
		return model.User{}, "", fmt.Errorf("login fixture %s: %w", name, err)
	}
	resp, err = authSvc.VerifyEmail(ctx, resp.VerificationToken, mail.codeFor(email))
	if err != nil {
		return model.User{}, "", fmt.Errorf("verify fixture %s: %w", name, err)
	}
	if resp.Tokens == nil {
		return model.User{}, "", fmt.Errorf("fixture %s has no tokens", name)
	}
	return *resp.User, resp.Tokens.AccessToken, nil
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func doJSON(t *testing.T, method, path string, body interface{}, token string) *httptest.ResponseRecorder {
	t.Helper()
	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
	}
	return doRaw(t, method, path, payload, token)
}

func doRaw(t *testing.T, method, path string, payload []byte, token string) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if payload != nil {
		reader = bytes.NewReader(payload)
	}
	req := httptest.NewRequest(method, path, reader)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	testRouter.ServeHTTP(recorder, req)
	return recorder
}

func decode[T any](t *testing.T, recorder *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(recorder.Body.Bytes(), &value); err != nil {
		t.Fatalf("decode response %q: %v", recorder.Body.String(), err)
	}
	return value
}

func expectStatus(t *testing.T, recorder *httptest.ResponseRecorder, want int) {
	t.Helper()
	if recorder.Code != want {
		t.Fatalf("expected status %d, got %d: %s", want, recorder.Code, recorder.Body.String())
	}
}

func expectErrorCode(t *testing.T, recorder *httptest.ResponseRecorder, want string) {
	t.Helper()
	envelope := decode[errorEnvelope](t, recorder)
	if envelope.Error.Code != want {
		t.Fatalf("expected error code %q, got %q (%s)", want, envelope.Error.Code, recorder.Body.String())
	}
}

var uniqueCounter uint64

func unique(prefix string) string {
	seq := atomic.AddUint64(&uniqueCounter, 1)
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixNano(), seq)
}

func createNote(t *testing.T, token, title, content string, tags []string) model.Note {
	t.Helper()
	recorder := doJSON(t, http.MethodPost, "/api/v1/notes", map[string]interface{}{
		"title":   title,
		"content": content,
		"tags":    tags,
	}, token)
	expectStatus(t, recorder, http.StatusCreated)
	return decode[model.Note](t, recorder)
}

func createTeam(t *testing.T, token, name string) model.Team {
	t.Helper()
	recorder := doJSON(t, http.MethodPost, "/api/v1/teams", map[string]interface{}{
		"name":        name,
		"description": "equipo de integración",
	}, token)
	expectStatus(t, recorder, http.StatusCreated)
	return decode[model.Team](t, recorder)
}

func createGoal(t *testing.T, token, title string, target float64) model.Goal {
	t.Helper()
	recorder := doJSON(t, http.MethodPost, "/api/v1/goals", map[string]interface{}{
		"title":  title,
		"target": target,
		"unit":   "unidades",
	}, token)
	expectStatus(t, recorder, http.StatusCreated)
	return decode[model.Goal](t, recorder)
}

// ---------------------------------------------------------------------------
// health
// ---------------------------------------------------------------------------

func TestHealthEndpoint(t *testing.T) {
	recorder := doJSON(t, http.MethodGet, "/healthz", nil, "")
	expectStatus(t, recorder, http.StatusOK)
	body := decode[map[string]string](t, recorder)
	if body["status"] != "ok" {
		t.Fatalf("expected status ok, got %q", body["status"])
	}
}

// ---------------------------------------------------------------------------
// authentication
// ---------------------------------------------------------------------------

func TestRegisterSendsVerificationCode(t *testing.T) {
	email := unique("register") + "@integration.flowstate.test"
	recorder := doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    email,
		"password": testPassword,
		"name":     "Registro Nuevo",
	}, "")
	expectStatus(t, recorder, http.StatusCreated)

	body := decode[authResponse](t, recorder)
	if !body.RequiresVerification || body.VerificationToken == "" {
		t.Fatal("expected requires_verification=true")
	}
	if body.Tokens != nil {
		t.Fatal("expected no tokens before verifying the email")
	}
	if body.User == nil || body.User.Verified {
		t.Fatal("expected an unverified user")
	}
	code := testMail.codeFor(email)
	if len(code) != 6 {
		t.Fatalf("expected a 6 digit verification code, got %q", code)
	}

	duplicate := doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    strings.ToUpper(email),
		"password": testPassword,
		"name":     "Duplicado",
	}, "")
	expectStatus(t, duplicate, http.StatusConflict)
}

func TestRegistrationCanRetryAfterMailFailure(t *testing.T) {
	email := unique("mail-retry") + "@integration.flowstate.test"
	body := map[string]string{"email": email, "password": testPassword, "name": "Reintento"}
	testMail.mu.Lock()
	testMail.rejectEmail = email
	testMail.mu.Unlock()
	failed := doJSON(t, http.MethodPost, "/api/v1/auth/register", body, "")
	testMail.mu.Lock()
	testMail.rejectEmail = ""
	testMail.mu.Unlock()

	expectStatus(t, failed, http.StatusServiceUnavailable)
	expectErrorCode(t, failed, model.ErrEmailUnavailable.Error())
	expectStatus(t, doJSON(t, http.MethodPost, "/api/v1/auth/register", body, ""), http.StatusCreated)
}

func TestVerifyEmailRejectsWrongCodeAndAcceptsCorrectCode(t *testing.T) {
	email := unique("verify") + "@integration.flowstate.test"
	registration := doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    email,
		"password": "Aa1!xyz",
		"name":     "Verificación",
	}, "")
	expectStatus(t, registration, http.StatusCreated)
	challenge := decode[authResponse](t, registration).VerificationToken

	code := testMail.codeFor(email)
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}

	bad := doJSON(t, http.MethodPost, "/api/v1/auth/verify-email", map[string]string{
		"verification_token": challenge,
		"code":               wrong,
	}, "")
	expectStatus(t, bad, http.StatusBadRequest)
	expectErrorCode(t, bad, model.ErrValidation.Error())

	good := doJSON(t, http.MethodPost, "/api/v1/auth/verify-email", map[string]string{
		"verification_token": challenge,
		"code":               code,
	}, "")
	expectStatus(t, good, http.StatusOK)
	body := decode[authResponse](t, good)
	if body.Tokens == nil || body.Tokens.AccessToken == "" {
		t.Fatal("expected tokens after verification")
	}
	if body.User == nil || !body.User.Verified {
		t.Fatal("expected a verified user")
	}
}

func TestLoginFlow(t *testing.T) {
	email := unique("login") + "@integration.flowstate.test"
	expectStatus(t, doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    email,
		"password": testPassword,
		"name":     "Login Pendiente",
	}, ""), http.StatusCreated)

	pending := doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": testPassword,
	}, "")
	expectStatus(t, pending, http.StatusOK)
	if !decode[authResponse](t, pending).RequiresVerification {
		t.Fatal("expected verification to be required for an unverified user")
	}

	login := beginLogin(t, alice.Email)
	if !login.RequiresVerification || login.VerificationToken == "" || login.Tokens != nil {
		t.Fatal("expected a challenge without session tokens")
	}
	code := testMail.codeFor(alice.Email)
	expectStatus(t, doJSON(t, http.MethodPost, "/api/v1/auth/verify-email",
		map[string]string{"email": alice.Email, "code": code}, ""), http.StatusBadRequest)
	expectStatus(t, doJSON(t, http.MethodGet, "/api/v1/auth/me", nil, login.VerificationToken), http.StatusUnauthorized)

	response := finishLogin(t, login.VerificationToken, code)
	expectStatus(t, response, http.StatusOK)
	body := decode[authResponse](t, response)
	if body.Tokens == nil || body.Tokens.RefreshToken == "" {
		t.Fatal("expected both access and refresh tokens")
	}
	if body.User == nil || body.User.ID != alice.ID {
		t.Fatalf("expected alice, got %+v", body.User)
	}
	expectStatus(t, finishLogin(t, login.VerificationToken, code), http.StatusBadRequest)
}

func beginLogin(t *testing.T, email string) authResponse {
	t.Helper()
	recorder := doJSON(t, http.MethodPost, "/api/v1/auth/login",
		map[string]string{"email": email, "password": testPassword}, "")
	expectStatus(t, recorder, http.StatusOK)
	return decode[authResponse](t, recorder)
}

func finishLogin(t *testing.T, challenge, code string) *httptest.ResponseRecorder {
	t.Helper()
	return doJSON(t, http.MethodPost, "/api/v1/auth/verify-email",
		map[string]string{"verification_token": challenge, "code": code}, "")
}

func TestLoginReplacesChallengeAndLimitsCodeAttempts(t *testing.T) {
	first := beginLogin(t, alice.Email)
	firstCode := testMail.codeFor(alice.Email)
	second := beginLogin(t, alice.Email)
	code := testMail.codeFor(alice.Email)
	expectStatus(t, finishLogin(t, first.VerificationToken, firstCode), http.StatusBadRequest)
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	for i := 0; i < 5; i++ {
		expectStatus(t, finishLogin(t, second.VerificationToken, wrong), http.StatusBadRequest)
	}
	expectStatus(t, finishLogin(t, second.VerificationToken, code), http.StatusBadRequest)
}

func TestRegisterRejectsWeakPassword(t *testing.T) {
	expectStatus(t, doJSON(t, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    unique("weak") + "@integration.flowstate.test",
		"password": "weakpassword",
		"name":     "Contraseña débil",
	}, ""), http.StatusBadRequest)
}

func TestLoginRejectsInvalidCredentials(t *testing.T) {
	recorder := doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    alice.Email,
		"password": "WrongPassword1!",
	}, "")
	expectStatus(t, recorder, http.StatusUnauthorized)
	expectErrorCode(t, recorder, model.ErrUnauthorized.Error())

	unknown := doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "nobody-" + unique("x") + "@integration.flowstate.test",
		"password": testPassword,
	}, "")
	expectStatus(t, unknown, http.StatusUnauthorized)
}

func TestProtectedRoutesRequireValidToken(t *testing.T) {
	expectStatus(t, doJSON(t, http.MethodGet, "/api/v1/notes", nil, ""), http.StatusUnauthorized)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/notes", nil)
	req.Header.Set("Authorization", "Token abc")
	replay := httptest.NewRecorder()
	testRouter.ServeHTTP(replay, req)
	expectStatus(t, replay, http.StatusUnauthorized)

	invalid := doJSON(t, http.MethodGet, "/api/v1/notes", nil, "not-a-jwt")
	expectStatus(t, invalid, http.StatusUnauthorized)
}

func TestMeReturnsAuthenticatedUser(t *testing.T) {
	recorder := doJSON(t, http.MethodGet, "/api/v1/auth/me", nil, aliceToken)
	expectStatus(t, recorder, http.StatusOK)
	user := decode[model.User](t, recorder)
	if user.ID != alice.ID || user.Email != alice.Email {
		t.Fatalf("unexpected user: %+v", user)
	}
}

func TestRefreshAndLogout(t *testing.T) {
	login := beginLogin(t, bob.Email)
	verified := finishLogin(t, login.VerificationToken, testMail.codeFor(bob.Email))
	expectStatus(t, verified, http.StatusOK)
	tokens := decode[authResponse](t, verified).Tokens

	refreshed := doJSON(t, http.MethodPost, "/api/v1/auth/refresh", map[string]string{
		"refresh_token": tokens.RefreshToken,
	}, "")
	expectStatus(t, refreshed, http.StatusOK)
	pair := decode[model.TokenPair](t, refreshed)
	if pair.AccessToken == "" || pair.RefreshToken == "" {
		t.Fatal("expected a new token pair")
	}

	bad := doJSON(t, http.MethodPost, "/api/v1/auth/refresh", map[string]string{
		"refresh_token": "not-a-jwt",
	}, "")
	expectStatus(t, bad, http.StatusUnauthorized)

	logout := doJSON(t, http.MethodPost, "/api/v1/auth/logout", nil, bobToken)
	expectStatus(t, logout, http.StatusNoContent)
}

func TestUpdateProfile(t *testing.T) {
	newName := "Alice Actualizada"
	newHandle := "alice-it"
	recorder := doJSON(t, http.MethodPatch, "/api/v1/users/me/profile", map[string]interface{}{
		"name":       newName,
		"handle":     newHandle,
		"avatar_url": "https://example.com/alice.png",
	}, aliceToken)
	expectStatus(t, recorder, http.StatusOK)
	updated := decode[model.User](t, recorder)
	if updated.Name != newName {
		t.Fatalf("expected name %q, got %q", newName, updated.Name)
	}
	if updated.Handle == nil || *updated.Handle != newHandle {
		t.Fatalf("expected handle %q, got %+v", newHandle, updated.Handle)
	}

	fetched := doJSON(t, http.MethodGet, "/api/v1/users/"+alice.ID, nil, aliceToken)
	expectStatus(t, fetched, http.StatusOK)
	if decode[model.User](t, fetched).Name != newName {
		t.Fatal("profile update was not persisted")
	}

	invalid := doJSON(t, http.MethodPatch, "/api/v1/users/me/profile", map[string]string{
		"avatar_url": "not-a-url",
	}, aliceToken)
	expectStatus(t, invalid, http.StatusBadRequest)
}

// ---------------------------------------------------------------------------
// notes
// ---------------------------------------------------------------------------

func TestNotesCRUD(t *testing.T) {
	title := unique("Nota CRUD")
	created := createNote(t, aliceToken, title, "contenido inicial", []string{"uno", "dos"})
	if created.Title != title || created.AuthorID != alice.ID {
		t.Fatalf("unexpected note: %+v", created)
	}

	list := doJSON(t, http.MethodGet, "/api/v1/notes", nil, aliceToken)
	expectStatus(t, list, http.StatusOK)
	notes := decode[[]model.Note](t, list)
	if findNote(notes, created.ID) == nil {
		t.Fatal("created note is missing from the list")
	}

	get := doJSON(t, http.MethodGet, "/api/v1/notes/"+created.ID, nil, aliceToken)
	expectStatus(t, get, http.StatusOK)

	updatedTitle := title + " editada"
	patch := doJSON(t, http.MethodPatch, "/api/v1/notes/"+created.ID, map[string]interface{}{
		"title":     updatedTitle,
		"content":   "contenido actualizado",
		"tags":      []string{"tres"},
		"is_public": true,
	}, aliceToken)
	expectStatus(t, patch, http.StatusOK)
	updated := decode[model.Note](t, patch)
	if updated.Title != updatedTitle || !updated.IsPublic {
		t.Fatalf("unexpected updated note: %+v", updated)
	}

	del := doJSON(t, http.MethodDelete, "/api/v1/notes/"+created.ID, nil, aliceToken)
	expectStatus(t, del, http.StatusNoContent)

	missing := doJSON(t, http.MethodGet, "/api/v1/notes/"+created.ID, nil, aliceToken)
	expectStatus(t, missing, http.StatusNotFound)
}

func TestNoteWikiLinks(t *testing.T) {
	targetTitle := unique("Destino Wiki")
	target := createNote(t, aliceToken, targetTitle, "nota destino", nil)
	source := createNote(t, aliceToken, unique("Fuente Wiki"), "Enlaza [[ "+targetTitle+" ]] y [[Otra Nota]]", nil)

	links := doJSON(t, http.MethodGet, "/api/v1/notes/"+source.ID+"/links", nil, aliceToken)
	expectStatus(t, links, http.StatusOK)
	parsed := decode[[]model.NoteLink](t, links)
	if len(parsed) != 2 {
		t.Fatalf("expected 2 extracted links, got %d: %+v", len(parsed), parsed)
	}

	var resolved *model.NoteLink
	for i := range parsed {
		if parsed[i].TargetTitle == targetTitle {
			resolved = &parsed[i]
		}
	}
	if resolved == nil || resolved.TargetNoteID == nil || *resolved.TargetNoteID != target.ID {
		t.Fatalf("expected the wikilink to resolve to %s, got %+v", target.ID, resolved)
	}

	manual := doJSON(t, http.MethodPost, "/api/v1/notes/"+source.ID+"/links", map[string]string{
		"target_title": "Enlace Manual",
	}, aliceToken)
	expectStatus(t, manual, http.StatusCreated)

	again := doJSON(t, http.MethodGet, "/api/v1/notes/"+source.ID+"/links", nil, aliceToken)
	expectStatus(t, again, http.StatusOK)
	if len(decode[[]model.NoteLink](t, again)) != 3 {
		t.Fatal("expected three links after adding an explicit one")
	}
}

func TestNoteOwnershipIsEnforced(t *testing.T) {
	note := createNote(t, aliceToken, unique("Privada"), "solo alice", nil)

	get := doJSON(t, http.MethodGet, "/api/v1/notes/"+note.ID, nil, bobToken)
	expectStatus(t, get, http.StatusNotFound)

	patch := doJSON(t, http.MethodPatch, "/api/v1/notes/"+note.ID, map[string]string{
		"title": "hack",
	}, bobToken)
	expectStatus(t, patch, http.StatusForbidden)

	del := doJSON(t, http.MethodDelete, "/api/v1/notes/"+note.ID, nil, bobToken)
	expectStatus(t, del, http.StatusForbidden)
}

// ---------------------------------------------------------------------------
// teams
// ---------------------------------------------------------------------------

func TestTeamsMembershipAndInvitations(t *testing.T) {
	team := createTeam(t, aliceToken, unique("Equipo"))
	if team.OwnerID != alice.ID {
		t.Fatalf("expected alice as owner, got %+v", team)
	}

	list := doJSON(t, http.MethodGet, "/api/v1/teams", nil, aliceToken)
	expectStatus(t, list, http.StatusOK)
	if !containsTeam(decode[[]model.Team](t, list), team.ID) {
		t.Fatal("created team is missing from the list")
	}

	get := doJSON(t, http.MethodGet, "/api/v1/teams/"+team.ID, nil, aliceToken)
	expectStatus(t, get, http.StatusOK)
	if decode[model.Team](t, get).Name != team.Name {
		t.Fatal("unexpected team name")
	}

	members := doJSON(t, http.MethodGet, "/api/v1/teams/"+team.ID+"/members", nil, aliceToken)
	expectStatus(t, members, http.StatusOK)
	initial := decode[[]model.TeamMember](t, members)
	if len(initial) != 1 || initial[0].Role != "owner" || initial[0].Email != alice.Email {
		t.Fatalf("unexpected initial members: %+v", initial)
	}

	invite := doJSON(t, http.MethodPost, "/api/v1/teams/"+team.ID+"/members", map[string]string{
		"email": bob.Email,
		"role":  "member",
	}, aliceToken)
	expectStatus(t, invite, http.StatusCreated)
	invited := decode[model.TeamInvitation](t, invite)
	if invited.UserID != bob.ID || invited.TeamID != team.ID || invited.Status != model.InvitationPending {
		t.Fatalf("unexpected invitation: %+v", invited)
	}
	memberList := doJSON(t, http.MethodGet, "/api/v1/teams/"+team.ID+"/members", nil, aliceToken)
	expectStatus(t, memberList, http.StatusOK)
	if len(decode[[]model.TeamMember](t, memberList)) != 1 {
		t.Fatal("invitation must not create a membership before acceptance")
	}
	bobTeams := doJSON(t, http.MethodGet, "/api/v1/teams", nil, bobToken)
	expectStatus(t, bobTeams, http.StatusOK)
	if containsTeam(decode[[]model.Team](t, bobTeams), team.ID) {
		t.Fatal("pending invitation must not appear among the recipient's teams")
	}
	retryInvite := doJSON(t, http.MethodPost, "/api/v1/teams/"+team.ID+"/members", map[string]string{
		"email": bob.Email, "role": "member",
	}, aliceToken)
	expectStatus(t, retryInvite, http.StatusCreated)
	if decode[model.TeamInvitation](t, retryInvite).ID != invited.ID {
		t.Fatal("repeated invitation must reuse the pending invitation")
	}

	unknown := doJSON(t, http.MethodPost, "/api/v1/teams/"+team.ID+"/members", map[string]string{
		"email": "nadie@integration.flowstate.test",
		"role":  "member",
	}, aliceToken)
	expectStatus(t, unknown, http.StatusNotFound)

	inbox := doJSON(t, http.MethodGet, "/api/v1/notifications", nil, bobToken)
	expectStatus(t, inbox, http.StatusOK)
	inviteCount := 0
	for _, item := range decode[[]model.Notification](t, inbox) {
		if item.Type == "invitation" && strings.Contains(item.Body, team.Name) && !item.Read {
			inviteCount++
			if item.Invitation == nil || item.Invitation.ID != invited.ID || item.Invitation.Status != model.InvitationPending {
				t.Fatalf("missing pending action in the inbox: %+v", item)
			}
		}
	}
	if inviteCount != 1 {
		t.Fatalf("expected one unread invitation, got %d", inviteCount)
	}
	responsePath := "/api/v1/notifications/" + invited.ID + "/invitation"
	accept := map[string]string{"decision": "accepted"}
	expectStatus(t, doJSON(t, http.MethodPatch, responsePath, accept, carolToken), http.StatusNotFound)
	expectStatus(t, doJSON(t, http.MethodPatch, responsePath, accept, bobToken), http.StatusNoContent)
	expectStatus(t, doJSON(t, http.MethodPatch, responsePath, accept, bobToken), http.StatusNoContent)
	expectStatus(t, doJSON(t, http.MethodPatch, responsePath, map[string]string{"decision": "rejected"}, bobToken), http.StatusConflict)
	inbox = doJSON(t, http.MethodGet, "/api/v1/notifications", nil, bobToken)
	expectStatus(t, inbox, http.StatusOK)
	accepted := findNotification(decode[[]model.Notification](t, inbox), invited.ID)
	if accepted == nil || !accepted.Read || accepted.Invitation == nil || accepted.Invitation.Status != model.InvitationAccepted {
		t.Fatalf("accepted invitation must be saved and read: %+v", accepted)
	}

	codePath := "/api/v1/teams/" + team.ID + "/join-code"
	expectStatus(t, doJSON(t, http.MethodGet, codePath, nil, bobToken), http.StatusForbidden)
	code := doJSON(t, http.MethodGet, codePath, nil, aliceToken)
	expectStatus(t, code, http.StatusOK)
	validToken := decode[map[string]string](t, code)["token"]
	joinPath := "/api/v1/teams/" + team.ID + "/join"
	expectStatus(t, doJSON(t, http.MethodPost, joinPath, map[string]string{"token": "invalid"}, carolToken), http.StatusForbidden)
	for _, actor := range []string{carolToken, aliceToken} {
		join := doJSON(t, http.MethodPost, joinPath, map[string]string{"token": validToken}, actor)
		expectStatus(t, join, http.StatusCreated)
		if actor == aliceToken && decode[model.TeamMember](t, join).Role != "owner" {
			t.Fatal("joining again must preserve the owner's role")
		}
	}

	finalMembers := doJSON(t, http.MethodGet, "/api/v1/teams/"+team.ID+"/members", nil, aliceToken)
	expectStatus(t, finalMembers, http.StatusOK)
	if len(decode[[]model.TeamMember](t, finalMembers)) != 3 {
		t.Fatal("expected three team members after invitation and join")
	}
}

func TestRejectInvitationAndJoinByCode(t *testing.T) {
	team := createTeam(t, aliceToken, unique("Equipo Rechazo"))
	invitePath := "/api/v1/teams/" + team.ID + "/members"
	invite := func() model.TeamInvitation {
		response := doJSON(t, http.MethodPost, invitePath, map[string]string{"email": carol.Email, "role": "mentor"}, aliceToken)
		expectStatus(t, response, http.StatusCreated)
		return decode[model.TeamInvitation](t, response)
	}
	first := invite()
	rejectPath := "/api/v1/notifications/" + first.ID + "/invitation"
	for range 2 {
		expectStatus(t, doJSON(t, http.MethodPatch, rejectPath, map[string]string{"decision": "rejected"}, carolToken), http.StatusNoContent)
	}
	teams := doJSON(t, http.MethodGet, "/api/v1/teams", nil, carolToken)
	expectStatus(t, teams, http.StatusOK)
	if containsTeam(decode[[]model.Team](t, teams), team.ID) {
		t.Fatal("rejecting an invitation must not grant membership")
	}
	second := invite()
	if second.ID == first.ID || second.Status != model.InvitationPending {
		t.Fatal("an invitation after rejection must be a new pending invitation")
	}
	code := doJSON(t, http.MethodGet, "/api/v1/teams/"+team.ID+"/join-code", nil, aliceToken)
	expectStatus(t, code, http.StatusOK)
	joined := doJSON(t, http.MethodPost, "/api/v1/teams/"+team.ID+"/join", map[string]string{
		"token": decode[map[string]string](t, code)["token"],
	}, carolToken)
	expectStatus(t, joined, http.StatusCreated)
	if decode[model.TeamMember](t, joined).Role != "member" {
		t.Fatal("joining by code must not inherit a pending mentor role")
	}
	inbox := doJSON(t, http.MethodGet, "/api/v1/notifications", nil, carolToken)
	expectStatus(t, inbox, http.StatusOK)
	notifs := decode[[]model.Notification](t, inbox)
	rejected, closed := findNotification(notifs, first.ID), findNotification(notifs, second.ID)
	if rejected == nil || rejected.Invitation == nil || rejected.Invitation.Status != model.InvitationRejected ||
		closed == nil || closed.Invitation == nil || closed.Invitation.Status != model.InvitationJoinedByCode {
		t.Fatalf("unexpected invitation history after rejecting and joining by code: %+v %+v", rejected, closed)
	}
}

func TestShareNoteToTeam(t *testing.T) {
	team := createTeam(t, aliceToken, unique("Equipo Share"))
	note := createNote(t, aliceToken, unique("Compartir"), "nota de equipo", nil)

	before := doJSON(t, http.MethodGet, "/api/v1/notes/"+note.ID, nil, bobToken)
	expectStatus(t, before, http.StatusNotFound)

	code := doJSON(t, http.MethodGet, "/api/v1/teams/"+team.ID+"/join-code", nil, aliceToken)
	expectStatus(t, code, http.StatusOK)
	expectStatus(t, doJSON(t, http.MethodPost, "/api/v1/teams/"+team.ID+"/join", map[string]string{
		"token": decode[map[string]string](t, code)["token"],
	}, bobToken), http.StatusCreated)

	share := doJSON(t, http.MethodPost, "/api/v1/notes/"+note.ID+"/share", map[string]string{
		"team_id": team.ID,
	}, aliceToken)
	expectStatus(t, share, http.StatusOK)
	shared := decode[model.Note](t, share)
	if shared.TeamID == nil || *shared.TeamID != team.ID {
		t.Fatalf("expected note shared with %s, got %+v", team.ID, shared.TeamID)
	}

	after := doJSON(t, http.MethodGet, "/api/v1/notes/"+note.ID, nil, bobToken)
	expectStatus(t, after, http.StatusOK)

	teamNotes := doJSON(t, http.MethodGet, "/api/v1/notes?team_id="+team.ID, nil, bobToken)
	expectStatus(t, teamNotes, http.StatusOK)
	if findNote(decode[[]model.Note](t, teamNotes), note.ID) == nil {
		t.Fatal("shared note is missing from the team notes list")
	}
}

// ---------------------------------------------------------------------------
// goals
// ---------------------------------------------------------------------------

func TestGoalsLifecycle(t *testing.T) {
	goal := createGoal(t, aliceToken, unique("Meta"), 10)
	if goal.Current != 0 || goal.Target != 10 {
		t.Fatalf("unexpected goal: %+v", goal)
	}

	list := doJSON(t, http.MethodGet, "/api/v1/goals", nil, aliceToken)
	expectStatus(t, list, http.StatusOK)
	if !containsGoal(decode[[]model.Goal](t, list), goal.ID) {
		t.Fatal("created goal is missing from the list")
	}

	get := doJSON(t, http.MethodGet, "/api/v1/goals/"+goal.ID, nil, aliceToken)
	expectStatus(t, get, http.StatusOK)

	newTarget := 20.0
	patch := doJSON(t, http.MethodPatch, "/api/v1/goals/"+goal.ID, map[string]interface{}{
		"title":  unique("Meta Editada"),
		"target": newTarget,
	}, aliceToken)
	expectStatus(t, patch, http.StatusOK)
	if decode[model.Goal](t, patch).Target != newTarget {
		t.Fatal("goal target was not updated")
	}

	progress := doJSON(t, http.MethodPost, "/api/v1/goals/"+goal.ID+"/progress", map[string]float64{"amount": 5}, aliceToken)
	expectStatus(t, progress, http.StatusOK)
	if decode[model.Goal](t, progress).Current != 5 {
		t.Fatal("goal progress was not recorded")
	}

	exceed := doJSON(t, http.MethodPost, "/api/v1/goals/"+goal.ID+"/progress", map[string]float64{"amount": 100}, aliceToken)
	expectStatus(t, exceed, http.StatusBadRequest)

	finish := doJSON(t, http.MethodPost, "/api/v1/goals/"+goal.ID+"/progress", map[string]float64{"amount": 15}, aliceToken)
	expectStatus(t, finish, http.StatusOK)
	if decode[model.Goal](t, finish).Current != newTarget {
		t.Fatal("goal did not reach its target")
	}

	other := doJSON(t, http.MethodGet, "/api/v1/goals/"+goal.ID, nil, bobToken)
	expectStatus(t, other, http.StatusNotFound)

	del := doJSON(t, http.MethodDelete, "/api/v1/goals/"+goal.ID, nil, aliceToken)
	expectStatus(t, del, http.StatusNoContent)
	expectStatus(t, doJSON(t, http.MethodGet, "/api/v1/goals/"+goal.ID, nil, aliceToken), http.StatusNotFound)
}

// ---------------------------------------------------------------------------
// tasks
// ---------------------------------------------------------------------------

func TestTasksLifecycleAndFilters(t *testing.T) {
	goal := createGoal(t, aliceToken, unique("Meta Tarea"), 5)

	created := doJSON(t, http.MethodPost, "/api/v1/tasks", map[string]interface{}{
		"title":   unique("Tarea"),
		"goal_id": goal.ID,
	}, aliceToken)
	expectStatus(t, created, http.StatusCreated)
	task := decode[model.Task](t, created)
	if task.Status != "todo" || task.GoalID == nil || *task.GoalID != goal.ID {
		t.Fatalf("unexpected task: %+v", task)
	}

	other := doJSON(t, http.MethodPost, "/api/v1/tasks", map[string]interface{}{
		"title": unique("Tarea Suelta"),
	}, aliceToken)
	expectStatus(t, other, http.StatusCreated)

	all := doJSON(t, http.MethodGet, "/api/v1/tasks", nil, aliceToken)
	expectStatus(t, all, http.StatusOK)
	if len(decode[[]model.Task](t, all)) < 2 {
		t.Fatal("expected at least two tasks")
	}

	byGoal := doJSON(t, http.MethodGet, "/api/v1/tasks?goal_id="+goal.ID, nil, aliceToken)
	expectStatus(t, byGoal, http.StatusOK)
	if got := decode[[]model.Task](t, byGoal); len(got) != 1 || got[0].ID != task.ID {
		t.Fatalf("unexpected tasks for goal: %+v", got)
	}

	update := doJSON(t, http.MethodPatch, "/api/v1/tasks/"+task.ID, map[string]string{
		"status": "done",
	}, aliceToken)
	expectStatus(t, update, http.StatusOK)
	if decode[model.Task](t, update).Status != "done" {
		t.Fatal("task status was not updated")
	}

	byStatus := doJSON(t, http.MethodGet, "/api/v1/tasks?status=done", nil, aliceToken)
	expectStatus(t, byStatus, http.StatusOK)
	if len(decode[[]model.Task](t, byStatus)) == 0 {
		t.Fatal("expected at least one done task")
	}

	forbidden := doJSON(t, http.MethodPatch, "/api/v1/tasks/"+task.ID, map[string]string{
		"status": "todo",
	}, bobToken)
	expectStatus(t, forbidden, http.StatusForbidden)

	expectStatus(t, doJSON(t, http.MethodDelete, "/api/v1/tasks/"+task.ID, nil, aliceToken), http.StatusNoContent)
	expectStatus(t, doJSON(t, http.MethodDelete, "/api/v1/tasks/"+task.ID, nil, aliceToken), http.StatusNotFound)
}

// ---------------------------------------------------------------------------
// graph, notifications and pagination
// ---------------------------------------------------------------------------

func TestGraphReturnsNotesAndEdges(t *testing.T) {
	targetTitle := unique("Nodo Destino")
	target := createNote(t, aliceToken, targetTitle, "nodo destino", nil)
	source := createNote(t, aliceToken, unique("Nodo Fuente"), "enlaza [[ "+targetTitle+" ]]", nil)

	recorder := doJSON(t, http.MethodGet, "/api/v1/graph", nil, aliceToken)
	expectStatus(t, recorder, http.StatusOK)
	graph := decode[model.GraphData](t, recorder)

	labels := make(map[string]string)
	for _, node := range graph.Nodes {
		labels[node.ID] = node.Label
	}
	if labels[target.ID] != targetTitle {
		t.Fatalf("target note missing from graph: %+v", graph.Nodes)
	}
	if _, ok := labels[source.ID]; !ok {
		t.Fatalf("source note missing from graph: %+v", graph.Nodes)
	}

	found := false
	for _, edge := range graph.Edges {
		if edge.Source == source.ID && edge.Target == target.ID {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected an edge from source to target, got %+v", graph.Edges)
	}
}

func TestConcurrentTaskCompletionCreatesOneNotification(t *testing.T) {
	title := unique("Tarea del buzón")
	created := doJSON(t, http.MethodPost, "/api/v1/tasks", map[string]string{"title": title}, aliceToken)
	expectStatus(t, created, http.StatusCreated)
	task := decode[model.Task](t, created)
	path := "/api/v1/tasks/" + task.ID
	var updates sync.WaitGroup
	for range 2 {
		updates.Add(1)
		go func() {
			defer updates.Done()
			result := doJSON(t, http.MethodPatch, path, map[string]string{"status": "done"}, aliceToken)
			expectStatus(t, result, http.StatusOK)
		}()
	}
	updates.Wait()
	for _, actor := range []string{aliceToken, bobToken} {
		list := doJSON(t, http.MethodGet, "/api/v1/notifications", nil, actor)
		expectStatus(t, list, http.StatusOK)
		count := 0
		for _, item := range decode[[]model.Notification](t, list) {
			if item.Type == "task" && item.Body == title && !item.Read {
				count++
			}
		}
		want := 0
		if actor == aliceToken {
			want = 1
		}
		if count != want {
			t.Fatalf("expected %d unread completion notifications, got %d", want, count)
		}
	}
}

func TestNotificationsListAndMarkRead(t *testing.T) {
	ctx := context.Background()
	first, err := testNotifRepo.Create(ctx, bob.ID, "task", unique("Notificación A"), "cuerpo A")
	if err != nil {
		t.Fatalf("create notification: %v", err)
	}
	second, err := testNotifRepo.Create(ctx, bob.ID, "reminder", unique("Notificación B"), "cuerpo B")
	if err != nil {
		t.Fatalf("create notification: %v", err)
	}

	list := doJSON(t, http.MethodGet, "/api/v1/notifications", nil, bobToken)
	expectStatus(t, list, http.StatusOK)
	notifications := decode[[]model.Notification](t, list)
	if findNotification(notifications, first.ID) == nil || findNotification(notifications, second.ID) == nil {
		t.Fatal("expected both notifications in the list")
	}

	markOne := doJSON(t, http.MethodPatch, "/api/v1/notifications", map[string]interface{}{
		"ids": []string{first.ID},
	}, bobToken)
	expectStatus(t, markOne, http.StatusNoContent)

	list = doJSON(t, http.MethodGet, "/api/v1/notifications", nil, bobToken)
	expectStatus(t, list, http.StatusOK)
	notifications = decode[[]model.Notification](t, list)
	if got := findNotification(notifications, first.ID); got == nil || !got.Read {
		t.Fatal("expected the first notification to be read")
	}
	if got := findNotification(notifications, second.ID); got == nil || got.Read {
		t.Fatal("expected the second notification to stay unread")
	}

	markAll := doJSON(t, http.MethodPatch, "/api/v1/notifications", map[string]interface{}{
		"ids": []string{},
	}, bobToken)
	expectStatus(t, markAll, http.StatusNoContent)

	list = doJSON(t, http.MethodGet, "/api/v1/notifications", nil, bobToken)
	expectStatus(t, list, http.StatusOK)
	for _, notification := range decode[[]model.Notification](t, list) {
		if !notification.Read {
			t.Fatalf("expected all notifications read, got %+v", notification)
		}
	}
}

func TestNotesPagination(t *testing.T) {
	for i := 0; i < 3; i++ {
		createNote(t, carolToken, unique(fmt.Sprintf("Paginada %d", i)), "contenido", nil)
	}

	limited := doJSON(t, http.MethodGet, "/api/v1/notes?limit=2&offset=0", nil, carolToken)
	expectStatus(t, limited, http.StatusOK)
	if got := decode[[]model.Note](t, limited); len(got) != 2 {
		t.Fatalf("expected 2 notes with limit=2, got %d", len(got))
	}

	empty := doJSON(t, http.MethodGet, "/api/v1/notes?limit=2&offset=1000", nil, carolToken)
	expectStatus(t, empty, http.StatusOK)
	if got := decode[[]model.Note](t, empty); len(got) != 0 {
		t.Fatalf("expected an empty page, got %d notes", len(got))
	}
}

func TestValidationErrors(t *testing.T) {
	expectStatus(t, doRaw(t, http.MethodPost, "/api/v1/notes", []byte("{"), aliceToken), http.StatusBadRequest)

	badGoal := doJSON(t, http.MethodPost, "/api/v1/goals", map[string]interface{}{
		"title":  "Meta inválida",
		"target": 0,
		"unit":   "x",
	}, aliceToken)
	expectStatus(t, badGoal, http.StatusBadRequest)
	expectErrorCode(t, badGoal, model.ErrValidation.Error())

	badTeam := doJSON(t, http.MethodPost, "/api/v1/teams", map[string]string{
		"name": "Equipo inválido",
		"slug": "slug invalido",
	}, aliceToken)
	expectStatus(t, badTeam, http.StatusBadRequest)

	badInvite := doJSON(t, http.MethodPost, "/api/v1/teams/"+uuid.NewString()+"/members", map[string]string{
		"email": "no-es-email",
		"role":  "member",
	}, aliceToken)
	expectStatus(t, badInvite, http.StatusBadRequest)
}

// ---------------------------------------------------------------------------
// tiny collection helpers
// ---------------------------------------------------------------------------

func findNote(notes []model.Note, id string) *model.Note {
	for i := range notes {
		if notes[i].ID == id {
			return &notes[i]
		}
	}
	return nil
}

func containsTeam(teams []model.Team, id string) bool {
	for _, team := range teams {
		if team.ID == id {
			return true
		}
	}
	return false
}

func containsGoal(goals []model.Goal, id string) bool {
	for _, goal := range goals {
		if goal.ID == id {
			return true
		}
	}
	return false
}

func findNotification(notifications []model.Notification, id string) *model.Notification {
	// Keep the helper deterministic even though the API returns newest first.
	sort.SliceStable(notifications, func(i, j int) bool {
		return notifications[i].ID < notifications[j].ID
	})
	for i := range notifications {
		if notifications[i].ID == id {
			return &notifications[i]
		}
	}
	return nil
}

package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
)

const (
	authCookieName       = "vnb_session"
	authSessionDuration  = 12 * time.Hour
	passwordHashMemory   = 64 * 1024
	passwordHashTime     = 3
	passwordHashThreads  = 2
	passwordHashKeyBytes = 32
	passwordSaltBytes    = 16
)

func validatePassword(password string) error {
	if len(password) < 12 || len(password) > 128 {
		return errors.New("пароль должен содержать не менее 12 символов и не более 128 байт")
	}
	return nil
}

func hashPassword(password string) (string, error) {
	if err := validatePassword(password); err != nil {
		return "", err
	}
	salt := make([]byte, passwordSaltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}
	hash := argon2.IDKey([]byte(password), salt, passwordHashTime, passwordHashMemory, passwordHashThreads, passwordHashKeyBytes)
	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		passwordHashMemory, passwordHashTime, passwordHashThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash)), nil
}

func verifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" || parts[2] != "v=19" {
		return false
	}
	var memory, iterations, threads uint32
	for _, parameter := range strings.Split(parts[3], ",") {
		key, value, ok := strings.Cut(parameter, "=")
		if !ok {
			return false
		}
		parsed, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			return false
		}
		switch key {
		case "m":
			memory = uint32(parsed)
		case "t":
			iterations = uint32(parsed)
		case "p":
			threads = uint32(parsed)
		default:
			return false
		}
	}
	if memory < 8*threads || memory > 256*1024 || iterations == 0 || iterations > 10 || threads == 0 || threads > 8 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) < 16 || len(salt) > 64 {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(expected) < 16 || len(expected) > 64 {
		return false
	}
	actual := argon2.IDKey([]byte(password), salt, iterations, memory, uint8(threads), uint32(len(expected)))
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

func (s *server) ensureLocalAuth(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `
		IF COL_LENGTH(N'dbo.employees', N'password_hash') IS NULL
			ALTER TABLE dbo.employees ADD password_hash NVARCHAR(255) NULL;
		IF COL_LENGTH(N'dbo.employees', N'last_login_at') IS NULL
			ALTER TABLE dbo.employees ADD last_login_at DATETIME2(0) NULL;
		IF OBJECT_ID(N'dbo.auth_sessions', N'U') IS NULL
		BEGIN
			CREATE TABLE dbo.auth_sessions (
				session_hash BINARY(32) NOT NULL CONSTRAINT PK_auth_sessions PRIMARY KEY,
				employee_login NVARCHAR(200) NOT NULL,
				expires_at DATETIME2(0) NOT NULL,
				created_at DATETIME2(0) NOT NULL CONSTRAINT DF_auth_sessions_created_at DEFAULT (SYSUTCDATETIME()),
				CONSTRAINT FK_auth_sessions_employee FOREIGN KEY (employee_login)
					REFERENCES dbo.employees(login) ON DELETE CASCADE
			);
			CREATE INDEX IX_auth_sessions_expiration ON dbo.auth_sessions(expires_at);
		END;`); err != nil {
		return fmt.Errorf("create local authentication schema: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM dbo.auth_sessions WHERE expires_at <= SYSUTCDATETIME()`); err != nil {
		return fmt.Errorf("remove expired sessions: %w", err)
	}

	login := strings.TrimSpace(os.Getenv("AUTH_BOOTSTRAP_LOGIN"))
	password := os.Getenv("AUTH_BOOTSTRAP_PASSWORD")
	if login == "" && password == "" {
		return nil
	}
	if login == "" || password == "" {
		return errors.New("AUTH_BOOTSTRAP_LOGIN and AUTH_BOOTSTRAP_PASSWORD must be configured together")
	}
	if !validLogin(login) {
		return errors.New("AUTH_BOOTSTRAP_LOGIN is invalid")
	}
	if err := validatePassword(password); err != nil {
		return fmt.Errorf("AUTH_BOOTSTRAP_PASSWORD: %w", err)
	}

	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return fmt.Errorf("begin bootstrap administrator transaction: %w", err)
	}
	defer tx.Rollback()

	var existing string
	err = tx.QueryRowContext(ctx, `SELECT login FROM dbo.employees WITH (UPDLOCK, HOLDLOCK) WHERE login=@login`,
		sql.Named("login", login)).Scan(&existing)
	if errors.Is(err, sql.ErrNoRows) {
		hash, hashErr := hashPassword(password)
		if hashErr != nil {
			return fmt.Errorf("hash bootstrap password: %w", hashErr)
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO dbo.employees (login,display_name,email,department_id,job_title,is_active,password_hash)
			VALUES (@login,@display,@email,NULL,N'',1,@passwordHash)`,
			sql.Named("login", login), sql.Named("display", login), sql.Named("email", ""),
			sql.Named("passwordHash", hash))
		if err != nil {
			return fmt.Errorf("create bootstrap administrator: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("check bootstrap administrator: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `
		IF NOT EXISTS (SELECT 1 FROM dbo.employee_roles WITH (UPDLOCK, HOLDLOCK)
			WHERE employee_login=@login AND role_name=N'vnb:administrator')
			INSERT INTO dbo.employee_roles (employee_login,role_name,assigned_by)
			VALUES (@login,N'vnb:administrator',N'system')`,
		sql.Named("login", login)); err != nil {
		return fmt.Errorf("assign bootstrap administrator role: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit bootstrap administrator: %w", err)
	}
	return nil
}

func (s *server) identityMiddleware(next http.Handler) http.Handler {
	if s.authMode != "local" {
		return identityMiddleware(next)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/setup.html" && !isLoopbackRequest(r) {
			http.NotFound(w, r)
			return
		}
		if isLocalAuthPublicPath(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		cookie, err := r.Cookie(authCookieName)
		if err != nil || len(cookie.Value) > 128 || cookie.Value == "" {
			requireLogin(w, r)
			return
		}
		sessionHash := sha256.Sum256([]byte(cookie.Value))
		var login string
		var active bool
		err = s.db.QueryRowContext(r.Context(), `
			SELECT e.login, e.is_active
			FROM dbo.auth_sessions s
			INNER JOIN dbo.employees e ON e.login=s.employee_login
			WHERE s.session_hash=@hash AND s.expires_at>SYSUTCDATETIME()`,
			sql.Named("hash", sessionHash[:])).Scan(&login, &active)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && !active) {
			requireLogin(w, r)
			return
		}
		if err != nil {
			log.Printf("session lookup failed: %v", err)
			writeError(w, http.StatusInternalServerError, "не удалось проверить сессию")
			return
		}
		roles, err := s.employeeRoles(r.Context(), login)
		if err != nil {
			log.Printf("session role lookup failed: %v", err)
			writeError(w, http.StatusInternalServerError, "не удалось проверить права пользователя")
			return
		}
		ctx := context.WithValue(r.Context(), identityKey{}, login)
		ctx = context.WithValue(ctx, rolesKey{}, roles)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func isLocalAuthPublicPath(path string) bool {
	switch path {
	case "/api/health", "/api/auth/mode", "/api/auth/login", "/api/auth/logout",
		"/api/auth/setup/status", "/api/auth/setup", "/login.html", "/setup.html":
		return true
	default:
		return strings.HasPrefix(path, "/assets/")
	}
}

func requireLogin(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeError(w, http.StatusUnauthorized, "требуется вход")
		return
	}
	http.Redirect(w, r, "/login.html", http.StatusSeeOther)
}

func (s *server) employeeRoles(ctx context.Context, login string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT role_name FROM dbo.employee_roles WHERE employee_login=@login ORDER BY role_name`,
		sql.Named("login", login))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	roles := make([]string, 0)
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			return nil, err
		}
		roles = append(roles, strings.ToLower(role))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return roles, nil
}

func (s *server) authModeInfo(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"mode": s.authMode})
}

func (s *server) authMe(w http.ResponseWriter, r *http.Request) {
	login, ok := r.Context().Value(identityKey{}).(string)
	if !ok || login == "" {
		writeError(w, http.StatusUnauthorized, "требуется вход")
		return
	}
	roles, _ := r.Context().Value(rolesKey{}).([]string)
	sections, _ := r.Context().Value(sectionPermissionsKey{}).([]string)
	writeJSON(w, http.StatusOK, map[string]any{
		"login": login, "roles": roles, "sections": sections,
	})
}

func (s *server) authLogin(w http.ResponseWriter, r *http.Request) {
	if s.authMode != "local" {
		writeError(w, http.StatusForbidden, "вход по паролю отключён")
		return
	}
	var input struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}
	if err := decodeAuthJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "проверьте логин и пароль")
		return
	}
	input.Login = strings.TrimSpace(input.Login)
	if !validLogin(input.Login) || len(input.Password) > 128 {
		writeError(w, http.StatusUnauthorized, "неверный логин или пароль")
		return
	}
	var passwordHash sql.NullString
	var active bool
	err := s.db.QueryRowContext(r.Context(), `
		SELECT password_hash, is_active FROM dbo.employees WHERE login=@login`,
		sql.Named("login", input.Login)).Scan(&passwordHash, &active)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && (!active || !passwordHash.Valid || !verifyPassword(input.Password, passwordHash.String))) {
		writeError(w, http.StatusUnauthorized, "неверный логин или пароль")
		return
	}
	if err != nil {
		log.Printf("employee login lookup failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось выполнить вход")
		return
	}
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		log.Printf("session token generation failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать сессию")
		return
	}
	tokenValue := base64.RawURLEncoding.EncodeToString(token)
	sessionHash := sha256.Sum256([]byte(tokenValue))
	expiresAt := time.Now().UTC().Add(authSessionDuration)
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		log.Printf("session transaction begin failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать сессию")
		return
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(r.Context(), `
		INSERT INTO dbo.auth_sessions (session_hash,employee_login,expires_at)
		VALUES (@hash,@login,@expiresAt)`,
		sql.Named("hash", sessionHash[:]), sql.Named("login", input.Login),
		sql.Named("expiresAt", expiresAt)); err != nil {
		log.Printf("session creation failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать сессию")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
		UPDATE dbo.employees SET last_login_at=SYSUTCDATETIME() WHERE login=@login`,
		sql.Named("login", input.Login)); err != nil {
		log.Printf("employee last login update failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить время входа")
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("session transaction commit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать сессию")
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: authCookieName, Value: tokenValue, Path: "/", Expires: expiresAt,
		MaxAge: int(authSessionDuration.Seconds()), HttpOnly: true, Secure: s.sessionCookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
	writeJSON(w, http.StatusOK, map[string]string{"login": input.Login})
}

func (s *server) authLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(authCookieName); s.authMode == "local" && err == nil && cookie.Value != "" {
		sessionHash := sha256.Sum256([]byte(cookie.Value))
		if _, err := s.db.ExecContext(r.Context(), `DELETE FROM dbo.auth_sessions WHERE session_hash=@hash`,
			sql.Named("hash", sessionHash[:])); err != nil {
			log.Printf("session deletion failed: %v", err)
			writeError(w, http.StatusInternalServerError, "не удалось завершить сессию")
			return
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name: authCookieName, Value: "", Path: "/", Expires: time.Unix(1, 0),
		MaxAge: -1, HttpOnly: true, Secure: s.sessionCookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) authSetupStatus(w http.ResponseWriter, r *http.Request) {
	if s.authMode != "local" {
		writeJSON(w, http.StatusOK, map[string]bool{"needsSetup": false})
		return
	}
	if !isLoopbackRequest(r) {
		writeJSON(w, http.StatusOK, map[string]bool{"needsSetup": false})
		return
	}
	needsSetup, err := s.needsInitialAdministrator(r.Context())
	if err != nil {
		log.Printf("initial administrator status lookup failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось проверить начальную настройку")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"needsSetup": needsSetup})
}

func (s *server) needsInitialAdministrator(ctx context.Context) (bool, error) {
	var exists bool
	err := s.db.QueryRowContext(ctx, `
		SELECT CONVERT(BIT, CASE WHEN EXISTS (
			SELECT 1
			FROM dbo.employee_roles er
			INNER JOIN dbo.employees e ON e.login=er.employee_login
			WHERE er.role_name=N'vnb:administrator' AND e.is_active=1
				AND e.password_hash IS NOT NULL
		) THEN 1 ELSE 0 END)`).Scan(&exists)
	return !exists, err
}

func (s *server) authSetup(w http.ResponseWriter, r *http.Request) {
	if s.authMode != "local" {
		writeError(w, http.StatusForbidden, "начальная настройка выключена")
		return
	}
	if !isLoopbackRequest(r) {
		writeError(w, http.StatusForbidden, "начальную настройку можно выполнить только на этом компьютере")
		return
	}
	var input struct {
		Login       string `json:"login"`
		DisplayName string `json:"displayName"`
		Password    string `json:"password"`
	}
	if err := decodeAuthJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "проверьте данные администратора")
		return
	}
	input.Login = strings.TrimSpace(input.Login)
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	if !validLogin(input.Login) || input.DisplayName == "" || len([]rune(input.DisplayName)) > 200 {
		writeError(w, http.StatusBadRequest, "проверьте логин и имя администратора")
		return
	}
	if err := validatePassword(input.Password); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	hash, err := hashPassword(input.Password)
	if err != nil {
		log.Printf("initial administrator password hashing failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать пароль администратора")
		return
	}
	tx, err := s.db.BeginTx(r.Context(), &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		log.Printf("initial administrator transaction failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать администратора")
		return
	}
	defer tx.Rollback()

	var existing string
	err = tx.QueryRowContext(r.Context(), `
		SELECT TOP (1) e.login
		FROM dbo.employees e WITH (UPDLOCK, HOLDLOCK)
		INNER JOIN dbo.employee_roles er ON er.employee_login=e.login
		WHERE er.role_name=N'vnb:administrator' AND e.is_active=1
			AND e.password_hash IS NOT NULL`).Scan(&existing)
	if err == nil {
		writeError(w, http.StatusConflict, "администратор уже создан")
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		log.Printf("initial administrator lookup failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось проверить начальную настройку")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
		INSERT INTO dbo.employees (login,display_name,email,department_id,job_title,is_active,password_hash)
		VALUES (@login,@display,@email,NULL,N'',1,@passwordHash)`,
		sql.Named("login", input.Login), sql.Named("display", input.DisplayName),
		sql.Named("email", ""), sql.Named("passwordHash", hash)); err != nil {
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "пользователь с таким логином уже существует")
			return
		}
		log.Printf("initial administrator insert failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать администратора")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
		INSERT INTO dbo.employee_roles (employee_login,role_name,assigned_by)
		VALUES (@login,N'vnb:administrator',@actor)`,
		sql.Named("login", input.Login), sql.Named("actor", input.Login)); err != nil {
		log.Printf("initial administrator role assignment failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось назначить права администратора")
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("initial administrator commit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить администратора")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"login": input.Login})
}

func decodeAuthJSON(w http.ResponseWriter, r *http.Request, destination any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("multiple JSON values")
		}
		return err
	}
	return nil
}

func validLogin(login string) bool {
	return login != "" && len([]rune(login)) <= 200 && !strings.ContainsAny(login, "\r\n")
}

func isLoopbackRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = strings.Trim(r.RemoteAddr, "[]")
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func isUniqueViolation(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "duplicate key") || strings.Contains(message, "unique index")
}

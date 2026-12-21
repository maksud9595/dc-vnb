package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/skip2/go-qrcode"
	"golang.org/x/crypto/argon2"
)

const (
	authCookieName  = "vnb_session"
	authSessionTTL  = 12 * time.Hour
	totpStep        = 30
	totpSecretBytes = 20
	argonMemory     = 19 * 1024
	argonIterations = 2
	argonThreads    = 1
	argonKeyLength  = 32
)

func (s *server) ensureLocalAuth(ctx context.Context) error {
	if !s.sessionCookieSecure && env("APP_ENV", "development") != "development" {
		return errors.New("set AUTH_COOKIE_SECURE=true when using local authentication outside development")
	}
	if _, err := s.db.ExecContext(ctx, `
		ALTER TABLE employees ADD COLUMN IF NOT EXISTS password_hash VARCHAR(255)`); err != nil {
		return fmt.Errorf("add employee password hashes: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, `
		ALTER TABLE employees ADD COLUMN IF NOT EXISTS totp_secret VARCHAR(64)`); err != nil {
		return fmt.Errorf("add employee TOTP secret: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, `
		ALTER TABLE employees ADD COLUMN IF NOT EXISTS totp_enabled BOOLEAN NOT NULL DEFAULT FALSE`); err != nil {
		return fmt.Errorf("add employee TOTP status: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, `
		ALTER TABLE employees ADD COLUMN IF NOT EXISTS totp_last_counter BIGINT`); err != nil {
		return fmt.Errorf("add employee TOTP replay counter: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS auth_sessions (
			session_hash BYTEA PRIMARY KEY CHECK (octet_length(session_hash) = 32),
			employee_login VARCHAR(200) NOT NULL REFERENCES employees(login) ON DELETE CASCADE,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`); err != nil {
		return fmt.Errorf("create authentication tables: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE INDEX IF NOT EXISTS ix_auth_sessions_expiration ON auth_sessions(expires_at)`); err != nil {
		return fmt.Errorf("create authentication index: %w", err)
	}
	if err := s.bootstrapLocalAdmin(ctx); err != nil {
		return err
	}
	return nil
}

func (s *server) bootstrapLocalAdmin(ctx context.Context) error {
	login := strings.TrimSpace(os.Getenv("AUTH_BOOTSTRAP_LOGIN"))
	password := os.Getenv("AUTH_BOOTSTRAP_PASSWORD")
	if login == "" && password == "" {
		return nil
	}
	if login == "" || len([]rune(login)) > 200 || strings.ContainsAny(login, "\r\n") {
		return errors.New("AUTH_BOOTSTRAP_LOGIN must be a valid user login")
	}
	if err := validatePassword(password); err != nil {
		return fmt.Errorf("AUTH_BOOTSTRAP_PASSWORD: %w", err)
	}
	passwordHash, err := hashPassword(password)
	if err != nil {
		return fmt.Errorf("hash bootstrap password: %w", err)
	}
	totpSecret, err := generateTotpSecret()
	if err != nil {
		return fmt.Errorf("generate bootstrap TOTP secret: %w", err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin admin bootstrap: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `LOCK TABLE employee_roles IN EXCLUSIVE MODE`); err != nil {
		return fmt.Errorf("lock bootstrap account setup: %w", err)
	}

	var exists int
	err = tx.QueryRowContext(ctx, `
		SELECT 1 FROM employees WHERE login=@login FOR UPDATE`,
		sql.Named("login", login)).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO employees (login,display_name,password_hash,is_active,totp_secret,totp_enabled)
			VALUES (@login,@login,@passwordHash,TRUE,@totpSecret,FALSE)`,
			sql.Named("login", login), sql.Named("passwordHash", passwordHash),
			sql.Named("totpSecret", totpSecret))
	} else if err == nil {
		_, err = tx.ExecContext(ctx, `
			UPDATE employees SET password_hash=@passwordHash,is_active=TRUE,
				totp_secret=COALESCE(totp_secret,@totpSecret),totp_enabled=FALSE
			WHERE login=@login AND password_hash IS NULL`,
			sql.Named("login", login), sql.Named("passwordHash", passwordHash),
			sql.Named("totpSecret", totpSecret))
	}
	if err != nil {
		return fmt.Errorf("configure bootstrap account: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO employee_roles (employee_login,role_name,assigned_by)
		VALUES (@login,'vnb:administrator','local bootstrap')
		ON CONFLICT (employee_login, role_name) DO NOTHING`,
		sql.Named("login", login)); err != nil {
		return fmt.Errorf("grant bootstrap administrator role: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit bootstrap account: %w", err)
	}
	return nil
}

func validatePassword(password string) error {
	if len([]rune(password)) < 12 {
		return errors.New("password must be at least 12 characters")
	}
	if len(password) > 128 {
		return errors.New("password must not exceed 128 bytes")
	}
	return nil
}

func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(password), salt, argonIterations, argonMemory, argonThreads, argonKeyLength)
	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		argonMemory, argonIterations, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash)), nil
}

func verifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" {
		return false
	}
	parameters := strings.Split(parts[3], ",")
	if len(parameters) != 3 {
		return false
	}
	values := make(map[string]uint32, 3)
	for _, parameter := range parameters {
		key, value, ok := strings.Cut(parameter, "=")
		if !ok {
			return false
		}
		number, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			return false
		}
		values[key] = uint32(number)
	}
	memory, iterations, threads := values["m"], values["t"], values["p"]
	if memory < 8*1024 || memory > 128*1024 || iterations < 1 || iterations > 6 ||
		threads < 1 || threads > 4 {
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

func (s *server) authModeInfo(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"mode": s.authMode})
}

func (s *server) authSetupStatus(w http.ResponseWriter, r *http.Request) {
	if s.authMode != "local" {
		writeJSON(w, http.StatusOK, map[string]bool{"needsSetup": false})
		return
	}
	if !isLoopbackRequest(r) {
		writeError(w, http.StatusForbidden, "первоначальная настройка доступна только на этом компьютере")
		return
	}
	var configuredAdmins int
	if err := s.db.QueryRowContext(r.Context(), `
		SELECT COUNT(*)
		FROM employees e
		INNER JOIN employee_roles er ON er.employee_login=e.login
		WHERE e.is_active=TRUE AND e.password_hash IS NOT NULL
			AND er.role_name='vnb:administrator'`).Scan(&configuredAdmins); err != nil {
		log.Printf("local setup status query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось проверить начальную настройку")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"needsSetup": configuredAdmins == 0})
}

func (s *server) authSetup(w http.ResponseWriter, r *http.Request) {
	if s.authMode != "local" || !isLoopbackRequest(r) {
		writeError(w, http.StatusForbidden, "начальная настройка доступна только на этом компьютере")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	var input struct {
		Login       string `json:"login"`
		DisplayName string `json:"displayName"`
		Password    string `json:"password"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "проверьте данные администратора")
		return
	}
	input.Login = strings.TrimSpace(input.Login)
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	if input.Login == "" || len([]rune(input.Login)) > 200 ||
		strings.ContainsAny(input.Login, "\r\n") || input.DisplayName == "" ||
		len([]rune(input.DisplayName)) > 200 {
		writeError(w, http.StatusBadRequest, "укажите логин и имя длиной не более 200 символов")
		return
	}
	if err := validatePassword(input.Password); err != nil {
		writeError(w, http.StatusBadRequest, "пароль должен содержать не менее 12 символов и не более 128 байт")
		return
	}
	passwordHash, err := hashPassword(input.Password)
	if err != nil {
		log.Printf("initial administrator password hashing failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось настроить пароль")
		return
	}
	totpSecret, err := generateTotpSecret()
	if err != nil {
		log.Printf("initial administrator TOTP secret generation failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось настроить Google Authenticator")
		return
	}
	totpQR, err := totpQRBase64(totpSecret, input.Login)
	if err != nil {
		log.Printf("initial administrator TOTP QR generation failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать QR-код Google Authenticator")
		return
	}
	tx, err := s.db.BeginTx(r.Context(), &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		log.Printf("initial administrator setup transaction failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать администратора")
		return
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(r.Context(), `LOCK TABLE employee_roles IN EXCLUSIVE MODE`); err != nil {
		log.Printf("initial administrator setup lock failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать администратора")
		return
	}
	var configuredAdmins int
	if err := tx.QueryRowContext(r.Context(), `
		SELECT COUNT(*)
		FROM employee_roles er
		INNER JOIN employees e ON e.login=er.employee_login
		WHERE e.is_active=TRUE AND e.password_hash IS NOT NULL
			AND er.role_name='vnb:administrator'`).Scan(&configuredAdmins); err != nil {
		log.Printf("initial administrator check failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось проверить начальную настройку")
		return
	}
	if configuredAdmins > 0 {
		writeError(w, http.StatusConflict, "учётная запись администратора уже настроена")
		return
	}
	var employeeID int64
	err = tx.QueryRowContext(r.Context(), `
		INSERT INTO employees (login,display_name,password_hash,is_active,totp_secret,totp_enabled)
		VALUES (@login,@displayName,@passwordHash,TRUE,@totpSecret,FALSE)
		RETURNING id`,
		sql.Named("login", input.Login), sql.Named("displayName", input.DisplayName),
		sql.Named("passwordHash", passwordHash),
		sql.Named("totpSecret", totpSecret)).Scan(&employeeID)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") ||
			strings.Contains(strings.ToLower(err.Error()), "unique") {
			writeError(w, http.StatusConflict, "пользователь с таким логином уже существует")
			return
		}
		log.Printf("initial administrator insert failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать администратора")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
		INSERT INTO employee_roles (employee_login,role_name,assigned_by)
		VALUES (@login,'vnb:administrator','initial local setup')`,
		sql.Named("login", input.Login)); err != nil {
		log.Printf("initial administrator role assignment failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось назначить права администратора")
		return
	}
	if err := insertAudit(r.Context(), tx, "initial local setup", "Создание администратора",
		"employee", employeeID, clientIP(r)); err != nil {
		log.Printf("initial administrator audit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось записать действие в журнал аудита")
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("initial administrator setup commit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить администратора")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"login":       input.Login,
		"secret":      totpSecret,
		"otpauthUri":  totpURI(totpSecret, input.Login),
		"qrPngBase64": totpQR,
	})
}

func (s *server) authMe(w http.ResponseWriter, r *http.Request) {
	sections, _ := r.Context().Value(sectionPermissionsKey{}).([]string)
	sections = effectiveEmployeeSections(r.Context(), sections)
	if sections == nil {
		sections = []string{}
	}
	roles, _ := r.Context().Value(rolesKey{}).([]string)
	if roles == nil {
		roles = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"login": identity(r.Context()), "roles": roles, "sections": sections,
	})
}

func isLoopbackRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

type totpChallenge struct {
	Login     string
	Secret    string
	Setup     bool
	ExpiresAt time.Time
}

func generateTotpSecret() (string, error) {
	secret := make([]byte, totpSecretBytes)
	if _, err := rand.Read(secret); err != nil {
		return "", err
	}
	encoder := base32.StdEncoding.WithPadding(base32.NoPadding)
	return encoder.EncodeToString(secret), nil
}

func totpURI(secret, login string) string {
	return "otpauth://totp/" + url.QueryEscape("ДС ВНБ:"+login) +
		"?secret=" + url.QueryEscape(secret) +
		"&issuer=" + url.QueryEscape("ДС ВНБ") +
		"&algorithm=SHA1&digits=6&period=30"
}

func totpQRBase64(secret, login string) (string, error) {
	png, err := qrcode.Encode(totpURI(secret, login), qrcode.Medium, 240)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(png), nil
}

func totpCode(secret string, timestamp time.Time) (string, uint64, error) {
	decoded, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(secret))
	if err != nil {
		return "", 0, err
	}
	counter := uint64(timestamp.Unix()) / totpStep
	var counterBytes [8]byte
	binary.BigEndian.PutUint64(counterBytes[:], counter)
	mac := hmac.New(sha1.New, decoded)
	if _, err := mac.Write(counterBytes[:]); err != nil {
		return "", 0, err
	}
	sum := mac.Sum(nil)
	offset := int(sum[len(sum)-1] & 0x0f)
	value := (uint32(sum[offset]&0x7f) << 24) |
		(uint32(sum[offset+1]&0xff) << 16) |
		(uint32(sum[offset+2]&0xff) << 8) |
		uint32(sum[offset+3]&0xff)
	value %= 1000000
	return fmt.Sprintf("%06d", value), counter, nil
}

func verifyTotp(secret, code string, timestamp time.Time) (uint64, bool) {
	code = strings.TrimSpace(code)
	if len(code) != 6 {
		return 0, false
	}
	for i := range code {
		if code[i] < '0' || code[i] > '9' {
			return 0, false
		}
	}
	currentCounter := uint64(timestamp.Unix()) / totpStep
	for offset := int64(-1); offset <= 1; offset++ {
		candidateCounter := int64(currentCounter) + offset
		if candidateCounter < 0 {
			continue
		}
		candidateTime := time.Unix(int64(candidateCounter)*totpStep, 0)
		expected, counter, err := totpCode(secret, candidateTime)
		if err == nil && subtle.ConstantTimeCompare([]byte(expected), []byte(code)) == 1 {
			return counter, true
		}
	}
	return 0, false
}

func (s *server) createTotpChallenge(login, secret string, setup bool) string {
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return ""
	}
	token := hex.EncodeToString(tokenBytes)
	s.pendingTotpMu.Lock()
	s.pendingTotp[token] = totpChallenge{
		Login: login, Secret: secret, Setup: setup,
		ExpiresAt: time.Now().Add(5 * time.Minute),
	}
	for key, challenge := range s.pendingTotp {
		if time.Now().After(challenge.ExpiresAt) {
			delete(s.pendingTotp, key)
		}
	}
	s.pendingTotpMu.Unlock()
	return token
}

func (s *server) takeTotpChallenge(token string) (totpChallenge, bool) {
	s.pendingTotpMu.Lock()
	defer s.pendingTotpMu.Unlock()
	challenge, exists := s.pendingTotp[token]
	if !exists || time.Now().After(challenge.ExpiresAt) {
		delete(s.pendingTotp, token)
		return totpChallenge{}, false
	}
	delete(s.pendingTotp, token)
	return challenge, true
}

func (s *server) authLogin(w http.ResponseWriter, r *http.Request) {
	if s.authMode != "local" {
		writeError(w, http.StatusNotFound, "вход по паролю не включён")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	var input struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || input.Password == "" {
		writeError(w, http.StatusBadRequest, "укажите логин и пароль")
		return
	}
	input.Login = strings.TrimSpace(input.Login)
	if input.Login == "" || len([]rune(input.Login)) > 200 || len(input.Password) > 128 {
		writeError(w, http.StatusUnauthorized, "неверный логин или пароль")
		return
	}
	var passwordHash sql.NullString
	var active bool
	var totpSecret sql.NullString
	var totpEnabled bool
	err := s.db.QueryRowContext(r.Context(), `
		SELECT password_hash,is_active,totp_secret,totp_enabled FROM employees WHERE login=@login`,
		sql.Named("login", input.Login)).Scan(&passwordHash, &active, &totpSecret, &totpEnabled)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		log.Printf("local authentication lookup failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось выполнить вход")
		return
	}
	passwordMatches := false
	if err == nil && passwordHash.Valid {
		passwordMatches = verifyPassword(input.Password, passwordHash.String)
	} else {
		dummy := argon2.IDKey([]byte(input.Password), []byte("vnb-login-dummy-salt"), argonIterations, argonMemory, argonThreads, argonKeyLength)
		subtle.ConstantTimeCompare(dummy, make([]byte, argonKeyLength))
	}
	if errors.Is(err, sql.ErrNoRows) || !active || !passwordMatches {
		writeError(w, http.StatusUnauthorized, "неверный логин или пароль")
		return
	}
	setupRequired := !totpEnabled || !totpSecret.Valid || totpSecret.String == ""
	secret := ""
	if setupRequired {
		if totpSecret.Valid && totpSecret.String != "" {
			secret = totpSecret.String
		} else {
			var err error
			secret, err = generateTotpSecret()
			if err != nil {
				log.Printf("TOTP secret generation failed: %v", err)
				writeError(w, http.StatusInternalServerError, "не удалось подготовить двухфакторную аутентификацию")
				return
			}
			if _, err := s.db.ExecContext(r.Context(), `
				UPDATE employees SET totp_secret=@secret,totp_enabled=FALSE
				WHERE login=@login`,
				sql.Named("secret", secret), sql.Named("login", input.Login)); err != nil {
				log.Printf("TOTP secret save failed: %v", err)
				writeError(w, http.StatusInternalServerError, "не удалось подготовить двухфакторную аутентификацию")
				return
			}
		}
	} else {
		secret = totpSecret.String
	}
	challenge := s.createTotpChallenge(input.Login, secret, setupRequired)
	if challenge == "" {
		writeError(w, http.StatusInternalServerError, "не удалось подготовить двухфакторную аутентификацию")
		return
	}
	uri := totpURI(secret, input.Login)
	qr, err := totpQRBase64(secret, input.Login)
	if err != nil {
		log.Printf("TOTP QR generation failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось подготовить QR-код")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":        "totpRequired",
		"challenge":     challenge,
		"setupRequired": setupRequired,
		"secret":        secret,
		"otpauthUri":    uri,
		"qrPngBase64":   qr,
	})
}

func (s *server) createAuthSession(w http.ResponseWriter, r *http.Request, login string) bool {
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		log.Printf("local session token generation failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось выполнить вход")
		return false
	}
	tokenText := hex.EncodeToString(token)
	sessionHash := sha256.Sum256([]byte(tokenText))
	expiresAt := time.Now().UTC().Add(authSessionTTL)
	if _, err := s.db.ExecContext(r.Context(), `
		DELETE FROM auth_sessions WHERE expires_at<=CURRENT_TIMESTAMP`); err != nil {
		log.Printf("expired session cleanup failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось выполнить вход")
		return false
	}
	if _, err := s.db.ExecContext(r.Context(), `
		INSERT INTO auth_sessions (session_hash,employee_login,expires_at)
		VALUES (@hash,@login,@expiresAt)`,
		sql.Named("hash", sessionHash[:]), sql.Named("login", login),
		sql.Named("expiresAt", expiresAt)); err != nil {
		log.Printf("local session creation failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось выполнить вход")
		return false
	}
	http.SetCookie(w, &http.Cookie{
		Name: authCookieName, Value: tokenText, Path: "/", HttpOnly: true,
		Secure: s.sessionCookieSecure || r.TLS != nil, SameSite: http.SameSiteStrictMode,
		Expires: expiresAt, MaxAge: int(authSessionTTL.Seconds()),
	})
	writeJSON(w, http.StatusOK, map[string]string{"login": login})
	return true
}

func (s *server) authTotpConfirm(w http.ResponseWriter, r *http.Request) {
	if s.authMode != "local" {
		writeError(w, http.StatusNotFound, "вход по паролю не включён")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 2<<10)
	var input struct {
		Challenge string `json:"challenge"`
		Code      string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "укажите код Google Authenticator")
		return
	}
	challenge, ok := s.takeTotpChallenge(strings.TrimSpace(input.Challenge))
	if !ok {
		writeError(w, http.StatusUnauthorized, "срок действия запроса входа истёк. Повторите вход")
		return
	}
	counter, valid := verifyTotp(challenge.Secret, input.Code, time.Now())
	if !valid {
		writeError(w, http.StatusUnauthorized, "неверный код Google Authenticator")
		return
	}
	if challenge.Setup {
		result, err := s.db.ExecContext(r.Context(), `
			UPDATE employees
			SET totp_secret=@secret,totp_enabled=TRUE,totp_last_counter=@counter
			WHERE login=@login`,
			sql.Named("secret", challenge.Secret),
			sql.Named("counter", int64(counter)),
			sql.Named("login", challenge.Login))
		if err != nil {
			log.Printf("TOTP setup failed: %v", err)
			writeError(w, http.StatusInternalServerError, "не удалось активировать Google Authenticator")
			return
		}
		if affected, _ := result.RowsAffected(); affected != 1 {
			writeError(w, http.StatusUnauthorized, "учётная запись не найдена")
			return
		}
	} else {
		result, err := s.db.ExecContext(r.Context(), `
			UPDATE employees
			SET totp_last_counter=@counter
			WHERE login=@login
				AND (totp_last_counter IS NULL OR totp_last_counter<@counter)
				AND totp_enabled=TRUE`,
			sql.Named("counter", int64(counter)),
			sql.Named("login", challenge.Login))
		if err != nil {
			log.Printf("TOTP replay check failed: %v", err)
			writeError(w, http.StatusInternalServerError, "не удалось проверить код")
			return
		}
		if affected, _ := result.RowsAffected(); affected != 1 {
			writeError(w, http.StatusUnauthorized, "код уже использован или недействителен")
			return
		}
	}
	s.createAuthSession(w, r, challenge.Login)
}

func (s *server) authLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(authCookieName); err == nil {
		if token, decodeErr := hex.DecodeString(cookie.Value); decodeErr == nil && len(token) == 32 {
			hash := sha256.Sum256([]byte(cookie.Value))
			if _, err := s.db.ExecContext(r.Context(), `
				DELETE FROM auth_sessions WHERE session_hash=@hash`, sql.Named("hash", hash[:])); err != nil {
				log.Printf("local session deletion failed: %v", err)
				writeError(w, http.StatusInternalServerError, "не удалось завершить сеанс")
				return
			}
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name: authCookieName, Value: "", Path: "/", HttpOnly: true,
		Secure: s.sessionCookieSecure || r.TLS != nil, SameSite: http.SameSiteStrictMode,
		MaxAge: -1,
	})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *server) identityMiddleware(next http.Handler) http.Handler {
	if s.authMode != "local" {
		return identityMiddleware(next)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			if origin := r.Header.Get("Origin"); origin != "" && !s.sameOrigin(r, origin) {
				writeError(w, http.StatusForbidden, "недопустимый источник запроса")
				return
			}
		}
		if r.Method == http.MethodGet && (r.URL.Path == "/" ||
			r.URL.Path == "/login.html" || r.URL.Path == "/setup.html" ||
			strings.HasPrefix(r.URL.Path, "/assets/")) ||
			r.URL.Path == "/api/auth/mode" || r.URL.Path == "/api/auth/login" ||
			r.URL.Path == "/api/auth/totp/confirm" ||
			r.URL.Path == "/api/auth/setup/status" || r.URL.Path == "/api/auth/setup" ||
			r.URL.Path == "/api/health" {
			next.ServeHTTP(w, r)
			return
		}
		cookie, err := r.Cookie(authCookieName)
		if err != nil || len(cookie.Value) != 64 {
			s.rejectUnauthenticated(w, r)
			return
		}
		if _, err := hex.DecodeString(cookie.Value); err != nil {
			s.rejectUnauthenticated(w, r)
			return
		}
		sessionHash := sha256.Sum256([]byte(cookie.Value))
		rows, err := s.db.QueryContext(r.Context(), `
			SELECT e.login,er.role_name
			FROM auth_sessions s
			INNER JOIN employees e ON e.login=s.employee_login AND e.is_active=TRUE
			LEFT JOIN employee_roles er ON er.employee_login=e.login
			WHERE s.session_hash=@hash AND s.expires_at>CURRENT_TIMESTAMP`,
			sql.Named("hash", sessionHash[:]))
		if err != nil {
			log.Printf("local session lookup failed: %v", err)
			writeError(w, http.StatusInternalServerError, "не удалось проверить сеанс")
			return
		}
		defer rows.Close()
		var user string
		roles := make([]string, 0)
		for rows.Next() {
			var login string
			var role sql.NullString
			if err := rows.Scan(&login, &role); err != nil {
				log.Printf("local session scan failed: %v", err)
				writeError(w, http.StatusInternalServerError, "не удалось проверить сеанс")
				return
			}
			user = login
			if role.Valid {
				roles = append(roles, role.String)
			}
		}
		if err := rows.Err(); err != nil {
			log.Printf("local session iteration failed: %v", err)
			writeError(w, http.StatusInternalServerError, "не удалось проверить сеанс")
			return
		}
		if user == "" {
			s.rejectUnauthenticated(w, r)
			return
		}
		ctx := context.WithValue(r.Context(), identityKey{}, user)
		ctx = context.WithValue(ctx, rolesKey{}, roles)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *server) sameOrigin(r *http.Request, origin string) bool {
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Host == "" || !strings.EqualFold(parsed.Host, r.Host) {
		return false
	}
	expectedScheme := "http"
	if r.TLS != nil || s.sessionCookieSecure {
		expectedScheme = "https"
	}
	return parsed.Scheme == expectedScheme
}

func (s *server) rejectUnauthenticated(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeError(w, http.StatusUnauthorized, "требуется вход в систему")
		return
	}
	http.Redirect(w, r, "/login.html", http.StatusSeeOther)
}

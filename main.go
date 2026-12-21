package main

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	_ "github.com/lib/pq"
)

type server struct {
	db                  *postgresDB
	authMode            string
	sessionCookieSecure bool
	pendingTotpMu       sync.Mutex
	pendingTotp         map[string]totpChallenge
}

type identityKey struct{}
type rolesKey struct{}

type document struct {
	ID           int64      `json:"id"`
	RegNumber    string     `json:"regNumber"`
	Title        string     `json:"title"`
	Type         string     `json:"type"`
	Owner        string     `json:"owner"`
	Version      string     `json:"version"`
	Status       string     `json:"status"`
	AccessLevel  string     `json:"accessLevel"`
	ApprovedAt   *time.Time `json:"approvedAt,omitempty"`
	EffectiveAt  *time.Time `json:"effectiveAt,omitempty"`
	ReviewAt     *time.Time `json:"reviewAt,omitempty"`
	Summary      string     `json:"summary"`
	Keywords     string     `json:"keywords"`
	ApprovalBody string     `json:"approvalBody"`
	ApprovalDate *time.Time `json:"approvalDate,omitempty"`
	Developer    string     `json:"developer"`
}

type dashboard struct {
	ActiveDocuments    int `json:"activeDocuments"`
	PendingApproval    int `json:"pendingApproval"`
	NeedsReview        int `json:"needsReview"`
	Acknowledged       int `json:"acknowledged"`
	MyAcknowledgements int `json:"myAcknowledgements"`
}

func main() {
	if err := loadEnvFile(".env"); err != nil {
		log.Fatalf("load .env: %v", err)
	}
	defaultAuthMode := "proxy"
	if env("APP_ENV", "development") == "development" {
		defaultAuthMode = "development"
	}
	authMode := env("AUTH_MODE", defaultAuthMode)
	if authMode != "development" && authMode != "proxy" && authMode != "local" {
		log.Fatalf("AUTH_MODE must be development, proxy or local")
	}
	if env("APP_ENV", "development") != "development" {
		if authMode == "development" {
			log.Fatal("AUTH_MODE=development is not allowed outside development")
		}
		if authMode == "proxy" && (os.Getenv("AUTH_USER_HEADER") == "" || os.Getenv("AUTH_ROLES_HEADER") == "") {
			log.Fatal("AUTH_USER_HEADER and AUTH_ROLES_HEADER must be configured for AUTH_MODE=proxy")
		}
	}
	db, err := openDatabase()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	s := &server{
		db:                  db,
		authMode:            authMode,
		sessionCookieSecure: env("AUTH_COOKIE_SECURE", "false") == "true",
		pendingTotp:         make(map[string]totpChallenge),
	}
	if err := s.ensureSectionPermissions(context.Background()); err != nil {
		log.Fatalf("configure section permissions: %v", err)
	}
	if authMode == "local" {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		if err := s.ensureLocalAuth(ctx); err != nil {
			cancel()
			log.Fatalf("configure local authentication: %v", err)
		}
		cancel()
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/auth/mode", s.authModeInfo)
	mux.HandleFunc("GET /api/auth/me", s.authMe)
	mux.HandleFunc("POST /api/auth/login", s.authLogin)
	mux.HandleFunc("POST /api/auth/totp/confirm", s.authTotpConfirm)
	mux.HandleFunc("POST /api/auth/logout", s.authLogout)
	mux.HandleFunc("GET /api/auth/setup/status", s.authSetupStatus)
	mux.HandleFunc("POST /api/auth/setup", s.authSetup)
	mux.HandleFunc("GET /api/health", s.health)
	mux.HandleFunc("GET /api/dashboard", s.dashboard)
	mux.HandleFunc("GET /api/document-types", s.documentTypes)
	mux.HandleFunc("GET /api/departments", s.departments)
	mux.HandleFunc("GET /api/documents", s.listDocuments)
	mux.HandleFunc("POST /api/documents", s.createDocument)
	mux.HandleFunc("GET /api/documents/{id}", s.getDocument)
	mux.HandleFunc("POST /api/documents/{id}/comments", s.addDocumentComment)
	mux.HandleFunc("POST /api/documents/{id}/files", s.uploadDocumentFile)
	mux.HandleFunc("GET /api/documents/{id}/files/{fileId}", s.downloadDocumentFile)
	mux.HandleFunc("GET /api/documents/{id}/files/{fileId}/preview", s.versionFilePreview)
	mux.HandleFunc("POST /api/documents/{id}/submit", s.submitForApproval)
	mux.HandleFunc("POST /api/documents/{id}/decisions", s.recordApprovalDecision)
	mux.HandleFunc("POST /api/documents/{id}/approve", s.registerApproval)
	mux.HandleFunc("POST /api/documents/{id}/versions", s.createVersion)
	mux.HandleFunc("GET /api/approvals/inbox", s.approvalInbox)
	mux.HandleFunc("GET /api/acknowledgements/inbox", s.acknowledgementInbox)
	mux.HandleFunc("GET /api/notifications", s.notificationsInbox)
	mux.HandleFunc("POST /api/notifications/{id}/read", s.markNotificationRead)
	mux.HandleFunc("GET /api/regulatory-acts", s.listRegulatoryActs)
	mux.HandleFunc("POST /api/regulatory-acts", s.createRegulatoryAct)
	mux.HandleFunc("PUT /api/regulatory-acts/{id}/status", s.updateRegulatoryActStatus)
	mux.HandleFunc("POST /api/documents/{id}/relations", s.createDocumentRelation)
	mux.HandleFunc("POST /api/documents/{id}/regulations", s.linkRegulatoryAct)
	mux.HandleFunc("GET /api/documents/{id}/targets", s.listDocumentTargets)
	mux.HandleFunc("PUT /api/documents/{id}/targets", s.addTargetAssignments)
	mux.HandleFunc("GET /api/admin/approval-routes", s.listApprovalRoutes)
	mux.HandleFunc("POST /api/admin/approval-routes", s.saveApprovalRoute)
	mux.HandleFunc("GET /api/admin/employees", s.listEmployees)
	mux.HandleFunc("POST /api/admin/employees", s.createEmployee)
	mux.HandleFunc("DELETE /api/admin/employees/{login}", s.deleteEmployee)
	mux.HandleFunc("PUT /api/admin/employees/{login}/roles", s.updateEmployeeRoles)
	mux.HandleFunc("POST /api/admin/employees/sync", s.syncEmployees)
	mux.HandleFunc("GET /api/admin/required-documents", s.listRequiredDocuments)
	mux.HandleFunc("PUT /api/admin/required-documents", s.setRequiredDocuments)
	mux.HandleFunc("GET /api/reports/{name}", s.exportReport)
	mux.HandleFunc("GET /api/audit", s.auditSearch)
	mux.HandleFunc("GET /api/search/content", s.searchDocuments)
	mux.HandleFunc("GET /api/review-queue", s.dashboardJobs)
	mux.HandleFunc("GET /api/templates/{typeID}", s.downloadDocumentTemplate)
	mux.HandleFunc("POST /api/import", s.importDocuments)
	mux.HandleFunc("GET /api/import/template.csv", s.importTemplate)
	mux.HandleFunc("POST /api/documents/{id}/acknowledge", s.acknowledge)
	mux.Handle("/", http.FileServer(http.Dir("web")))

	handler := securityHeaders(s.identityMiddleware(s.sectionPermissionMiddleware(auditRequestMiddleware(db, mux))))
	runContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		s.runScheduledTasks(runContext)
	}()
	addr := env("HTTP_ADDR", ":8080")
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Printf("HTTP listener failed: %v", err)
		stop()
		<-workerDone
		return
	}
	log.Printf("ДС - ВНБ listening on %s", addr)
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- httpServer.Serve(listener)
	}()
	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server stopped: %v", err)
		}
		stop()
	case <-runContext.Done():
		shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		if err := httpServer.Shutdown(shutdownContext); err != nil {
			log.Printf("HTTP server graceful shutdown failed: %v", err)
			if closeErr := httpServer.Close(); closeErr != nil {
				log.Printf("HTTP server close failed: %v", closeErr)
			}
		}
		cancel()
		if err := <-serverErrors; err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server stopped: %v", err)
		}
	}
	stop()
	<-workerDone
}

var managedEmployeeSections = []string{
	"home", "register", "approvals", "acknowledgements", "projects",
	"review", "requirements", "reports", "audit",
}

func validateEmployeeSections(sections []string) error {
	if sections == nil || len(sections) > len(managedEmployeeSections) {
		return errors.New("передайте список доступных разделов")
	}
	allowed := make(map[string]struct{}, len(managedEmployeeSections))
	for _, section := range managedEmployeeSections {
		allowed[section] = struct{}{}
	}
	seen := make(map[string]struct{}, len(sections))
	for i, section := range sections {
		section = strings.ToLower(strings.TrimSpace(section))
		if _, ok := allowed[section]; !ok {
			return fmt.Errorf("неизвестный раздел %q", section)
		}
		if _, duplicate := seen[section]; duplicate {
			return fmt.Errorf("раздел %q указан повторно", section)
		}
		seen[section] = struct{}{}
		sections[i] = section
	}
	return nil
}

func requiredSections(r *http.Request) []string {
	path, method := r.URL.Path, r.Method
	switch {
	case path == "/api/dashboard" && method == http.MethodGet:
		return []string{"home", "register"}
	case path == "/api/documents" && method == http.MethodGet:
		if r.URL.Query().Get("archive") == "true" {
			return nil
		}
		return []string{"register", "projects"}
	case path == "/api/documents" && method == http.MethodPost:
		return []string{"register"}
	case path == "/api/approvals/inbox":
		return []string{"approvals"}
	case path == "/api/acknowledgements/inbox":
		return []string{"acknowledgements"}
	case path == "/api/review-queue" && method == http.MethodGet:
		return []string{"review"}
	case strings.HasPrefix(path, "/api/reports/") && method == http.MethodGet:
		return []string{"reports"}
	case path == "/api/audit" && method == http.MethodGet:
		return []string{"audit"}
	case path == "/api/search/content" && method == http.MethodGet:
		return []string{"register"}
	case strings.HasPrefix(path, "/api/import") && (method == http.MethodPost || method == http.MethodGet):
		return []string{"register"}
	case strings.HasPrefix(path, "/api/regulatory-acts"):
		return []string{"requirements"}
	case strings.HasPrefix(path, "/api/documents/"):
		switch {
		case strings.HasSuffix(path, "/comments"):
			return []string{"register", "projects"}
		case strings.HasSuffix(path, "/decisions"):
			return []string{"approvals"}
		case strings.HasSuffix(path, "/acknowledge"):
			return []string{"acknowledgements"}
		case strings.HasSuffix(path, "/relations"),
			strings.HasSuffix(path, "/regulations"),
			strings.HasSuffix(path, "/targets"):
			return []string{"requirements"}
		case strings.HasSuffix(path, "/files"):
			if method == http.MethodPost {
				return []string{"register"}
			}
		case strings.Contains(path, "/files/"):
			if method == http.MethodPost {
				return []string{"register"}
			}
			return []string{"register", "projects", "review"}
		case strings.HasSuffix(path, "/submit"),
			strings.HasSuffix(path, "/approve"),
			strings.HasSuffix(path, "/versions"):
			return []string{"register"}
		case method == http.MethodGet:
			return []string{"register", "projects", "review"}
		}
	case strings.HasPrefix(path, "/api/templates/") && method == http.MethodGet:
		return []string{"register"}
	}
	return nil
}

func (s *server) ensureSectionPermissions(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS document_comments (
			id BIGSERIAL PRIMARY KEY,
			document_id BIGINT NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
			author_login VARCHAR(200) NOT NULL,
			comment TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`); err != nil {
		return fmt.Errorf("create document comments table: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS employee_section_settings (
			employee_login VARCHAR(200) PRIMARY KEY REFERENCES employees(login) ON DELETE CASCADE,
			configured_by VARCHAR(200) NOT NULL,
			configured_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`); err != nil {
		return fmt.Errorf("create section settings table: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS employee_section_permissions (
			employee_login VARCHAR(200) NOT NULL REFERENCES employee_section_settings(employee_login) ON DELETE CASCADE,
			section_key VARCHAR(40) NOT NULL CHECK (section_key IN
				('home','register','approvals','acknowledgements','projects','review','requirements','reports','audit')),
			granted_by VARCHAR(200) NOT NULL,
			granted_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (employee_login, section_key)
		)`); err != nil {
		return fmt.Errorf("create section permission tables: %w", err)
	}
	return nil
}

func (s *server) sectionPermissionMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		login, ok := r.Context().Value(identityKey{}).(string)
		if !ok || !strings.HasPrefix(r.URL.Path, "/api/") ||
			(strings.HasPrefix(r.URL.Path, "/api/auth/") && r.URL.Path != "/api/auth/me") ||
			r.URL.Path == "/api/health" {
			next.ServeHTTP(w, r)
			return
		}
		if s.authMode == "development" || hasRole(r.Context(), "vnb:administrator") {
			sections := effectiveEmployeeSections(r.Context(), nil)
			if s.authMode == "development" && !hasRole(r.Context(), "vnb:administrator") {
				sections = append([]string(nil), managedEmployeeSections...)
			}
			ctx := context.WithValue(r.Context(), sectionPermissionsKey{}, sections)
			ctx = context.WithValue(ctx, sectionPermissionsConfiguredKey{}, false)
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}
		rows, err := s.db.QueryContext(r.Context(), `
			SELECT CASE WHEN e.login IS NULL OR setting.employee_login IS NOT NULL THEN 1 ELSE 0 END, p.section_key
			FROM (VALUES (1)) AS seed(value)
			LEFT JOIN employees e ON e.login=@login
			LEFT JOIN employee_section_settings setting ON setting.employee_login=@login
			LEFT JOIN employee_section_permissions p ON p.employee_login=@login
			ORDER BY p.section_key`,
			sql.Named("login", login))
		if err != nil {
			log.Printf("section permission lookup failed: %v", err)
			writeError(w, http.StatusInternalServerError, "не удалось проверить доступ к разделу")
			return
		}
		sections := make([]string, 0, len(managedEmployeeSections))
		configured := false
		for rows.Next() {
			var isConfigured int
			var section sql.NullString
			if err := rows.Scan(&isConfigured, &section); err != nil {
				rows.Close()
				log.Printf("section permission scan failed: %v", err)
				writeError(w, http.StatusInternalServerError, "не удалось проверить доступ к разделу")
				return
			}
			configured = isConfigured == 1
			if section.Valid {
				sections = append(sections, section.String)
			}
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			log.Printf("section permission iteration failed: %v", err)
			writeError(w, http.StatusInternalServerError, "не удалось проверить доступ к разделу")
			return
		}
		rows.Close()
		if !configured {
			sections = append(sections[:0], managedEmployeeSections...)
		}
		ctx := context.WithValue(r.Context(), sectionPermissionsKey{}, sections)
		ctx = context.WithValue(ctx, sectionPermissionsConfiguredKey{}, configured)
		r = r.WithContext(ctx)
		archiveLookup := r.URL.Path == "/api/documents" &&
			r.Method == http.MethodGet && r.URL.Query().Get("archive") == "true"
		archiveLookupAllowed := archiveLookup && (hasRole(ctx, "vnb:administrator") ||
			(hasRole(ctx, "vnb:compliance-reviewer") && hasAnySection(ctx, "requirements")))
		if archiveLookup && !archiveLookupAllowed {
			writeError(w, http.StatusForbidden, "архив документов доступен администраторам и комплаенс-согласующим")
			return
		}
		if required := requiredSections(r); len(required) > 0 &&
			!hasAnySection(ctx, required...) && !archiveLookupAllowed {
			writeError(w, http.StatusForbidden, "у вашей учётной записи нет доступа к этому разделу")
			return
		}
		next.ServeHTTP(w, r)
	})
}

type sectionPermissionsKey struct{}
type sectionPermissionsConfiguredKey struct{}

func hasAnySection(ctx context.Context, allowed ...string) bool {
	sections, ok := ctx.Value(sectionPermissionsKey{}).([]string)
	if !ok {
		return false
	}

	for _, section := range sections {
		for _, candidate := range allowed {
			if section == candidate {
				return true
			}
		}
	}
	return false
}

func effectiveEmployeeSections(ctx context.Context, sections []string) []string {
	if hasRole(ctx, "vnb:administrator") {
		return append([]string(nil), managedEmployeeSections...)
	}
	return append([]string(nil), sections...)
}

func hasConfiguredSectionPermissions(ctx context.Context) bool {
	configured, _ := ctx.Value(sectionPermissionsConfiguredKey{}).(bool)
	return configured
}

func sectionCanAccessDocument(ctx context.Context, status string, reviewAt *time.Time) bool {
	if hasAnySection(ctx, "register") {
		return true
	}
	if hasAnySection(ctx, "projects") && status == "Черновик" {
		return true
	}
	if !hasAnySection(ctx, "review") || reviewAt == nil ||
		(status != "Действует" && status != "На пересмотре") {
		return false
	}
	return !reviewAt.After(time.Now().AddDate(0, 0, 60))
}

func openDatabase() (*postgresDB, error) {
	host := env("DB_HOST", "localhost")
	port, err := strconv.Atoi(env("DB_PORT", "5433"))
	if err != nil || port < 1 || port > 65535 {
		return nil, errors.New("DB_PORT must be a valid TCP port")
	}
	sslmode := env("DB_SSLMODE", "disable")
	switch sslmode {
	case "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
	default:
		return nil, errors.New("DB_SSLMODE must be a valid PostgreSQL SSL mode")
	}
	q := url.Values{}
	q.Set("sslmode", sslmode)
	u := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(env("DB_USER", "vnb"), os.Getenv("DB_PASSWORD")),
		Host:     net.JoinHostPort(host, strconv.Itoa(port)),
		Path:     "/" + env("DB_NAME", "vnb"),
		RawQuery: q.Encode(),
	}
	rawDB, err := sql.Open("postgres", u.String())
	if err != nil {
		return nil, fmt.Errorf("configure PostgreSQL connection: %w", err)
	}
	rawDB.SetMaxOpenConns(50)
	rawDB.SetMaxIdleConns(10)
	rawDB.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := rawDB.PingContext(ctx); err != nil {
		rawDB.Close()
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	return &postgresDB{DB: rawDB}, nil
}

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.db.PingContext(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *server) dashboard(w http.ResponseWriter, r *http.Request) {
	var result dashboard
	restricted := hasRole(r.Context(), "vnb:restricted", "vnb:administrator", "vnb:auditor")
	err := s.db.QueryRowContext(r.Context(), `
		SELECT
			COALESCE(SUM(CASE WHEN status = 'Действует' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'На согласовании' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'На пересмотре' OR (status = 'Действует' AND review_at < CAST(CURRENT_TIMESTAMP AS date)) THEN 1 ELSE 0 END), 0)
		FROM documents WHERE (@restricted = TRUE OR access_level = 'Общего доступа')`,
		sql.Named("restricted", restricted)).Scan(&result.ActiveDocuments, &result.PendingApproval, &result.NeedsReview)
	if err != nil {
		log.Printf("dashboard query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить показатели")
		return
	}
	err = s.db.QueryRowContext(r.Context(), `
		SELECT COALESCE(CAST(100.0 * SUM(CASE WHEN acknowledged_at IS NOT NULL THEN 1 ELSE 0 END)
			/ NULLIF(COUNT(*), 0) AS int), 0)
		FROM acknowledgements a INNER JOIN documents d ON d.id = a.document_id
		WHERE a.version = d.version AND (@restricted = TRUE OR d.access_level = 'Общего доступа')`,
		sql.Named("restricted", restricted)).Scan(&result.Acknowledged)
	if err != nil {
		log.Printf("acknowledgement dashboard query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить показатели ознакомления")
		return
	}
	actor := r.Context().Value(identityKey{}).(string)
	err = s.db.QueryRowContext(r.Context(), `
		SELECT COUNT(*) FROM acknowledgements a
		INNER JOIN documents d ON d.id = a.document_id
		WHERE a.employee = @actor AND a.acknowledged_at IS NULL
			AND d.status = 'Действует'
			AND a.version = d.version
			AND (@restricted = TRUE OR d.access_level = 'Общего доступа')`,
		sql.Named("actor", actor), sql.Named("restricted", restricted)).Scan(&result.MyAcknowledgements)
	if err != nil {
		log.Printf("pending acknowledgement query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить задания ознакомления")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *server) documentTypes(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.QueryContext(r.Context(), `
		SELECT id, name FROM document_types WHERE is_active = TRUE ORDER BY sort_order, name`)
	if err != nil {
		log.Printf("document type query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить виды документов")
		return
	}
	defer rows.Close()
	type item struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	items := make([]item, 0)
	for rows.Next() {
		var i item
		if err := rows.Scan(&i.ID, &i.Name); err != nil {
			log.Printf("document type scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения видов документов")
			return
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		log.Printf("document type iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения видов документов")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *server) departments(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.QueryContext(r.Context(), `
		SELECT id, name FROM departments ORDER BY name`)
	if err != nil {
		log.Printf("department query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить подразделения")
		return
	}
	defer rows.Close()
	type item struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	items := make([]item, 0)
	for rows.Next() {
		var i item
		if err := rows.Scan(&i.ID, &i.Name); err != nil {
			log.Printf("department scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения подразделений")
			return
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		log.Printf("department iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения подразделений")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *server) listDocuments(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	typeName := strings.TrimSpace(r.URL.Query().Get("type"))
	owner := strings.TrimSpace(r.URL.Query().Get("owner"))
	archive := r.URL.Query().Get("archive") == "true"
	if !archive && !hasAnySection(r.Context(), "register") && hasAnySection(r.Context(), "projects") {
		status = "Черновик"
	}
	restricted := hasRole(r.Context(), "vnb:restricted", "vnb:administrator", "vnb:auditor")
	effectiveYear := 0
	if r.URL.Query().Get("effectiveYear") == "current" {
		effectiveYear = time.Now().Year()
	}

	sqlQuery := `
		SELECT d.id, d.reg_number, d.title, t.name, dep.name,
			d.version, d.status, d.access_level, d.approved_at, d.effective_at,
			d.review_at, d.summary, d.keywords, COALESCE(NULLIF(d.approval_number, ''), d.approval_body),
			d.approval_date, d.developer
		FROM documents d
		INNER JOIN document_types t ON t.id = d.type_id
		INNER JOIN departments dep ON dep.id = d.department_id
		WHERE (@q = '' OR d.title LIKE '%' || @q || '%' OR d.reg_number LIKE '%' || @q || '%'
			OR d.keywords LIKE '%' || @q || '%' OR d.summary LIKE '%' || @q || '%'
			OR EXISTS (SELECT 1 FROM document_search_content c
				WHERE c.document_id = d.id AND c.version = d.version
					AND c.extracted_text LIKE '%' || @q || '%'))
			AND (@status = '' OR d.status = @status)
			AND (@type = '' OR t.name = @type)
			AND (@owner = '' OR dep.name = @owner)
			AND (@effectiveYear = 0 OR EXTRACT(YEAR FROM d.effective_at)::integer = @effectiveYear)
			AND (@restricted = TRUE OR d.access_level = 'Общего доступа')
			AND (@archive = TRUE OR d.status <> 'Утратил силу')
		ORDER BY CASE WHEN d.status = 'Действует' THEN 0 ELSE 1 END, d.reg_number
		LIMIT 200`
	rows, err := s.db.QueryContext(r.Context(), sqlQuery, sql.Named("q", query),
		sql.Named("status", status), sql.Named("type", typeName), sql.Named("owner", owner),
		sql.Named("effectiveYear", effectiveYear), sql.Named("archive", archive),
		sql.Named("restricted", restricted))
	if err != nil {
		log.Printf("document list query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить реестр")
		return
	}
	defer rows.Close()
	items := make([]document, 0)
	for rows.Next() {
		var d document
		if err := rows.Scan(&d.ID, &d.RegNumber, &d.Title, &d.Type, &d.Owner,
			&d.Version, &d.Status, &d.AccessLevel, &d.ApprovedAt, &d.EffectiveAt,
			&d.ReviewAt, &d.Summary, &d.Keywords, &d.ApprovalBody, &d.ApprovalDate, &d.Developer); err != nil {
			log.Printf("document list scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения реестра")
			return
		}
		items = append(items, d)
	}
	if err := rows.Err(); err != nil {
		log.Printf("document list iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения реестра")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *server) getDocument(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "некорректный идентификатор документа")
		return
	}
	restricted := hasRole(r.Context(), "vnb:restricted", "vnb:administrator", "vnb:auditor")
	d, err := scanDocument(s.db.QueryRowContext(r.Context(), `
		SELECT d.id, d.reg_number, d.title, t.name, dep.name, d.version,
			d.status, d.access_level, d.approved_at, d.effective_at, d.review_at,
			d.summary, d.keywords, COALESCE(NULLIF(d.approval_number, ''), d.approval_body),
			d.approval_date, d.developer
		FROM documents d
		INNER JOIN document_types t ON t.id = d.type_id
		INNER JOIN departments dep ON dep.id = d.department_id
		WHERE d.id = @id AND (@restricted = TRUE OR d.access_level = 'Общего доступа')`,
		sql.Named("id", id), sql.Named("restricted", restricted)))
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "документ не найден")
		return
	}
	if err != nil {
		log.Printf("document query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить карточку документа")
		return
	}
	if !sectionCanAccessDocument(r.Context(), d.Status, d.ReviewAt) {
		writeError(w, http.StatusNotFound, "документ не найден")
		return
	}
	type version struct {
		Version   string    `json:"version"`
		CreatedAt time.Time `json:"createdAt"`
		Status    string    `json:"status"`
	}
	var acknowledgementCount struct {
		Completed int `json:"completed"`
		Required  int `json:"required"`
		Percent   int `json:"percent"`
	}
	err = s.db.QueryRowContext(r.Context(), `
		SELECT COUNT(*), COALESCE(SUM(CASE WHEN a.acknowledged_at IS NOT NULL THEN 1 ELSE 0 END), 0)
		FROM acknowledgements a INNER JOIN documents d ON d.id = a.document_id
		WHERE a.document_id = @id AND a.version = d.version`, sql.Named("id", id)).
		Scan(&acknowledgementCount.Required, &acknowledgementCount.Completed)
	if err != nil {
		log.Printf("document acknowledgement query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить сведения об ознакомлении")
		return
	}
	if acknowledgementCount.Required > 0 {
		acknowledgementCount.Percent = acknowledgementCount.Completed * 100 / acknowledgementCount.Required
	}
	rows, err := s.db.QueryContext(r.Context(), `
		SELECT version, created_at, status FROM document_versions
		WHERE document_id = @id ORDER BY created_at DESC`, sql.Named("id", id))
	if err != nil {
		log.Printf("document version query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить историю версий")
		return
	}
	defer rows.Close()
	versions := make([]version, 0)
	for rows.Next() {
		var v version
		if err := rows.Scan(&v.Version, &v.CreatedAt, &v.Status); err != nil {
			log.Printf("document version scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения истории версий")
			return
		}
		versions = append(versions, v)
	}
	if err := rows.Err(); err != nil {
		log.Printf("document version iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения истории версий")
		return
	}
	fileRows, err := s.db.QueryContext(r.Context(), `
		SELECT id, version, file_name, mime_type, file_size, file_sha256, category, language, created_at
		FROM document_files WHERE document_id = @id ORDER BY created_at DESC`, sql.Named("id", id))
	if err != nil {
		log.Printf("document file list query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить список файлов")
		return
	}
	defer fileRows.Close()
	files := make([]fileMetadata, 0)
	for fileRows.Next() {
		var file fileMetadata
		if err := fileRows.Scan(&file.ID, &file.Version, &file.Name, &file.MimeType, &file.Size,
			&file.SHA256, &file.Category, &file.Language, &file.CreatedAt); err != nil {
			log.Printf("document file list scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения списка файлов")
			return
		}
		files = append(files, file)
	}
	if err := fileRows.Err(); err != nil {
		log.Printf("document file list iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения списка файлов")
		return
	}
	relations, err := s.relationsForDocument(r.Context(), id)
	if err != nil {
		log.Printf("document relations query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить связанные документы")
		return
	}
	actLinks, err := s.regulationsForDocument(r.Context(), id)
	if err != nil {
		log.Printf("document regulations query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить связанные требования")
		return
	}
	type comment struct {
		ID        int64     `json:"id"`
		Author    string    `json:"author"`
		Text      string    `json:"text"`
		CreatedAt time.Time `json:"createdAt"`
	}
	commentRows, err := s.db.QueryContext(r.Context(), `
		SELECT c.id, COALESCE(NULLIF(e.display_name, ''), c.author_login), c.comment, c.created_at
		FROM document_comments c
		LEFT JOIN employees e ON e.login = c.author_login
		WHERE c.document_id = @id
		ORDER BY c.created_at ASC, c.id ASC`, sql.Named("id", id))
	if err != nil {
		log.Printf("document comments query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить комментарии")
		return
	}
	defer commentRows.Close()
	comments := make([]comment, 0)
	for commentRows.Next() {
		var c comment
		if err := commentRows.Scan(&c.ID, &c.Author, &c.Text, &c.CreatedAt); err != nil {
			log.Printf("document comments scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения комментариев")
			return
		}
		comments = append(comments, c)
	}
	if err := commentRows.Err(); err != nil {
		log.Printf("document comments iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения комментариев")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"document": d, "versions": versions, "files": files,
		"acknowledgements": acknowledgementCount, "relations": relations, "regulations": actLinks,
		"comments": comments,
	})
}

func (s *server) addDocumentComment(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	var input struct {
		Text string `json:"text"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "некорректные данные комментария")
		return
	}
	input.Text = strings.TrimSpace(input.Text)
	if input.Text == "" || len([]rune(input.Text)) > 2000 {
		writeError(w, http.StatusBadRequest, "комментарий должен содержать от 1 до 2000 символов")
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "переданы лишние данные после комментария")
		return
	}
	var exists int
	if err := s.db.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM documents WHERE id = @id`,
		sql.Named("id", id)).Scan(&exists); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось проверить документ")
		return
	}
	if exists == 0 {
		writeError(w, http.StatusNotFound, "документ не найден")
		return
	}
	actor := identity(r.Context())
	var commentID int64
	if err := s.db.QueryRowContext(r.Context(), `
		INSERT INTO document_comments (document_id, author_login, comment)
		VALUES (@id, @actor, @text)
		RETURNING id`,
		sql.Named("id", id), sql.Named("actor", actor), sql.Named("text", input.Text)).Scan(&commentID); err != nil {
		log.Printf("document comment insert failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить комментарий")
		return
	}
	if err := insertAudit(r.Context(), s.db, actor, "Добавлен комментарий к документу", "document", id, clientIP(r)); err != nil {
		log.Printf("document comment audit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось записать комментарий в журнал аудита")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": commentID})
}

func (s *server) createDocument(w http.ResponseWriter, r *http.Request) {
	if !hasRole(r.Context(), "vnb:developer", "vnb:owner", "vnb:administrator") {
		writeError(w, http.StatusForbidden, "недостаточно прав для создания документа")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var input struct {
		Title        string `json:"title"`
		TypeID       int64  `json:"typeId"`
		DepartmentID int64  `json:"departmentId"`
		AccessLevel  string `json:"accessLevel"`
		Summary      string `json:"summary"`
		Keywords     string `json:"keywords"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "проверьте формат данных документа")
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" || input.TypeID < 1 || input.DepartmentID < 1 {
		writeError(w, http.StatusBadRequest, "укажите наименование, вид и подразделение-владелец")
		return
	}
	input.Summary = strings.TrimSpace(input.Summary)
	input.Keywords = strings.TrimSpace(input.Keywords)
	if len([]rune(input.Title)) > 500 || len([]rune(input.Summary)) > 2000 || len([]rune(input.Keywords)) > 1000 {
		writeError(w, http.StatusBadRequest, "превышена допустимая длина одного из полей")
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "переданы лишние данные после объекта документа")
		return
	}
	if input.AccessLevel == "" {
		input.AccessLevel = "Общего доступа"
	}
	if input.AccessLevel != "Общего доступа" && input.AccessLevel != "Для служебного пользования" && input.AccessLevel != "Конфиденциально" {
		writeError(w, http.StatusBadRequest, "недопустимый гриф доступа")
		return
	}
	if input.AccessLevel != "Общего доступа" &&
		!hasRole(r.Context(), "vnb:restricted", "vnb:administrator", "vnb:auditor") {
		writeError(w, http.StatusForbidden, "недостаточно прав для создания документа с ограниченным грифом")
		return
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		log.Printf("document creation transaction failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать документ")
		return
	}
	defer tx.Rollback()
	actor := r.Context().Value(identityKey{}).(string)

	var typeCode, departmentCode string
	err = tx.QueryRowContext(r.Context(), `
		SELECT t.code, dep.code FROM document_types t
		CROSS JOIN departments dep
		WHERE t.id = @typeID AND t.is_active = TRUE AND dep.id = @departmentID`,
		sql.Named("typeID", input.TypeID), sql.Named("departmentID", input.DepartmentID)).Scan(&typeCode, &departmentCode)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusBadRequest, "неизвестный вид документа или подразделение")
		return
	}
	if err != nil {
		log.Printf("document reference lookup failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать документ")
		return
	}

	prefix := typeCode + "-" + departmentCode
	var nextNumber int
	if _, err := tx.ExecContext(r.Context(), `LOCK TABLE documents IN SHARE ROW EXCLUSIVE MODE`); err != nil {
		log.Printf("document number lock failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сформировать номер документа")
		return
	}
	err = tx.QueryRowContext(r.Context(), `
		SELECT COALESCE(MAX(SUBSTRING(reg_number FROM CHAR_LENGTH(@prefix) + 2)::integer), 0) + 1
		FROM documents
		WHERE reg_number LIKE @prefix || '-%'
			AND SUBSTRING(reg_number FROM CHAR_LENGTH(@prefix) + 2) ~ '^[0-9]+$'`,
		sql.Named("prefix", prefix)).Scan(&nextNumber)
	if err != nil {
		log.Printf("document number query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сформировать номер документа")
		return
	}
	regNumber := fmt.Sprintf("%s-%03d", prefix, nextNumber)
	var id int64
	err = tx.QueryRowContext(r.Context(), `
		INSERT INTO documents (reg_number, title, type_id, department_id, version,
			status, access_level, summary, keywords, developer)
		VALUES (@regNumber, @title, @typeID, @departmentID, '0.1', 'Черновик', @accessLevel,
			@summary, @keywords, @developer)
		RETURNING id`,
		sql.Named("regNumber", regNumber),
		sql.Named("title", input.Title), sql.Named("typeID", input.TypeID),
		sql.Named("departmentID", input.DepartmentID), sql.Named("accessLevel", input.AccessLevel),
		sql.Named("summary", input.Summary), sql.Named("keywords", input.Keywords),
		sql.Named("developer", actor)).Scan(&id)
	if err != nil {
		log.Printf("document insert failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать документ")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
		INSERT INTO document_versions (document_id, version, status, changed_by)
		VALUES (@id, '0.1', 'Черновик', @developer)`,
		sql.Named("id", id), sql.Named("developer", actor)); err != nil {
		log.Printf("document history insert failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить историю документа")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
		INSERT INTO audit_log (actor, action, object_type, object_id, ip_address)
		VALUES (@actor, 'Создание черновика', 'document', @id, @ip)`,
		sql.Named("actor", actor), sql.Named("id", id), sql.Named("ip", clientIP(r))); err != nil {
		log.Printf("document audit insert failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить запись аудита")
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("document creation commit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить документ")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func (s *server) acknowledge(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "некорректный идентификатор документа")
		return
	}
	actor := r.Context().Value(identityKey{}).(string)
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		log.Printf("acknowledgement transaction failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить ознакомление")
		return
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(r.Context(), `
		UPDATE acknowledgements SET acknowledged_at = CURRENT_TIMESTAMP
		WHERE document_id = @id AND employee = @actor AND version = (
			SELECT version FROM documents WHERE id = @id)
			AND acknowledged_at IS NULL
			AND EXISTS (SELECT 1 FROM documents WHERE id = @id AND status = 'Действует'
				AND (@restricted = TRUE OR access_level = 'Общего доступа'))`,
		sql.Named("id", id), sql.Named("actor", actor),
		sql.Named("restricted", hasRole(r.Context(), "vnb:restricted", "vnb:administrator", "vnb:auditor")))
	if err != nil {
		log.Printf("acknowledgement update failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить ознакомление")
		return
	}
	affected, err := result.RowsAffected()
	if err != nil {
		log.Printf("acknowledgement rows affected failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось проверить ознакомление")
		return
	}
	if affected == 0 {
		writeError(w, http.StatusNotFound, "задание на ознакомление не найдено или уже выполнено")
		return
	}
	_, err = tx.ExecContext(r.Context(), `
		INSERT INTO audit_log (actor, action, object_type, object_id, ip_address)
		VALUES (@actor, 'Ознакомление', 'document', @id, @ip)`,
		sql.Named("actor", actor), sql.Named("id", id), sql.Named("ip", clientIP(r)))
	if err != nil {
		log.Printf("acknowledgement audit insert failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить запись ознакомления")
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("acknowledgement commit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить ознакомление")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func scanDocument(row *sql.Row) (document, error) {
	var d document
	err := row.Scan(&d.ID, &d.RegNumber, &d.Title, &d.Type, &d.Owner,
		&d.Version, &d.Status, &d.AccessLevel, &d.ApprovedAt, &d.EffectiveAt,
		&d.ReviewAt, &d.Summary, &d.Keywords, &d.ApprovalBody, &d.ApprovalDate, &d.Developer)
	return d, err
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self'; script-src 'self'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
		next.ServeHTTP(w, r)
	})
}

func identityMiddleware(next http.Handler) http.Handler {
	header := os.Getenv("AUTH_USER_HEADER")
	rolesHeader := os.Getenv("AUTH_ROLES_HEADER")
	development := env("APP_ENV", "development") == "development"
	devUser := env("AUTH_DEV_USER", "developer@localhost")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		identity := ""
		var roles []string
		if header != "" {
			identity = strings.TrimSpace(r.Header.Get(header))
			if rolesHeader != "" {
				roles = parseRoles(r.Header.Get(rolesHeader))
			}
		} else if development {
			identity = devUser
			roles = []string{
				"vnb:developer", "vnb:owner", "vnb:restricted",
				"vnb:auditor", "vnb:secretary", "vnb:legal-reviewer", "vnb:compliance-reviewer",
				"vnb:data-migrator",
			}
		}
		if identity == "" || len(identity) > 200 || strings.ContainsAny(identity, "\r\n") {
			writeError(w, http.StatusUnauthorized, "требуется аутентификация")
			return
		}
		ctx := context.WithValue(r.Context(), identityKey{}, identity)
		ctx = context.WithValue(ctx, rolesKey{}, roles)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func parseRoles(value string) []string {
	roles := strings.FieldsFunc(value, func(r rune) bool {
		return r == ',' || r == ';' || r == ' ' || r == '\t'
	})
	for i := range roles {
		roles[i] = strings.ToLower(strings.TrimSpace(roles[i]))
	}
	return roles
}

func hasRole(ctx context.Context, allowed ...string) bool {
	roles, ok := ctx.Value(rolesKey{}).([]string)
	if !ok {
		return false
	}
	for _, role := range roles {
		for _, candidate := range allowed {
			if role == candidate {
				return true
			}
		}
	}
	return false
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("JSON response encoding failed: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func loadEnvFile(path string) error {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if !ok || key == "" {
			return fmt.Errorf("invalid entry on line %d", lineNumber)
		}
		if len(value) >= 2 && ((strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"")) ||
			(strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'"))) {
			value = value[1 : len(value)-1]
		} else if strings.HasPrefix(value, "\"") || strings.HasPrefix(value, "'") {
			return fmt.Errorf("unclosed value on line %d", lineNumber)
		}
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("set %s from line %d: %w", key, lineNumber, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read file: %w", err)
	}
	return nil
}

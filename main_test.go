package main

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestIdentityMiddlewareRequiresIdentityOutsideDevelopment(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("AUTH_USER_HEADER", "X-Remote-User")
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called without authenticated identity")
	})
	recorder := httptest.NewRecorder()
	identityMiddleware(next).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
}

func TestRoleParsingAndMatching(t *testing.T) {
	roles := parseRoles("VNB:Developer, vnb:restricted;vnb:auditor")
	ctx := context.WithValue(context.Background(), rolesKey{}, roles)
	if !hasRole(ctx, "vnb:developer") || !hasRole(ctx, "vnb:restricted") {
		t.Fatalf("parsed roles do not match expected values: %v", roles)
	}
	if hasRole(ctx, "vnb:administrator") {
		t.Fatalf("unexpected administrator role in %v", roles)
	}
}

func TestAdministratorGetsAllEmployeeSections(t *testing.T) {
	ctx := context.WithValue(context.Background(), rolesKey{}, []string{"vnb:administrator"})
	sections := effectiveEmployeeSections(ctx, []string{"projects"})
	if len(sections) != len(managedEmployeeSections) {
		t.Fatalf("administrator sections = %v, want all %v", sections, managedEmployeeSections)
	}
	for _, section := range managedEmployeeSections {
		if !hasAnySection(context.WithValue(context.Background(), sectionPermissionsKey{}, sections), section) {
			t.Errorf("administrator is missing section %q", section)
		}
	}
}

func TestEmployeeSectionPermissionsDoNotElevateRole(t *testing.T) {
	ctx := context.WithValue(context.Background(), rolesKey{}, []string{"vnb:developer"})
	ctx = context.WithValue(ctx, sectionPermissionsKey{}, effectiveEmployeeSections(ctx, []string{"register", "users", "access"}))
	if hasRole(ctx, "vnb:administrator") {
		t.Fatal("section permissions unexpectedly grant administrator role")
	}
	if !hasAnySection(ctx, "register") {
		t.Fatal("assigned document register section is missing")
	}
}

func TestValidateEmployeeSections(t *testing.T) {
	tests := []struct {
		name     string
		sections []string
		wantErr  bool
	}{
		{name: "valid", sections: []string{"register", "reports"}},
		{name: "empty access", sections: []string{}},
		{name: "missing list", sections: nil, wantErr: true},
		{name: "unknown section", sections: []string{"admin"}, wantErr: true},
		{name: "duplicate section", sections: []string{"audit", "audit"}, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateEmployeeSections(test.sections)
			if (err != nil) != test.wantErr {
				t.Fatalf("validateEmployeeSections() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}

func TestRequiredSections(t *testing.T) {
	tests := []struct {
		method string
		path   string
		want   []string
	}{
		{method: http.MethodGet, path: "/api/documents", want: []string{"register", "projects"}},
		{method: http.MethodGet, path: "/api/documents/42", want: []string{"register", "projects", "review"}},
		{method: http.MethodGet, path: "/api/approvals/inbox", want: []string{"approvals"}},
		{method: http.MethodPost, path: "/api/documents/42/decisions", want: []string{"approvals"}},
		{method: http.MethodPost, path: "/api/documents/42/comments", want: []string{"register", "projects"}},
		{method: http.MethodGet, path: "/api/review-queue", want: []string{"review"}},
		{method: http.MethodGet, path: "/api/reports/register", want: []string{"reports"}},
		{method: http.MethodGet, path: "/api/audit", want: []string{"audit"}},
		{method: http.MethodGet, path: "/api/health"},
	}
	for _, test := range tests {
		request := httptest.NewRequest(test.method, test.path, nil)
		got := requiredSections(request)
		if len(got) != len(test.want) {
			t.Errorf("%s %s requires %v, want %v", test.method, test.path, got, test.want)
			continue
		}
		for i, section := range got {
			if section != test.want[i] {
				t.Errorf("%s %s requires %v, want %v", test.method, test.path, got, test.want)
				break
			}
		}
	}
}

func TestSectionCanAccessDocument(t *testing.T) {
	tests := []struct {
		name     string
		sections []string
		status   string
		reviewAt *time.Time
		want     bool
	}{
		{name: "register sees documents", sections: []string{"register"}, status: "Действует", want: true},
		{name: "projects see drafts", sections: []string{"projects"}, status: "Черновик", want: true},
		{name: "projects cannot see published documents", sections: []string{"projects"}, status: "Действует"},
		{name: "review sees upcoming review", sections: []string{"review"}, status: "Действует", reviewAt: timePointer(time.Now().AddDate(0, 0, 30)), want: true},
		{name: "review cannot see distant review", sections: []string{"review"}, status: "Действует", reviewAt: timePointer(time.Now().AddDate(0, 0, 61))},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := context.WithValue(context.Background(), sectionPermissionsKey{}, test.sections)
			if got := sectionCanAccessDocument(ctx, test.status, test.reviewAt); got != test.want {
				t.Errorf("sectionCanAccessDocument() = %v, want %v", got, test.want)
			}
		})
	}
}

func timePointer(value time.Time) *time.Time {
	return &value
}

func TestIdentityMiddlewareUsesConfiguredHeader(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("AUTH_USER_HEADER", "X-Remote-User")
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, ok := r.Context().Value(identityKey{}).(string)
		if !ok || got != "staff@bank.local" {
			t.Errorf("identity = %q, want staff@bank.local", got)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("X-Remote-User", " staff@bank.local ")
	recorder := httptest.NewRecorder()
	identityMiddleware(next).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNoContent)
	}
}

func TestDevelopmentIdentityHasWorkflowRoles(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("AUTH_USER_HEADER", "")
	t.Setenv("AUTH_ROLES_HEADER", "")
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, role := range []string{
			"vnb:developer", "vnb:owner", "vnb:secretary",
			"vnb:legal-reviewer", "vnb:compliance-reviewer", "vnb:data-migrator",
		} {
			if !hasRole(r.Context(), role) {
				t.Errorf("development identity is missing role %q", role)
			}
		}
		if hasRole(r.Context(), "vnb:administrator") {
			t.Error("development identity unexpectedly has administrator role")
		}
		w.WriteHeader(http.StatusNoContent)
	})
	recorder := httptest.NewRecorder()
	identityMiddleware(next).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNoContent)
	}
}

func TestIdentityMiddlewareRejectsInvalidHeaderValues(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("AUTH_USER_HEADER", "X-Remote-User")
	for _, identity := range []string{"", " \t ", "staff\r\nX-Admin: true"} {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Header.Set("X-Remote-User", identity)
		recorder := httptest.NewRecorder()
		identityMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Errorf("handler called with invalid identity %q", identity)
		})).ServeHTTP(recorder, request)
		if recorder.Code != http.StatusUnauthorized {
			t.Errorf("identity %q: status = %d, want %d", identity, recorder.Code, http.StatusUnauthorized)
		}
	}
}

func TestSecurityHeadersAreSet(t *testing.T) {
	recorder := httptest.NewRecorder()
	securityHeaders(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	for _, header := range []string{"X-Content-Type-Options", "Referrer-Policy", "Content-Security-Policy"} {
		if recorder.Header().Get(header) == "" {
			t.Errorf("header %s is missing", header)
		}
	}
}

func TestParseVersion(t *testing.T) {
	tests := []struct {
		value   string
		major   int
		minor   int
		wantErr bool
	}{
		{value: "4.2", major: 4, minor: 2},
		{value: "0.0", major: 0, minor: 0},
		{value: "1", wantErr: true},
		{value: "1.-1", wantErr: true},
		{value: "x.2", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.value, func(t *testing.T) {
			major, minor, err := parseVersion(test.value)
			if (err != nil) != test.wantErr {
				t.Fatalf("parseVersion(%q) error = %v, wantErr %v", test.value, err, test.wantErr)
			}
			if err == nil && (major != test.major || minor != test.minor) {
				t.Fatalf("parseVersion(%q) = %d.%d, want %d.%d",
					test.value, major, minor, test.major, test.minor)
			}
		})
	}
}

func TestPasswordHashVerification(t *testing.T) {
	password := "correct horse battery"
	encoded, err := hashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if !verifyPassword(password, encoded) {
		t.Fatal("correct password did not verify")
	}
	if verifyPassword("incorrect password", encoded) {
		t.Fatal("incorrect password verified")
	}
	if verifyPassword(password, "invalid hash") {
		t.Fatal("invalid encoded password verified")
	}
}

func TestTotpVerification(t *testing.T) {
	secret, err := generateTotpSecret()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1700000000, 0)
	code, _, err := totpCode(secret, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := verifyTotp(secret, code, now); !ok {
		t.Fatal("valid TOTP code did not verify")
	}
	if _, ok := verifyTotp(secret, "12ab56", now); ok {
		t.Fatal("non-numeric TOTP code verified")
	}
	if _, ok := verifyTotp(secret, "000000", now); ok {
		t.Fatal("incorrect TOTP code verified")
	}
}

func TestValidatePassword(t *testing.T) {
	for _, test := range []struct {
		password string
		wantErr  bool
	}{
		{password: "short", wantErr: true},
		{password: "at-least-12", wantErr: true},
		{password: "correct horse"},
		{password: strings.Repeat("a", 129), wantErr: true},
	} {
		err := validatePassword(test.password)
		if (err != nil) != test.wantErr {
			t.Errorf("validatePassword(%q) error = %v, wantErr %t", test.password, err, test.wantErr)
		}
	}
}

func TestParseOptionalDate(t *testing.T) {
	tests := []struct {
		value   string
		want    string
		wantNil bool
		wantErr bool
	}{
		{value: "2025-03-08", want: "2025-03-08"},
		{value: "", wantNil: true},
		{value: "08.03.2025", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.value, func(t *testing.T) {
			got, err := parseOptionalDate(test.value)
			if (err != nil) != test.wantErr {
				t.Fatalf("parseOptionalDate(%q) error = %v, wantErr %v", test.value, err, test.wantErr)
			}
			if test.wantNil {
				if got != nil {
					t.Fatalf("parseOptionalDate(%q) = %v, want nil", test.value, got)
				}
				return
			}
			if err == nil && (got == nil || got.Format("2006-01-02") != test.want) {
				t.Fatalf("parseOptionalDate(%q) = %v, want %s", test.value, got, test.want)
			}
		})
	}
}

func TestIsDateEffectiveUsesCalendarDate(t *testing.T) {
	location := time.FixedZone("UTC+5", 5*60*60)
	now := time.Date(2026, time.December, 7, 0, 20, 0, 0, location)
	tests := []struct {
		name string
		date time.Time
		want bool
	}{
		{name: "same local calendar date", date: time.Date(2026, time.December, 7, 0, 0, 0, 0, time.UTC), want: true},
		{name: "previous date", date: time.Date(2026, time.December, 6, 0, 0, 0, 0, time.UTC), want: true},
		{name: "next date", date: time.Date(2026, time.December, 8, 0, 0, 0, 0, time.UTC)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isDateEffective(test.date, now); got != test.want {
				t.Errorf("isDateEffective() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestManagedEmployeeRoles(t *testing.T) {
	for _, role := range []string{
		"vnb:developer", "vnb:owner", "vnb:restricted", "vnb:administrator",
		"vnb:auditor", "vnb:secretary", "vnb:legal-reviewer",
		"vnb:compliance-reviewer", "vnb:data-migrator",
	} {
		if !isManagedEmployeeRole(role) {
			t.Errorf("managed role %q was rejected", role)
		}
	}
	for _, role := range []string{"administrator", "vnb:unknown", ""} {
		if isManagedEmployeeRole(role) {
			t.Errorf("unsupported role %q was accepted", role)
		}
	}
}

func TestLoadEnvFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("# settings\nVNB_TEST_ENV_FILE=value\nVNB_TEST_ENV_OVERRIDE=file\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VNB_TEST_ENV_OVERRIDE", "process")
	if err := loadEnvFile(path); err != nil {
		t.Fatalf("loadEnvFile() error = %v", err)
	}
	if got := os.Getenv("VNB_TEST_ENV_FILE"); got != "value" {
		t.Errorf("VNB_TEST_ENV_FILE = %q, want %q", got, "value")
	}
	if got := os.Getenv("VNB_TEST_ENV_OVERRIDE"); got != "process" {
		t.Errorf("process environment override = %q, want %q", got, "process")
	}
}

func TestStoragePathRejectsTraversal(t *testing.T) {
	root := filepath.Join(t.TempDir(), "files")
	for _, key := range []string{"", "..", "../secret.pdf", `..\secret.pdf`, "sub/file.pdf", filepath.VolumeName(root) + `\secret`} {
		if _, err := storagePath(root, key); err == nil {
			t.Errorf("storagePath(%q) unexpectedly succeeded", key)
		}
	}
	path, err := storagePath(root, "safe.pdf")
	if err != nil {
		t.Fatalf("storagePath for flat key failed: %v", err)
	}
	if filepath.Dir(path) != root {
		t.Fatalf("storage path %q is not directly inside %q", path, root)
	}
}

func TestMailDedupeKeyIsStableAndBounded(t *testing.T) {
	first := mailDedupeKey("notification:123:staff@bank.local")
	if first != mailDedupeKey("notification:123:staff@bank.local") {
		t.Fatal("mail deduplication key is not stable")
	}
	if len(first) > 250 {
		t.Fatalf("mail deduplication key length = %d, want <= 250", len(first))
	}
	if first == mailDedupeKey("notification:124:staff@bank.local") {
		t.Fatal("different notifications have the same deduplication key")
	}
}

func TestUniqueStrings(t *testing.T) {
	values := uniqueStrings([]string{"a", "a", "b", "b", "c"})
	if len(values) != 3 || values[0] != "a" || values[1] != "b" || values[2] != "c" {
		t.Fatalf("uniqueStrings returned %v", values)
	}
}

func TestBindPostgresArgs(t *testing.T) {
	query := "SELECT @id, @id, '@literal', @name, @version::varchar(20), 'escaped ''@string'''"
	gotQuery, gotArgs := bindPostgresArgs(query, []any{
		sql.Named("name", "staff@bank.local"),
		sql.Named("version", "1.0"),
		sql.Named("id", int64(7)),
	})
	wantQuery := "SELECT $1, $1, '@literal', $2, $3::varchar(20), 'escaped ''@string'''"
	if gotQuery != wantQuery {
		t.Fatalf("bound query = %q, want %q", gotQuery, wantQuery)
	}
	if len(gotArgs) != 3 || gotArgs[0] != int64(7) || gotArgs[1] != "staff@bank.local" ||
		gotArgs[2] != "1.0" {
		t.Fatalf("bound args = %#v, want [7 staff@bank.local 1.0]", gotArgs)
	}
}

func TestNormalizeApprovalSteps(t *testing.T) {
	steps := []approvalStepInput{
		{Order: 1, Login: " reviewer@bank.local "},
		{Order: 2, Role: " vnb:compliance-reviewer "},
	}
	if err := normalizeApprovalSteps(steps); err != nil {
		t.Fatalf("normalizeApprovalSteps() error = %v", err)
	}
	if steps[0].Login != "reviewer@bank.local" || steps[0].Role != "" ||
		steps[1].Role != "vnb:compliance-reviewer" || steps[1].Login != "" {
		t.Fatalf("approval steps were not normalized: %#v", steps)
	}
}

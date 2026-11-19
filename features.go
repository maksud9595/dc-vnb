package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"database/sql"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"net/smtp"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jung-kurt/gofpdf"
	"github.com/ledongthuc/pdf"
	"github.com/xuri/excelize/v2"
)

const maxDocumentFileSize = 25 << 20

type fileMetadata struct {
	ID        int64     `json:"id"`
	Version   string    `json:"version"`
	Name      string    `json:"name"`
	MimeType  string    `json:"mimeType"`
	Size      int64     `json:"size"`
	SHA256    string    `json:"sha256"`
	Category  string    `json:"category"`
	Language  string    `json:"language"`
	CreatedAt time.Time `json:"createdAt"`
}

type relation struct {
	ID           int64  `json:"id"`
	DocumentID   int64  `json:"documentId"`
	RegNumber    string `json:"regNumber"`
	Title        string `json:"title"`
	RelationType string `json:"relationType"`
}

type regulationLink struct {
	ID          int64  `json:"id"`
	ActID       int64  `json:"actId"`
	Title       string `json:"title"`
	ActNumber   string `json:"actNumber"`
	Version     string `json:"version"`
	Status      string `json:"status"`
	Clause      string `json:"clause"`
	OfficialURL string `json:"officialUrl"`
}

type approvalStepInput struct {
	Order    int    `json:"order"`
	Login    string `json:"login"`
	Role     string `json:"role"`
	Required bool   `json:"required"`
}

func (s *server) uploadDocumentFile(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if !hasRole(r.Context(), "vnb:developer", "vnb:owner", "vnb:administrator") {
		writeError(w, http.StatusForbidden, "недостаточно прав для загрузки файла")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxDocumentFileSize+(1<<20))
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "файл превышает лимит или форма повреждена")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "передайте файл в поле file")
		return
	}
	defer file.Close()

	var version, status string
	var access string
	err = s.db.QueryRowContext(r.Context(), `
		SELECT version, status, access_level FROM dbo.documents WHERE id = @id`,
		sql.Named("id", id)).Scan(&version, &status, &access)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "документ не найден")
		return
	}
	if err != nil {
		log.Printf("document file metadata query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось проверить документ")
		return
	}
	if status != "Черновик" && status != "На доработке" && status != "На пересмотре" {
		writeError(w, http.StatusConflict, "файл утверждённой версии нельзя изменять; создайте новую версию")
		return
	}
	if access != "Общего доступа" && !hasRole(r.Context(), "vnb:restricted", "vnb:administrator") {
		writeError(w, http.StatusForbidden, "недостаточно прав для загрузки файла с ограниченным грифом")
		return
	}

	name := filepath.Base(strings.ReplaceAll(header.Filename, "\\", "/"))
	if name == "." || name == "" || strings.ContainsAny(name, "\r\n") || len([]rune(name)) > 260 {
		writeError(w, http.StatusBadRequest, "некорректное имя файла")
		return
	}
	extension := strings.ToLower(filepath.Ext(name))
	if extension != ".pdf" && extension != ".docx" {
		writeError(w, http.StatusUnsupportedMediaType, "поддерживаются только файлы PDF и DOCX")
		return
	}
	data, err := io.ReadAll(io.LimitReader(file, maxDocumentFileSize+1))
	if err != nil {
		log.Printf("document file read failed: %v", err)
		writeError(w, http.StatusBadRequest, "не удалось прочитать файл")
		return
	}
	if len(data) == 0 || len(data) > maxDocumentFileSize {
		writeError(w, http.StatusRequestEntityTooLarge, "максимальный размер файла — 25 МБ")
		return
	}
	mimeType := http.DetectContentType(data[:min(len(data), 512)])
	if extension == ".pdf" && (mimeType != "application/pdf" || !bytes.HasPrefix(data, []byte("%PDF-"))) {
		writeError(w, http.StatusUnsupportedMediaType, "содержимое файла не является PDF")
		return
	}
	if extension == ".docx" {
		if !bytes.HasPrefix(data, []byte{'P', 'K', 3, 4}) {
			writeError(w, http.StatusUnsupportedMediaType, "содержимое файла не является DOCX")
			return
		}
		mimeType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	}

	root := filepath.Clean(env("FILE_STORAGE_ROOT", "data/files"))
	if err := os.MkdirAll(root, 0700); err != nil {
		log.Printf("document storage directory creation failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось подготовить файловое хранилище")
		return
	}
	randomID := make([]byte, 16)
	if _, err := rand.Read(randomID); err != nil {
		log.Printf("document storage key generation failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить файл")
		return
	}
	storageKey := hex.EncodeToString(randomID) + extension
	destination, err := storagePath(root, storageKey)
	if err != nil {
		log.Printf("invalid document storage path: %v", err)
		writeError(w, http.StatusInternalServerError, "некорректное хранилище файлов")
		return
	}
	if err := os.WriteFile(destination, data, 0600); err != nil {
		log.Printf("document file write failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить файл")
		return
	}
	cleanupFile := true
	defer func() {
		if cleanupFile {
			if err := os.Remove(destination); err != nil && !errors.Is(err, os.ErrNotExist) {
				log.Printf("temporary document file cleanup failed: %v", err)
			}
		}
	}()

	sha := sha256.Sum256(data)
	digest := hex.EncodeToString(sha[:])
	category := r.FormValue("category")
	if category == "" {
		category = "Основной документ"
	}
	language := r.FormValue("language")
	if language == "" {
		language = "ru"
	}
	if language != "ru" && language != "tj" && language != "en" {
		writeError(w, http.StatusBadRequest, "язык файла должен быть ru, tj или en")
		return
	}
	switch category {
	case "Основной документ", "Приложение", "Лист изменений", "Выписка из решения":
	default:
		writeError(w, http.StatusBadRequest, "недопустимая категория файла")
		return
	}

	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		log.Printf("file upload transaction failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить сведения о файле")
		return
	}
	defer tx.Rollback()
	actor := identity(r.Context())
	var fileID int64
	err = tx.QueryRowContext(r.Context(), `
		INSERT INTO dbo.document_files
			(document_id, version, file_name, storage_key, mime_type, file_size, file_sha256,
			 category, language, uploaded_by)
		OUTPUT INSERTED.id
		VALUES (@documentID, @version, @fileName, @storageKey, @mimeType, @fileSize, @sha,
			@category, @language, @actor)`,
		sql.Named("documentID", id), sql.Named("version", version), sql.Named("fileName", name),
		sql.Named("storageKey", storageKey), sql.Named("mimeType", mimeType),
		sql.Named("fileSize", len(data)), sql.Named("sha", digest), sql.Named("category", category),
		sql.Named("language", language), sql.Named("actor", actor)).Scan(&fileID)
	if err != nil {
		log.Printf("document file metadata insert failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить сведения о файле")
		return
	}
	text, extractErr := extractText(destination, extension)
	if extractErr != nil {
		log.Printf("document text extraction failed for file %d: %v", fileID, extractErr)
		writeError(w, http.StatusUnprocessableEntity, "не удалось извлечь текст для поиска; проверьте файл")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
		INSERT INTO dbo.document_search_content (file_id, document_id, version, extracted_text)
		VALUES (@fileID, @documentID, @version, @text);
		UPDATE dbo.document_versions
			SET file_name = @fileName, file_sha256 = @sha
			WHERE document_id = @documentID AND version = @version`,
		sql.Named("fileID", fileID), sql.Named("documentID", id), sql.Named("version", version),
		sql.Named("text", text), sql.Named("fileName", name), sql.Named("sha", digest)); err != nil {
		log.Printf("document text index write failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить индекс файла")
		return
	}
	if err := insertAudit(r.Context(), tx, actor, "Загрузка файла", "document", id, clientIP(r)); err != nil {
		log.Printf("file upload audit insert failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось записать действие в журнал аудита")
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("file upload commit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось завершить загрузку файла")
		return
	}
	cleanupFile = false
	writeJSON(w, http.StatusCreated, map[string]any{"id": fileID, "sha256": digest, "size": len(data)})
}

func (s *server) downloadDocumentFile(w http.ResponseWriter, r *http.Request) {
	documentID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	fileID, ok := pathID(w, r, "fileId")
	if !ok {
		return
	}
	var f fileMetadata
	var storageKey, access, status string
	var reviewAt sql.NullTime
	err := s.db.QueryRowContext(r.Context(), `
		SELECT f.id, f.version, f.file_name, f.mime_type, f.file_size,
			f.file_sha256, f.category, f.language, f.created_at, f.storage_key,
			d.access_level, d.status, d.review_at
		FROM dbo.document_files f
		INNER JOIN dbo.documents d ON d.id = f.document_id
		WHERE f.id = @fileID AND f.document_id = @documentID`,
		sql.Named("fileID", fileID), sql.Named("documentID", documentID)).
		Scan(&f.ID, &f.Version, &f.Name, &f.MimeType, &f.Size,
			&f.SHA256, &f.Category, &f.Language, &f.CreatedAt, &storageKey, &access, &status, &reviewAt)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "файл не найден")
		return
	}
	if err != nil {
		log.Printf("document file query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить файл")
		return
	}
	var reviewDate *time.Time
	if reviewAt.Valid {
		reviewDate = &reviewAt.Time
	}
	if !sectionCanAccessDocument(r.Context(), status, reviewDate) {
		writeError(w, http.StatusNotFound, "файл не найден")
		return
	}
	if access != "Общего доступа" && !hasRole(r.Context(), "vnb:restricted", "vnb:administrator", "vnb:auditor") {
		writeError(w, http.StatusNotFound, "файл не найден")
		return
	}
	inline := r.URL.Query().Get("inline") == "true"
	if access == "Конфиденциально" && (!inline || f.MimeType != "application/pdf") {
		writeError(w, http.StatusForbidden, "скачивание конфиденциального документа запрещено")
		return
	}
	path, err := storagePath(env("FILE_STORAGE_ROOT", "data/files"), storageKey)
	if err != nil {
		log.Printf("document storage path validation failed: %v", err)
		writeError(w, http.StatusInternalServerError, "некорректное хранилище файла")
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		log.Printf("document file read failed: %v", err)
		writeError(w, http.StatusInternalServerError, "файл недоступен в хранилище")
		return
	}
	sum := sha256.Sum256(data)
	if !strings.EqualFold(hex.EncodeToString(sum[:]), f.SHA256) {
		log.Printf("document file checksum mismatch: file=%d document=%d", f.ID, documentID)
		writeError(w, http.StatusInternalServerError, "контрольная сумма файла не совпадает; обратитесь к администратору")
		return
	}
	action := "Скачивание файла"
	if inline {
		action = "Просмотр файла"
	}
	if err := insertAudit(r.Context(), s.db, identity(r.Context()), action, "document_file", f.ID, clientIP(r)); err != nil {
		log.Printf("file access audit insert failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось записать действие в журнал аудита")
		return
	}
	disposition := "attachment"
	if inline {
		disposition = "inline"
	}
	w.Header().Set("Content-Type", f.MimeType)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": f.Name}))
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Document-Checksum-SHA256", f.SHA256)
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(data); err != nil {
		log.Printf("document file response write failed: %v", err)
	}
}

func extractText(path, extension string) (string, error) {
	var text string
	switch extension {
	case ".pdf":
		file, reader, err := pdf.Open(path)
		if err != nil {
			return "", fmt.Errorf("open PDF: %w", err)
		}
		defer file.Close()
		var result strings.Builder
		pages := reader.NumPage()
		if pages > 2000 {
			return "", errors.New("PDF contains too many pages")
		}
		for pageNumber := 1; pageNumber <= pages; pageNumber++ {
			page := reader.Page(pageNumber)
			if page.V.IsNull() {
				continue
			}
			pageText, err := page.GetPlainText(nil)
			if err != nil {
				return "", fmt.Errorf("extract PDF page %d: %w", pageNumber, err)
			}
			result.WriteString(pageText)
			result.WriteByte('\n')
			if result.Len() > 5<<20 {
				return "", errors.New("extracted PDF text exceeds 5 MiB")
			}
		}
		text = result.String()
	case ".docx":
		reader, err := zip.OpenReader(path)
		if err != nil {
			return "", fmt.Errorf("open DOCX: %w", err)
		}
		defer reader.Close()
		found := false
		var result strings.Builder
		for _, file := range reader.File {
			if file.Name != "word/document.xml" {
				continue
			}
			found = true
			entry, err := file.Open()
			if err != nil {
				return "", fmt.Errorf("read DOCX document: %w", err)
			}
			decoder := xml.NewDecoder(io.LimitReader(entry, 10<<20))
			for {
				token, err := decoder.Token()
				if errors.Is(err, io.EOF) {
					break
				}
				if err != nil {
					entry.Close()
					return "", fmt.Errorf("parse DOCX XML: %w", err)
				}
				if charData, ok := token.(xml.CharData); ok {
					result.Write(charData)
					if result.Len() > 5<<20 {
						entry.Close()
						return "", errors.New("extracted DOCX text exceeds 5 MiB")
					}
				}
			}
			if err := entry.Close(); err != nil {
				return "", fmt.Errorf("close DOCX document: %w", err)
			}
		}
		if !found {
			return "", errors.New("DOCX main document part is missing")
		}
		text = result.String()
	default:
		return "", errors.New("unsupported document format")
	}
	return strings.Join(strings.Fields(text), " "), nil
}

func (s *server) submitForApproval(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if !hasRole(r.Context(), "vnb:developer", "vnb:owner", "vnb:administrator") {
		writeError(w, http.StatusForbidden, "недостаточно прав для отправки на согласование")
		return
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		log.Printf("approval submission transaction failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось отправить документ")
		return
	}
	defer tx.Rollback()
	var typeID int64
	var version, status, developer, access string
	err = tx.QueryRowContext(r.Context(), `
		SELECT type_id, version, status, developer, access_level
		FROM dbo.documents WITH (UPDLOCK, ROWLOCK) WHERE id = @id`,
		sql.Named("id", id)).Scan(&typeID, &version, &status, &developer, &access)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "документ не найден")
		return
	}
	if err != nil {
		log.Printf("approval submission document lookup failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось проверить документ")
		return
	}
	if status != "Черновик" && status != "На доработке" {
		writeError(w, http.StatusConflict, "отправить можно только черновик или документ на доработке")
		return
	}
	if developer != identity(r.Context()) && !hasRole(r.Context(), "vnb:owner", "vnb:administrator") {
		writeError(w, http.StatusForbidden, "отправить документ может его разработчик или владелец")
		return
	}
	var fileCount, stepCount int
	if err := tx.QueryRowContext(r.Context(), `
		SELECT COUNT(*) FROM dbo.document_files WHERE document_id = @id AND version = @version`,
		sql.Named("id", id), sql.Named("version", version)).Scan(&fileCount); err != nil {
		log.Printf("approval submission file count failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось проверить файлы документа")
		return
	}
	if fileCount == 0 {
		writeError(w, http.StatusConflict, "перед отправкой загрузите файл DOCX или PDF")
		return
	}
	var routeID int64
	err = tx.QueryRowContext(r.Context(), `
		SELECT TOP (1) id FROM dbo.approval_routes
		WHERE document_type_id = @typeID AND is_active = 1 ORDER BY id DESC`,
		sql.Named("typeID", typeID)).Scan(&routeID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusConflict, "для вида документа не настроен маршрут согласования")
		return
	}
	if err != nil {
		log.Printf("approval route lookup failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить маршрут согласования")
		return
	}
	err = tx.QueryRowContext(r.Context(), `
		SELECT COUNT(*) FROM dbo.approval_route_steps WHERE route_id = @routeID`,
		sql.Named("routeID", routeID)).Scan(&stepCount)
	if err != nil {
		log.Printf("approval route step count failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось проверить маршрут согласования")
		return
	}
	if stepCount == 0 {
		writeError(w, http.StatusConflict, "маршрут согласования не содержит участников")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
		INSERT INTO dbo.document_approval_history
			(document_id, version, iteration, step_order, approver_login, approver_role,
			 status, comment, due_at, decided_at)
		SELECT document_id, version,
			(SELECT COUNT(*) + 1 FROM dbo.document_approval_history h
				WHERE h.document_id=@id AND h.version=@version),
			step_order, approver_login, approver_role, status, comment, due_at, decided_at
		FROM dbo.document_approvals WHERE document_id=@id AND version=@version;
		DELETE FROM dbo.document_approvals WHERE document_id = @id AND version = @version;
		INSERT INTO dbo.document_approvals
			(document_id, version, step_order, approver_login, approver_role, required, due_at)
		SELECT @id, @version, step_order, approver_login, approver_role, required,
			DATEADD(day, 3, CAST(GETDATE() AS date))
		FROM dbo.approval_route_steps WHERE route_id = @routeID;
		UPDATE dbo.documents SET status = N'На согласовании' WHERE id = @id;
		UPDATE dbo.document_versions SET status = N'На согласовании'
			WHERE document_id = @id AND version = @version`,
		sql.Named("id", id), sql.Named("version", version), sql.Named("routeID", routeID)); err != nil {
		log.Printf("approval task creation failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать задания согласования")
		return
	}
	recipientRows, err := tx.QueryContext(r.Context(), `
		SELECT approver_login FROM dbo.document_approvals
		WHERE document_id=@id AND version=@version AND status=N'Ожидает'
			AND approver_login IS NOT NULL
		UNION
		SELECT er.employee_login FROM dbo.document_approvals a
		INNER JOIN dbo.employee_roles er ON er.role_name=a.approver_role
		INNER JOIN dbo.employees e ON e.login=er.employee_login AND e.is_active=1
		WHERE a.document_id=@id AND a.version=@version AND a.status=N'Ожидает'
			AND a.approver_role IS NOT NULL`,
		sql.Named("id", id), sql.Named("version", version))
	if err != nil {
		log.Printf("approval recipients query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось определить участников согласования")
		return
	}
	var recipients []string
	for recipientRows.Next() {
		var recipient string
		if err := recipientRows.Scan(&recipient); err != nil {
			recipientRows.Close()
			log.Printf("approval recipient scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения участников согласования")
			return
		}
		recipients = append(recipients, recipient)
	}
	if err := recipientRows.Err(); err != nil {
		recipientRows.Close()
		log.Printf("approval recipient iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения участников согласования")
		return
	}
	if err := recipientRows.Close(); err != nil {
		log.Printf("approval recipient query close failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения участников согласования")
		return
	}
	for _, recipient := range recipients {
		if err := enqueueNotification(r.Context(), tx, recipient, "Новое задание согласования",
			"Вам назначено согласование проекта нормативного документа.", "document", id,
			"approval:"+strconv.FormatInt(id, 10)+":"+version+":"+recipient); err != nil {
			log.Printf("approval recipient notification insert failed: %v", err)
			writeError(w, http.StatusInternalServerError, "не удалось создать уведомление согласующему")
			return
		}
	}
	actor := identity(r.Context())
	if err := insertAudit(r.Context(), tx, actor, "Отправка на согласование", "document", id, clientIP(r)); err != nil {
		log.Printf("approval submission audit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось записать действие в журнал аудита")
		return
	}
	if err := enqueueNotification(r.Context(), tx, developer, "Документ отправлен на согласование",
		"Документ направлен участникам маршрута согласования.", "document", id, "submit:"+strconv.FormatInt(id, 10)+":"+version); err != nil {
		log.Printf("approval submission notification failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать уведомление")
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("approval submission commit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось отправить документ")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "На согласовании"})
}

func (s *server) recordApprovalDecision(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	var input struct {
		Decision string `json:"decision"`
		Comment  string `json:"comment"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "некорректные данные решения")
		return
	}
	if input.Decision != "approve" && input.Decision != "changes" && input.Decision != "reject" {
		writeError(w, http.StatusBadRequest, "решение должно быть approve, changes или reject")
		return
	}
	input.Comment = strings.TrimSpace(input.Comment)
	if len([]rune(input.Comment)) > 2000 ||
		(input.Decision != "approve" && input.Comment == "") {
		writeError(w, http.StatusBadRequest, "для замечания или отклонения укажите комментарий до 2000 символов")
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "переданы лишние данные после решения")
		return
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		log.Printf("approval decision transaction failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить решение")
		return
	}
	defer tx.Rollback()
	actor := identity(r.Context())
	roles, _ := r.Context().Value(rolesKey{}).([]string)
	rows, err := tx.QueryContext(r.Context(), `
		SELECT id, version, step_order, approver_login, approver_role, required
		FROM dbo.document_approvals WITH (UPDLOCK, ROWLOCK)
		WHERE document_id = @id AND status = N'Ожидает'
			AND (approver_login = @actor OR approver_role IN (SELECT value FROM STRING_SPLIT(@roles, N',')))`,
		sql.Named("id", id), sql.Named("actor", actor), sql.Named("roles", strings.Join(roles, ",")))
	if err != nil {
		log.Printf("approval decision inbox query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось проверить задание согласования")
		return
	}
	type pendingApproval struct {
		id       int64
		version  string
		order    int
		required bool
	}
	pending := make([]pendingApproval, 0)
	minStep := int(^uint(0) >> 1)
	for rows.Next() {
		var p pendingApproval
		var login, role sql.NullString
		if err := rows.Scan(&p.id, &p.version, &p.order, &login, &role, &p.required); err != nil {
			rows.Close()
			log.Printf("approval decision row scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения задания согласования")
			return
		}
		pending = append(pending, p)
		if p.order < minStep {
			minStep = p.order
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		log.Printf("approval decision iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения задания согласования")
		return
	}
	rows.Close()
	if len(pending) == 0 {
		writeError(w, http.StatusNotFound, "нет ожидающего задания согласования для текущей учётной записи")
		return
	}
	var version string
	for _, p := range pending {
		if p.order == minStep {
			version = p.version
			break
		}
	}
	state := "Согласовано"
	switch input.Decision {
	case "changes":
		state = "Замечания"
	case "reject":
		state = "Отклонено"
	}
	decisionLogged := false
	for _, p := range pending {
		if p.order != minStep {
			continue
		}
		if _, err := tx.ExecContext(r.Context(), `
			UPDATE dbo.document_approvals SET status = @status, comment = @comment,
				decided_at = SYSUTCDATETIME()
			WHERE id = @id AND status = N'Ожидает'`,
			sql.Named("status", state), sql.Named("comment", input.Comment), sql.Named("id", p.id)); err != nil {
			log.Printf("approval decision update failed: %v", err)
			writeError(w, http.StatusInternalServerError, "не удалось сохранить решение согласующего")
			return
		}
		if !decisionLogged {
			if err := insertAudit(r.Context(), tx, actor, "Решение: "+state, "document", id, clientIP(r)); err != nil {
				log.Printf("approval decision audit failed: %v", err)
				writeError(w, http.StatusInternalServerError, "не удалось записать действие в журнал аудита")
				return
			}
			decisionLogged = true
		}
	}
	nextStatus := "На согласовании"
	switch input.Decision {
	case "changes", "reject":
		nextStatus = "На доработке"
	default:
		var pendingRequired, remainingSteps int
		err = tx.QueryRowContext(r.Context(), `
			SELECT
				(SELECT COUNT(*) FROM dbo.document_approvals
				 WHERE document_id = @id AND version = @version AND step_order = @step
					AND required = 1 AND status <> N'Согласовано'),
				(SELECT COUNT(*) FROM dbo.document_approvals
				 WHERE document_id = @id AND version = @version AND step_order > @step AND required = 1)`,
			sql.Named("id", id), sql.Named("version", version), sql.Named("step", minStep)).
			Scan(&pendingRequired, &remainingSteps)
		if err != nil {
			log.Printf("approval workflow state query failed: %v", err)
			writeError(w, http.StatusInternalServerError, "не удалось проверить маршрут согласования")
			return
		}
		if pendingRequired == 0 && remainingSteps == 0 {
			nextStatus = "Согласован"
		}
	}
	if _, err := tx.ExecContext(r.Context(), `
		UPDATE dbo.documents SET status = @status WHERE id = @id;
		UPDATE dbo.document_versions SET status = @status
			WHERE document_id = @id AND version = @version`,
		sql.Named("status", nextStatus), sql.Named("id", id), sql.Named("version", version)); err != nil {
		log.Printf("document status update after decision failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось обновить статус документа")
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("approval decision commit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить решение")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": nextStatus})
}

func (s *server) registerApproval(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if !hasRole(r.Context(), "vnb:secretary", "vnb:administrator") {
		writeError(w, http.StatusForbidden, "реквизиты утверждения может внести секретарь органа")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	var input struct {
		Number               string `json:"number"`
		ApprovalDate         string `json:"approvalDate"`
		EffectiveDate        string `json:"effectiveDate"`
		ReviewIntervalMonths int    `json:"reviewIntervalMonths"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "некорректные реквизиты утверждения")
		return
	}
	input.Number = strings.TrimSpace(input.Number)
	if input.Number == "" || len([]rune(input.Number)) > 100 {
		writeError(w, http.StatusBadRequest, "укажите номер решения длиной до 100 символов")
		return
	}
	approvalDate, err := time.Parse("2006-01-02", input.ApprovalDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, "дата утверждения должна быть в формате ГГГГ-ММ-ДД")
		return
	}
	effectiveDate, err := time.Parse("2006-01-02", input.EffectiveDate)
	if err != nil || effectiveDate.Before(approvalDate) {
		writeError(w, http.StatusBadRequest, "дата введения должна быть не раньше даты утверждения")
		return
	}
	if input.ReviewIntervalMonths == 0 {
		input.ReviewIntervalMonths = 12
	}
	if input.ReviewIntervalMonths < 1 || input.ReviewIntervalMonths > 120 {
		writeError(w, http.StatusBadRequest, "период пересмотра должен быть от 1 до 120 месяцев")
		return
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		log.Printf("document approval transaction failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось утвердить документ")
		return
	}
	defer tx.Rollback()
	var version, developer, currentStatus string
	err = tx.QueryRowContext(r.Context(), `
		SELECT version, developer, status FROM dbo.documents WITH (UPDLOCK, ROWLOCK) WHERE id = @id`,
		sql.Named("id", id)).Scan(&version, &developer, &currentStatus)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "документ не найден")
		return
	}
	if err != nil {
		log.Printf("document approval lookup failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось проверить документ")
		return
	}
	if currentStatus != "Согласован" {
		writeError(w, http.StatusConflict, "утвердить можно только документ со статусом «Согласован»")
		return
	}
	nextStatus := "Утверждён"
	if !effectiveDate.After(time.Now()) {
		nextStatus = "Действует"
	}
	if _, err := tx.ExecContext(r.Context(), `
		UPDATE dbo.documents SET status = @status, approval_number = @number,
			approval_date = @approvalDate, approved_at = @approvalDate,
			effective_at = @effectiveDate, review_interval_months = @interval,
			review_at = DATEADD(month, @interval, @effectiveDate)
		WHERE id = @id;
		UPDATE dbo.document_versions SET status = @status, approval_number = @number,
			approval_date = @approvalDate, effective_at = @effectiveDate,
			review_at = DATEADD(month, @interval, @effectiveDate)
		WHERE document_id = @id AND version = @version`,
		sql.Named("status", nextStatus), sql.Named("number", input.Number),
		sql.Named("approvalDate", approvalDate), sql.Named("effectiveDate", effectiveDate),
		sql.Named("interval", input.ReviewIntervalMonths), sql.Named("id", id),
		sql.Named("version", version)); err != nil {
		log.Printf("document approval registration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить реквизиты утверждения")
		return
	}
	actor := identity(r.Context())
	if err := insertAudit(r.Context(), tx, actor, "Регистрация утверждения", "document", id, clientIP(r)); err != nil {
		log.Printf("approval registration audit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось записать действие в журнал аудита")
		return
	}
	if nextStatus == "Действует" {
		if err := activateVersion(r.Context(), tx, id, version, effectiveDate); err != nil {
			log.Printf("document activation task creation failed: %v", err)
			writeError(w, http.StatusInternalServerError, "документ утверждён, но не удалось создать задания ознакомления")
			return
		}
	} else if err := enqueueNotification(r.Context(), tx, developer, "Документ утверждён",
		"Документ ожидает наступления даты введения в действие.", "document", id,
		"approved:"+strconv.FormatInt(id, 10)+":"+version); err != nil {
		log.Printf("document approval notification failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать уведомление")
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("document approval commit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось утвердить документ")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": nextStatus})
}

func activateVersion(ctx context.Context, tx *sql.Tx, documentID int64, version string, effectiveDate time.Time) error {
	if _, err := tx.ExecContext(ctx, `
		UPDATE dbo.document_versions SET status = N'Утратил силу'
		WHERE document_id = @id AND version <> @version AND status = N'Действует';
		UPDATE dbo.documents SET status = N'Утратил силу', replaced_by_id = @id
		WHERE id IN (SELECT target_document_id FROM dbo.document_relations
			WHERE source_document_id = @id AND relation_type IN (N'Отменяет', N'Заменяет'));
		UPDATE dbo.document_versions SET status = N'Утратил силу'
		WHERE document_id IN (SELECT target_document_id FROM dbo.document_relations
			WHERE source_document_id = @id AND relation_type IN (N'Отменяет', N'Заменяет'))
			AND status = N'Действует'`,
		sql.Named("id", documentID), sql.Named("version", version)); err != nil {
		return fmt.Errorf("archive replaced versions: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO dbo.acknowledgements (document_id, employee, version, due_at)
		SELECT @documentID, e.login, @version, DATEADD(day, 10, @effectiveDate)
		FROM dbo.employees e
		WHERE e.is_active = 1 AND (
			EXISTS (SELECT 1 FROM dbo.document_targets t
				WHERE t.document_id = @documentID AND t.all_employees = 1)
			OR EXISTS (SELECT 1 FROM dbo.document_targets t
				WHERE t.document_id = @documentID AND t.employee = e.login)
			OR EXISTS (SELECT 1 FROM dbo.document_targets t
				WHERE t.document_id = @documentID AND t.department_id = e.department_id)
			OR EXISTS (SELECT 1 FROM dbo.document_targets t
				WHERE t.document_id = @documentID AND t.job_title = e.job_title)
			OR EXISTS (SELECT 1 FROM dbo.required_documents rd
				WHERE rd.document_id = @documentID
				AND (rd.department_id IS NULL OR rd.department_id = e.department_id)
				AND (rd.job_title IS NULL OR rd.job_title = e.job_title)))
			AND NOT EXISTS (SELECT 1 FROM dbo.acknowledgements a
				WHERE a.document_id = @documentID AND a.employee = e.login AND a.version = @version)`,
		sql.Named("documentID", documentID), sql.Named("version", version),
		sql.Named("effectiveDate", effectiveDate)); err != nil {
		return fmt.Errorf("assign acknowledgements: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO dbo.notifications (recipient, subject, body, object_type, object_id, dedupe_key)
		SELECT a.employee, N'Требуется ознакомление',
			N'Ознакомьтесь с новой действующей редакцией документа.', N'document', @id,
			CONCAT(N'ack:', @id, N':', a.employee, N':', @version)
		FROM dbo.acknowledgements a
		WHERE a.document_id = @id AND a.version = @version AND a.acknowledged_at IS NULL
			AND NOT EXISTS (SELECT 1 FROM dbo.notifications n
				WHERE n.dedupe_key = CONCAT(N'ack:', @id, N':', a.employee, N':', @version));
		INSERT INTO dbo.email_outbox (recipient, subject, body, dedupe_key)
		SELECT e.email, N'ДС - ВНБ: требуется ознакомление',
			N'Войдите в систему, чтобы ознакомиться с новой редакцией нормативного документа.',
			CONCAT(N'ack:', @id, N':', a.employee, N':', @version)
		FROM dbo.acknowledgements a
		INNER JOIN dbo.employees e ON e.login = a.employee
		WHERE a.document_id = @id AND a.version = @version AND a.acknowledged_at IS NULL AND e.email <> N''
			AND NOT EXISTS (SELECT 1 FROM dbo.email_outbox o
				WHERE o.dedupe_key = CONCAT(N'ack:', @id, N':', a.employee, N':', @version))`,
		sql.Named("id", documentID), sql.Named("version", version)); err != nil {
		return fmt.Errorf("notify employees: %w", err)
	}
	return nil
}

func (s *server) createVersion(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if !hasRole(r.Context(), "vnb:developer", "vnb:owner", "vnb:administrator") {
		writeError(w, http.StatusForbidden, "недостаточно прав для создания версии")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var input struct {
		FullRevision bool `json:"fullRevision"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "укажите параметр fullRevision")
		return
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		log.Printf("new version transaction failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать новую версию")
		return
	}
	defer tx.Rollback()
	var oldVersion, status, developer string
	err = tx.QueryRowContext(r.Context(), `
		SELECT version, status, developer FROM dbo.documents WITH (UPDLOCK, ROWLOCK) WHERE id = @id`,
		sql.Named("id", id)).Scan(&oldVersion, &status, &developer)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "документ не найден")
		return
	}
	if err != nil {
		log.Printf("document version source query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось проверить документ")
		return
	}
	if status != "Действует" && status != "На пересмотре" && status != "Утратил силу" {
		writeError(w, http.StatusConflict, "новую редакцию можно создать для действующего или архивного документа")
		return
	}
	if developer != identity(r.Context()) && !hasRole(r.Context(), "vnb:owner", "vnb:administrator") {
		writeError(w, http.StatusForbidden, "создать версию может разработчик или владелец документа")
		return
	}
	major, minor, err := parseVersion(oldVersion)
	if err != nil {
		writeError(w, http.StatusConflict, "номер текущей версии имеет неподдерживаемый формат")
		return
	}
	if input.FullRevision {
		major++
		minor = 0
	} else {
		minor++
	}
	next := fmt.Sprintf("%d.%d", major, minor)
	if _, err := tx.ExecContext(r.Context(), `
		INSERT INTO dbo.document_versions (document_id, version, status, changed_by)
		VALUES (@id, @version, N'Черновик', @actor);
		UPDATE dbo.documents SET version = @version, status = N'Черновик'
		WHERE id = @id`,
		sql.Named("id", id), sql.Named("version", next), sql.Named("actor", identity(r.Context()))); err != nil {
		log.Printf("new document version insert failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить новую версию")
		return
	}
	if err := insertAudit(r.Context(), tx, identity(r.Context()), "Создание версии "+next,
		"document", id, clientIP(r)); err != nil {
		log.Printf("new document version audit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось записать действие в журнал аудита")
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("new document version commit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать новую версию")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"version": next})
}

func parseVersion(value string) (int, int, error) {
	parts := strings.Split(value, ".")
	if len(parts) != 2 {
		return 0, 0, errors.New("version must contain major and minor numbers")
	}
	major, err := strconv.Atoi(parts[0])
	if err != nil || major < 0 {
		return 0, 0, errors.New("invalid major version")
	}
	minor, err := strconv.Atoi(parts[1])
	if err != nil || minor < 0 {
		return 0, 0, errors.New("invalid minor version")
	}
	return major, minor, nil
}

func parseOptionalDate(value string) (*time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(value))
	if err != nil {
		return nil, errors.New("date must use YYYY-MM-DD")
	}
	return &parsed, nil
}

func (s *server) approvalInbox(w http.ResponseWriter, r *http.Request) {
	actor := identity(r.Context())
	roles, _ := r.Context().Value(rolesKey{}).([]string)
	rows, err := s.db.QueryContext(r.Context(), `
		SELECT a.id, a.document_id, d.reg_number, d.title, a.step_order,
			a.approver_role, a.due_at, a.status, a.comment
		FROM dbo.document_approvals a
		INNER JOIN dbo.documents d ON d.id = a.document_id
		WHERE a.status = N'Ожидает'
			AND (a.approver_login = @actor OR a.approver_role IN (SELECT value FROM STRING_SPLIT(@roles, N',')))
			AND a.step_order = (SELECT MIN(a2.step_order) FROM dbo.document_approvals a2
				WHERE a2.document_id = a.document_id AND a2.version = a.version AND a2.status = N'Ожидает')
		ORDER BY a.due_at, d.reg_number`,
		sql.Named("actor", actor), sql.Named("roles", strings.Join(roles, ",")))
	if err != nil {
		log.Printf("approval inbox query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить задания согласования")
		return
	}
	defer rows.Close()
	type item struct {
		ID         int64      `json:"id"`
		DocumentID int64      `json:"documentId"`
		Number     string     `json:"number"`
		Title      string     `json:"title"`
		Step       int        `json:"step"`
		Role       string     `json:"role"`
		DueAt      *time.Time `json:"dueAt"`
		Status     string     `json:"status"`
		Comment    string     `json:"comment"`
	}
	items := make([]item, 0)
	for rows.Next() {
		var i item
		if err := rows.Scan(&i.ID, &i.DocumentID, &i.Number, &i.Title, &i.Step,
			&i.Role, &i.DueAt, &i.Status, &i.Comment); err != nil {
			log.Printf("approval inbox scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения заданий согласования")
			return
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		log.Printf("approval inbox iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения заданий согласования")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *server) acknowledgementInbox(w http.ResponseWriter, r *http.Request) {
	actor := identity(r.Context())
	restricted := hasRole(r.Context(), "vnb:restricted", "vnb:administrator", "vnb:auditor")
	rows, err := s.db.QueryContext(r.Context(), `
		SELECT a.document_id, d.reg_number, d.title, a.version, a.due_at, a.acknowledged_at
		FROM dbo.acknowledgements a
		INNER JOIN dbo.documents d ON d.id=a.document_id AND d.version=a.version
		WHERE a.employee=@actor AND d.status=N'Действует'
			AND (@restricted=1 OR d.access_level=N'Общего доступа')
		ORDER BY CASE WHEN a.acknowledged_at IS NULL THEN 0 ELSE 1 END, a.due_at`,
		sql.Named("actor", actor), sql.Named("restricted", restricted))
	if err != nil {
		log.Printf("acknowledgement inbox query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить задания ознакомления")
		return
	}
	defer rows.Close()
	type item struct {
		DocumentID     int64      `json:"documentId"`
		Number         string     `json:"number"`
		Title          string     `json:"title"`
		Version        string     `json:"version"`
		DueAt          *time.Time `json:"dueAt"`
		AcknowledgedAt *time.Time `json:"acknowledgedAt"`
	}
	items := make([]item, 0)
	for rows.Next() {
		var task item
		if err := rows.Scan(&task.DocumentID, &task.Number, &task.Title, &task.Version,
			&task.DueAt, &task.AcknowledgedAt); err != nil {
			log.Printf("acknowledgement inbox scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения заданий ознакомления")
			return
		}
		items = append(items, task)
	}
	if err := rows.Err(); err != nil {
		log.Printf("acknowledgement inbox iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения заданий ознакомления")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *server) ensureDocumentComments(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		IF OBJECT_ID(N'dbo.document_comments', N'U') IS NULL
		BEGIN
			CREATE TABLE dbo.document_comments (
				id BIGINT IDENTITY(1,1) NOT NULL CONSTRAINT PK_document_comments PRIMARY KEY,
				document_id BIGINT NOT NULL,
				author_login NVARCHAR(200) NOT NULL,
				comment_text NVARCHAR(2000) NOT NULL,
				created_at DATETIME2(0) NOT NULL CONSTRAINT DF_document_comments_created_at DEFAULT (SYSUTCDATETIME()),
				CONSTRAINT FK_document_comments_document FOREIGN KEY (document_id) REFERENCES dbo.documents(id) ON DELETE CASCADE
			);
			CREATE INDEX IX_document_comments_document ON dbo.document_comments(document_id, created_at DESC);
		END`)
	return err
}

func (s *server) listDocumentComments(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	rows, err := s.db.QueryContext(r.Context(), `
		SELECT c.id, c.author_login, c.comment_text, c.created_at
		FROM dbo.document_comments c
		WHERE c.document_id=@id
		  AND (c.author_login=@actor OR EXISTS (
			SELECT 1 FROM dbo.employee_roles er
			WHERE er.employee_login=@actor AND er.role_name=N'vnb:administrator'
		  ))
		ORDER BY c.created_at DESC, c.id DESC`,
		sql.Named("id", id), sql.Named("actor", identity(r.Context())))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось загрузить комментарии")
		return
	}
	defer rows.Close()
	type comment struct {
		ID        int64     `json:"id"`
		Author    string    `json:"author"`
		Text      string    `json:"text"`
		CreatedAt time.Time `json:"createdAt"`
	}
	items := make([]comment, 0)
	for rows.Next() {
		var item comment
		if err := rows.Scan(&item.ID, &item.Author, &item.Text, &item.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "ошибка чтения комментария")
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка чтения комментариев")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"comments": items})
}

func (s *server) createDocumentComment(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	var input struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный комментарий")
		return
	}
	input.Text = strings.TrimSpace(input.Text)
	if input.Text == "" {
		writeError(w, http.StatusBadRequest, "введите текст комментария")
		return
	}
	if len([]rune(input.Text)) > 2000 {
		writeError(w, http.StatusBadRequest, "комментарий не должен превышать 2000 символов")
		return
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить комментарий")
		return
	}
	defer tx.Rollback()
	var exists int
	if err := tx.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM dbo.documents WHERE id=@id`,
		sql.Named("id", id)).Scan(&exists); err != nil || exists != 1 {
		writeError(w, http.StatusNotFound, "документ не найден")
		return
	}
	actor := identity(r.Context())
	var commentID int64
	if err := tx.QueryRowContext(r.Context(), `
		INSERT INTO dbo.document_comments (document_id, author_login, comment_text)
		OUTPUT INSERTED.id VALUES (@id, @actor, @text)`,
		sql.Named("id", id), sql.Named("actor", actor), sql.Named("text", input.Text)).Scan(&commentID); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить комментарий")
		return
	}
	if err := insertAudit(r.Context(), tx, actor, "Отправлен комментарий к документу",
		"document", id, clientIP(r)); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось записать действие в журнал аудита")
		return
	}
	title := "Комментарий к документу"
	body := fmt.Sprintf("Пользователь %s оставил комментарий: %s", actor, input.Text)
	if err := enqueueRoleNotification(r.Context(), tx, "vnb:administrator", title, body,
		"document", id, fmt.Sprintf("document-comment:%d:%d", id, commentID)); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось отправить уведомление администратору")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось отправить комментарий")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": commentID})
}

func (s *server) notificationsInbox(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.QueryContext(r.Context(), `
		SELECT TOP (100) id, subject, body, object_type, object_id, is_mandatory, read_at, created_at
		FROM dbo.notifications WHERE recipient = @actor ORDER BY created_at DESC`,
		sql.Named("actor", identity(r.Context())))
	if err != nil {
		log.Printf("notifications query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить уведомления")
		return
	}
	defer rows.Close()
	type item struct {
		ID         int64      `json:"id"`
		Subject    string     `json:"subject"`
		Body       string     `json:"body"`
		ObjectType string     `json:"objectType"`
		ObjectID   *int64     `json:"objectId"`
		Mandatory  bool       `json:"mandatory"`
		ReadAt     *time.Time `json:"readAt"`
		CreatedAt  time.Time  `json:"createdAt"`
	}
	items := make([]item, 0)
	for rows.Next() {
		var i item
		if err := rows.Scan(&i.ID, &i.Subject, &i.Body, &i.ObjectType, &i.ObjectID,
			&i.Mandatory, &i.ReadAt, &i.CreatedAt); err != nil {
			log.Printf("notification scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения уведомлений")
			return
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		log.Printf("notifications iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения уведомлений")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *server) markNotificationRead(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	result, err := s.db.ExecContext(r.Context(), `
		UPDATE dbo.notifications SET read_at = SYSUTCDATETIME()
		WHERE id = @id AND recipient = @actor`,
		sql.Named("id", id), sql.Named("actor", identity(r.Context())))
	if err != nil {
		log.Printf("notification read update failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось отметить уведомление")
		return
	}
	affected, err := result.RowsAffected()
	if err != nil {
		log.Printf("notification rows affected failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось проверить уведомление")
		return
	}
	if affected == 0 {
		writeError(w, http.StatusNotFound, "уведомление не найдено")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) listRegulatoryActs(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.QueryContext(r.Context(), `
		SELECT a.id, a.title, a.act_number, COALESCE(a.current_version, N''),
			a.status, a.official_url, COUNT(dr.document_id) AS linked_documents
		FROM dbo.regulatory_acts a
		LEFT JOIN dbo.document_regulations dr ON dr.regulatory_act_id = a.id
		GROUP BY a.id, a.title, a.act_number, a.current_version, a.status, a.official_url
		ORDER BY a.title`)
	if err != nil {
		log.Printf("regulatory acts query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить справочник внешних НПА")
		return
	}
	defer rows.Close()
	type act struct {
		ID              int64  `json:"id"`
		Title           string `json:"title"`
		Number          string `json:"number"`
		Version         string `json:"version"`
		Status          string `json:"status"`
		OfficialURL     string `json:"officialUrl"`
		LinkedDocuments int    `json:"linkedDocuments"`
	}
	items := make([]act, 0)
	for rows.Next() {
		var a act
		if err := rows.Scan(&a.ID, &a.Title, &a.Number, &a.Version, &a.Status,
			&a.OfficialURL, &a.LinkedDocuments); err != nil {
			log.Printf("regulatory act scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения внешних НПА")
			return
		}
		items = append(items, a)
	}
	if err := rows.Err(); err != nil {
		log.Printf("regulatory act iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения внешних НПА")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *server) createRegulatoryAct(w http.ResponseWriter, r *http.Request) {
	if !hasRole(r.Context(), "vnb:compliance-reviewer", "vnb:administrator") {
		writeError(w, http.StatusForbidden, "справочник НПА доступен службе комплаенс")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	var input struct {
		Title       string `json:"title"`
		Number      string `json:"number"`
		Date        string `json:"date"`
		Version     string `json:"version"`
		OfficialURL string `json:"officialUrl"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "некорректная запись НПА")
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	input.Number = strings.TrimSpace(input.Number)
	input.Version = strings.TrimSpace(input.Version)
	input.OfficialURL = strings.TrimSpace(input.OfficialURL)
	if input.Title == "" || len([]rune(input.Title)) > 500 || len([]rune(input.Number)) > 100 ||
		len([]rune(input.Version)) > 100 || len(input.OfficialURL) > 2000 {
		writeError(w, http.StatusBadRequest, "проверьте название и допустимую длину полей")
		return
	}
	if input.OfficialURL != "" {
		u, err := url.ParseRequestURI(input.OfficialURL)
		if err != nil || u.Scheme != "https" {
			writeError(w, http.StatusBadRequest, "официальная ссылка должна использовать HTTPS")
			return
		}
	}
	var actDate any
	if input.Date != "" {
		parsed, err := time.Parse("2006-01-02", input.Date)
		if err != nil {
			writeError(w, http.StatusBadRequest, "дата акта должна быть в формате ГГГГ-ММ-ДД")
			return
		}
		actDate = parsed
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		log.Printf("regulatory act transaction failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать запись НПА")
		return
	}
	defer tx.Rollback()
	var id int64
	err = tx.QueryRowContext(r.Context(), `
		INSERT INTO dbo.regulatory_acts (title, act_number, act_date, current_version, official_url, created_by)
		OUTPUT INSERTED.id VALUES (@title, @number, @date, @version, @url, @actor)`,
		sql.Named("title", input.Title), sql.Named("number", input.Number), sql.Named("date", actDate),
		sql.Named("version", input.Version), sql.Named("url", input.OfficialURL),
		sql.Named("actor", identity(r.Context()))).Scan(&id)
	if err != nil {
		log.Printf("regulatory act insert failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать запись НПА")
		return
	}
	if err := insertAudit(r.Context(), tx, identity(r.Context()), "Создание записи НПА",
		"regulatory_act", id, clientIP(r)); err != nil {
		log.Printf("regulatory act audit insert failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось записать действие в журнал аудита")
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("regulatory act transaction commit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить запись НПА")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func (s *server) updateRegulatoryActStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if !hasRole(r.Context(), "vnb:compliance-reviewer", "vnb:administrator") {
		writeError(w, http.StatusForbidden, "изменять статус внешнего НПА может служба комплаенс")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var input struct {
		Status  string `json:"status"`
		Version string `json:"version"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "укажите новый статус и редакцию НПА")
		return
	}
	if input.Status != "Действует" && input.Status != "Изменён" && input.Status != "Отменён" {
		writeError(w, http.StatusBadRequest, "недопустимый статус НПА")
		return
	}
	input.Version = strings.TrimSpace(input.Version)
	if len([]rune(input.Version)) > 100 {
		writeError(w, http.StatusBadRequest, "номер редакции не должен превышать 100 символов")
		return
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		log.Printf("regulatory act status transaction failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось изменить статус НПА")
		return
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(r.Context(), `
		UPDATE dbo.regulatory_acts SET status=@status, current_version=@version,
			changed_at=SYSUTCDATETIME() WHERE id=@id`,
		sql.Named("status", input.Status), sql.Named("version", input.Version), sql.Named("id", id))
	if err != nil {
		log.Printf("regulatory act status update failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось изменить статус НПА")
		return
	}
	affected, err := result.RowsAffected()
	if err != nil {
		log.Printf("regulatory act status rows affected failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось проверить запись НПА")
		return
	}
	if affected == 0 {
		writeError(w, http.StatusNotFound, "НПА не найден")
		return
	}
	rows, err := tx.QueryContext(r.Context(), `
		SELECT DISTINCT d.id, d.developer, d.reg_number, d.title
		FROM dbo.document_regulations dr JOIN dbo.documents d ON d.id=dr.document_id
		WHERE dr.regulatory_act_id=@id`, sql.Named("id", id))
	if err != nil {
		log.Printf("regulatory act owner query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось найти связанные документы")
		return
	}
	type owner struct {
		id                   int64
		login, number, title string
	}
	owners := make([]owner, 0)
	for rows.Next() {
		var item owner
		if err := rows.Scan(&item.id, &item.login, &item.number, &item.title); err != nil {
			rows.Close()
			log.Printf("regulatory act owner scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения владельцев связанных документов")
			return
		}
		owners = append(owners, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		log.Printf("regulatory act owner iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения владельцев связанных документов")
		return
	}
	rows.Close()
	for _, owner := range owners {
		subject := "Изменились внешние нормативные требования"
		body := fmt.Sprintf("Проверьте необходимость изменений в документе %s «%s». Статус связанного НПА: %s.",
			owner.number, owner.title, input.Status)
		key := fmt.Sprintf("act:%d:%s:%d", id, input.Status, owner.id)
		if err := enqueueNotification(r.Context(), tx, owner.login, subject, body, "regulatory_act", id, key); err != nil {
			log.Printf("regulatory act notification queue failed: %v", err)
			writeError(w, http.StatusInternalServerError, "не удалось создать задания владельцам связанных документов")
			return
		}
	}
	if err := insertAudit(r.Context(), tx, identity(r.Context()), "Изменение статуса НПА",
		"regulatory_act", id, clientIP(r)); err != nil {
		log.Printf("regulatory act status audit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось записать действие в журнал аудита")
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("regulatory act status commit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить статус НПА")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) createDocumentRelation(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if !hasRole(r.Context(), "vnb:developer", "vnb:owner", "vnb:administrator", "vnb:compliance-reviewer") {
		writeError(w, http.StatusForbidden, "недостаточно прав для изменения связей")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var input struct {
		TargetID     int64  `json:"targetId"`
		RelationType string `json:"relationType"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.TargetID < 1 {
		writeError(w, http.StatusBadRequest, "укажите targetId и тип связи")
		return
	}
	switch input.RelationType {
	case "Отменяет", "Заменяет", "Изменяет", "Ссылается на", "Детализирует":
	default:
		writeError(w, http.StatusBadRequest, "неизвестный тип связи")
		return
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		log.Printf("document relation transaction failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить связь")
		return
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(r.Context(), `
		INSERT INTO dbo.document_relations (source_document_id, target_document_id, relation_type, created_by)
		VALUES (@source, @target, @type, @actor)`,
		sql.Named("source", id), sql.Named("target", input.TargetID),
		sql.Named("type", input.RelationType), sql.Named("actor", identity(r.Context())))
	if err != nil {
		log.Printf("document relation insert failed: %v", err)
		writeError(w, http.StatusConflict, "не удалось создать связь; проверьте документы и дубликаты")
		return
	}
	if err := insertAudit(r.Context(), tx, identity(r.Context()), "Создание связи "+input.RelationType,
		"document", id, clientIP(r)); err != nil {
		log.Printf("document relation audit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось записать действие в журнал аудита")
		return
	}
	if input.RelationType == "Отменяет" || input.RelationType == "Заменяет" {
		var owner string
		err = tx.QueryRowContext(r.Context(), `
			SELECT developer FROM dbo.documents WHERE id = @target`, sql.Named("target", input.TargetID)).Scan(&owner)
		if err == nil {
			if err := enqueueNotification(r.Context(), tx, owner, "Проверьте связанные документы",
				"Документ отменён или заменён; проверьте документы, которые на него ссылаются.",
				"document", input.TargetID, "relation:"+strconv.FormatInt(id, 10)+":"+strconv.FormatInt(input.TargetID, 10)); err != nil {
				log.Printf("document relation notification failed: %v", err)
				writeError(w, http.StatusInternalServerError, "не удалось создать уведомление владельцу")
				return
			}
		} else if !errors.Is(err, sql.ErrNoRows) {
			log.Printf("document relation target query failed: %v", err)
			writeError(w, http.StatusInternalServerError, "не удалось загрузить владельца связанного документа")
			return
		}
	}
	if err := tx.Commit(); err != nil {
		log.Printf("document relation commit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить связь")
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (s *server) linkRegulatoryAct(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if !hasRole(r.Context(), "vnb:developer", "vnb:owner", "vnb:compliance-reviewer", "vnb:administrator") {
		writeError(w, http.StatusForbidden, "недостаточно прав для связи с НПА")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var input struct {
		ActID  int64  `json:"actId"`
		Clause string `json:"clause"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.ActID < 1 || len([]rune(input.Clause)) > 200 {
		writeError(w, http.StatusBadRequest, "укажите корректные actId и пункт НПА")
		return
	}
	if _, err := s.db.ExecContext(r.Context(), `
		INSERT INTO dbo.document_regulations (document_id, regulatory_act_id, clause_reference)
		VALUES (@documentID, @actID, @clause)`,
		sql.Named("documentID", id), sql.Named("actID", input.ActID), sql.Named("clause", input.Clause)); err != nil {
		log.Printf("document regulation link insert failed: %v", err)
		writeError(w, http.StatusConflict, "не удалось добавить связь с НПА")
		return
	}
	if err := insertAudit(r.Context(), s.db, identity(r.Context()), "Связь с внешним НПА",
		"document", id, clientIP(r)); err != nil {
		log.Printf("document regulation audit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось записать действие в журнал аудита")
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (s *server) relationsForDocument(ctx context.Context, id int64) ([]relation, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT dr.id, d.id, d.reg_number, d.title, dr.relation_type
		FROM dbo.document_relations dr INNER JOIN dbo.documents d ON d.id = dr.target_document_id
		WHERE dr.source_document_id = @id
		UNION ALL
		SELECT dr.id, d.id, d.reg_number, d.title, dr.relation_type
		FROM dbo.document_relations dr INNER JOIN dbo.documents d ON d.id = dr.source_document_id
		WHERE dr.target_document_id = @id`, sql.Named("id", id))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]relation, 0)
	for rows.Next() {
		var item relation
		if err := rows.Scan(&item.ID, &item.DocumentID, &item.RegNumber, &item.Title, &item.RelationType); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *server) regulationsForDocument(ctx context.Context, id int64) ([]regulationLink, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT dr.id, a.id, a.title, a.act_number, a.current_version,
			a.status, dr.clause_reference, a.official_url
		FROM dbo.document_regulations dr INNER JOIN dbo.regulatory_acts a ON a.id = dr.regulatory_act_id
		WHERE dr.document_id = @id ORDER BY a.title`, sql.Named("id", id))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]regulationLink, 0)
	for rows.Next() {
		var item regulationLink
		if err := rows.Scan(&item.ID, &item.ActID, &item.Title, &item.ActNumber,
			&item.Version, &item.Status, &item.Clause, &item.OfficialURL); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *server) addTargetAssignments(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if !hasRole(r.Context(), "vnb:owner", "vnb:administrator") {
		writeError(w, http.StatusForbidden, "только владелец документа может назначить круг ознакомления")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var input struct {
		AllEmployees bool `json:"allEmployees"`
		Targets      []struct {
			Employee     string `json:"employee"`
			DepartmentID int64  `json:"departmentId"`
			JobTitle     string `json:"jobTitle"`
		} `json:"targets"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil || (!input.AllEmployees && len(input.Targets) == 0) {
		writeError(w, http.StatusBadRequest, "задайте круг ознакомления")
		return
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		log.Printf("document target transaction failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось назначить круг ознакомления")
		return
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(r.Context(), `
		DELETE FROM dbo.document_targets WHERE document_id = @id`,
		sql.Named("id", id))
	if err != nil {
		log.Printf("document target reset failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось обновить круг ознакомления")
		return
	}
	if input.AllEmployees {
		if _, err := tx.ExecContext(r.Context(), `
			INSERT INTO dbo.document_targets (document_id, all_employees) VALUES (@id, 1)`,
			sql.Named("id", id)); err != nil {
			log.Printf("all-employee target insert failed: %v", err)
			writeError(w, http.StatusInternalServerError, "не удалось назначить круг ознакомления")
			return
		}
	}
	for _, target := range input.Targets {
		employee := strings.TrimSpace(target.Employee)
		jobTitle := strings.TrimSpace(target.JobTitle)
		if len([]rune(employee)) > 200 || len([]rune(jobTitle)) > 200 ||
			(employee == "" && target.DepartmentID < 1 && jobTitle == "") {
			writeError(w, http.StatusBadRequest, "проверьте параметры каждого круга ознакомления")
			return
		}
		if _, err := tx.ExecContext(r.Context(), `
			INSERT INTO dbo.document_targets (document_id, employee, department_id, job_title)
			VALUES (@id, @employee, @department, @jobTitle)`,
			sql.Named("id", id), sql.Named("employee", nullableString(employee)),
			sql.Named("department", nullableID(target.DepartmentID)), sql.Named("jobTitle", nullableString(jobTitle))); err != nil {
			log.Printf("document target insert failed: %v", err)
			writeError(w, http.StatusConflict, "не удалось сохранить круг ознакомления")
			return
		}
	}
	if err := assignCurrentAcknowledgements(r.Context(), tx, id); err != nil {
		log.Printf("current acknowledgement target assignment failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось назначить задания ознакомления")
		return
	}
	if err := insertAudit(r.Context(), tx, identity(r.Context()), "Изменение круга ознакомления",
		"document", id, clientIP(r)); err != nil {
		log.Printf("document target audit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось записать действие в журнал аудита")
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("document target commit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось назначить круг ознакомления")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) saveApprovalRoute(w http.ResponseWriter, r *http.Request) {
	if !hasRole(r.Context(), "vnb:administrator", "vnb:compliance-reviewer") {
		writeError(w, http.StatusForbidden, "недостаточно прав для настройки маршрутов")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var input struct {
		TypeID int64               `json:"typeId"`
		Name   string              `json:"name"`
		Steps  []approvalStepInput `json:"steps"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "некорректное описание маршрута")
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.TypeID < 1 || input.Name == "" || len([]rune(input.Name)) > 200 ||
		len(input.Steps) == 0 || len(input.Steps) > 50 {
		writeError(w, http.StatusBadRequest, "маршрут должен содержать от 1 до 50 шагов")
		return
	}
	sort.Slice(input.Steps, func(i, j int) bool { return input.Steps[i].Order < input.Steps[j].Order })
	for _, step := range input.Steps {
		step.Login = strings.TrimSpace(step.Login)
		step.Role = strings.TrimSpace(step.Role)
		if step.Order < 1 || (step.Login == "") == (step.Role == "") ||
			(step.Login != "" && len([]rune(step.Login)) > 200) ||
			(step.Role != "" && (!strings.HasPrefix(step.Role, "vnb:") || len(step.Role) > 100)) {
			writeError(w, http.StatusBadRequest, "каждый шаг должен содержать порядковый номер и учётную запись или роль vnb:*")
			return
		}
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		log.Printf("approval route transaction failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить маршрут")
		return
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(r.Context(), `
		UPDATE dbo.approval_routes SET is_active = 0
		WHERE document_type_id = @typeID AND is_active = 1;
		INSERT INTO dbo.approval_routes (document_type_id, name) VALUES (@typeID, @name)`,
		sql.Named("typeID", input.TypeID), sql.Named("name", input.Name))
	if err != nil {
		log.Printf("approval route insert failed: %v", err)
		writeError(w, http.StatusBadRequest, "не удалось создать маршрут; проверьте вид документа")
		return
	}
	var routeID int64
	if err := tx.QueryRowContext(r.Context(), `
		SELECT TOP (1) id FROM dbo.approval_routes
		WHERE document_type_id = @typeID AND name = @name ORDER BY id DESC`,
		sql.Named("typeID", input.TypeID), sql.Named("name", input.Name)).Scan(&routeID); err != nil {
		log.Printf("approval route id query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось получить новый маршрут")
		return
	}
	for _, step := range input.Steps {
		if _, err := tx.ExecContext(r.Context(), `
			INSERT INTO dbo.approval_route_steps (route_id, step_order, approver_login, approver_role, required)
			VALUES (@route, @step, @login, @role, @required)`,
			sql.Named("route", routeID), sql.Named("step", step.Order),
			sql.Named("login", nullableString(step.Login)), sql.Named("role", nullableString(step.Role)),
			sql.Named("required", step.Required)); err != nil {
			log.Printf("approval route step insert failed: %v", err)
			writeError(w, http.StatusConflict, "не удалось сохранить шаг маршрута")
			return
		}
	}
	if err := insertAudit(r.Context(), tx, identity(r.Context()), "Изменение маршрута согласования",
		"approval_route", routeID, clientIP(r)); err != nil {
		log.Printf("approval route audit insert failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось записать действие в журнал аудита")
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("approval route commit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить маршрут")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": routeID})
}

func (s *server) listApprovalRoutes(w http.ResponseWriter, r *http.Request) {
	if !hasRole(r.Context(), "vnb:administrator", "vnb:compliance-reviewer", "vnb:auditor") {
		writeError(w, http.StatusForbidden, "недостаточно прав для просмотра маршрутов")
		return
	}
	rows, err := s.db.QueryContext(r.Context(), `
		SELECT r.id, t.name, r.name, s.step_order, s.approver_login, s.approver_role, s.required
		FROM dbo.approval_routes r
		INNER JOIN dbo.document_types t ON t.id = r.document_type_id
		LEFT JOIN dbo.approval_route_steps s ON s.route_id = r.id
		WHERE r.is_active = 1 ORDER BY t.sort_order, r.id, s.step_order`)
	if err != nil {
		log.Printf("approval route list query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить маршруты")
		return
	}
	defer rows.Close()
	type item struct {
		ID       int64  `json:"id"`
		Type     string `json:"type"`
		Name     string `json:"name"`
		Order    *int   `json:"order"`
		Login    string `json:"login"`
		Role     string `json:"role"`
		Required bool   `json:"required"`
	}
	items := make([]item, 0)
	for rows.Next() {
		var i item
		var order sql.NullInt64
		var login, role sql.NullString
		if err := rows.Scan(&i.ID, &i.Type, &i.Name, &order, &login, &role, &i.Required); err != nil {
			log.Printf("approval route list scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения маршрутов")
			return
		}
		if order.Valid {
			value := int(order.Int64)
			i.Order = &value
		}
		i.Login, i.Role = login.String, role.String
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		log.Printf("approval route list iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения маршрутов")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *server) listDocumentTargets(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if !hasRole(r.Context(), "vnb:owner", "vnb:administrator", "vnb:auditor") {
		writeError(w, http.StatusForbidden, "недостаточно прав для просмотра круга ознакомления")
		return
	}
	rows, err := s.db.QueryContext(r.Context(), `
		SELECT t.employee, dep.name, t.job_title, t.all_employees
		FROM dbo.document_targets t LEFT JOIN dbo.departments dep ON dep.id = t.department_id
		WHERE t.document_id = @id ORDER BY dep.name, t.job_title, t.employee`,
		sql.Named("id", id))
	if err != nil {
		log.Printf("document target list query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить круг ознакомления")
		return
	}
	defer rows.Close()
	type item struct {
		Employee     *string `json:"employee"`
		Department   *string `json:"department"`
		JobTitle     *string `json:"jobTitle"`
		AllEmployees bool    `json:"allEmployees"`
	}
	items := make([]item, 0)
	for rows.Next() {
		var i item
		var employee, department, title sql.NullString
		if err := rows.Scan(&employee, &department, &title, &i.AllEmployees); err != nil {
			log.Printf("document target scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения круга ознакомления")
			return
		}
		if employee.Valid {
			value := employee.String
			i.Employee = &value
		}
		if department.Valid {
			value := department.String
			i.Department = &value
		}
		if title.Valid {
			value := title.String
			i.JobTitle = &value
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		log.Printf("document target list iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения круга ознакомления")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *server) exportReport(w http.ResponseWriter, r *http.Request) {
	if !hasConfiguredSectionPermissions(r.Context()) &&
		!hasRole(r.Context(), "vnb:administrator", "vnb:auditor", "vnb:compliance-reviewer") {
		writeError(w, http.StatusForbidden, "отчёты доступны уполномоченным пользователям")
		return
	}
	name := r.PathValue("name")
	format := r.URL.Query().Get("format")
	if format == "pdf" {
		s.generatePDFReport(w, r)
		return
	}
	queries := map[string]string{
		"register": `SELECT d.reg_number, d.title, t.name, dep.name, d.version, d.status,
				d.access_level, d.approved_at, d.effective_at, d.review_at, d.developer
			FROM dbo.documents d JOIN dbo.document_types t ON t.id=d.type_id
			JOIN dbo.departments dep ON dep.id=d.department_id ORDER BY d.reg_number`,
		"reviews": `SELECT d.reg_number, d.title, dep.name, d.developer, d.review_at, d.status
			FROM dbo.documents d JOIN dbo.departments dep ON dep.id=d.department_id
			WHERE d.review_at IS NOT NULL ORDER BY d.review_at`,
		"approvals": `SELECT d.reg_number, d.title, a.approver_login, a.approver_role, a.step_order,
				a.status, a.due_at, a.decided_at, a.comment
			FROM dbo.document_approvals a JOIN dbo.documents d ON d.id=a.document_id
			ORDER BY a.due_at, d.reg_number, a.step_order`,
		"acknowledgements": `SELECT d.reg_number, d.title, dep.name, a.employee, a.due_at, a.acknowledged_at
			FROM dbo.acknowledgements a JOIN dbo.documents d ON d.id=a.document_id
			JOIN dbo.departments dep ON dep.id=d.department_id ORDER BY d.reg_number, a.employee`,
		"changes": `SELECT d.reg_number, d.title, v.version, v.status, v.changed_by, v.created_at
			FROM dbo.document_versions v JOIN dbo.documents d ON d.id=v.document_id
			WHERE v.created_at >= DATEADD(day,-365,SYSUTCDATETIME()) ORDER BY v.created_at DESC`,
		"regulations": `SELECT a.title, a.act_number, a.current_version, a.status, a.official_url,
				d.reg_number, d.title AS document_title, dr.clause_reference
			FROM dbo.regulatory_acts a LEFT JOIN dbo.document_regulations dr ON dr.regulatory_act_id=a.id
			LEFT JOIN dbo.documents d ON d.id=dr.document_id ORDER BY a.title`,
		"audit": `SELECT created_at, actor, action, object_type, object_id, ip_address
			FROM dbo.audit_log ORDER BY created_at DESC`,
	}
	query, ok := queries[name]
	if !ok {
		writeError(w, http.StatusNotFound, "неизвестный тип отчёта")
		return
	}
	rows, err := s.db.QueryContext(r.Context(), query)
	if err != nil {
		log.Printf("%s report query failed: %v", name, err)
		writeError(w, http.StatusInternalServerError, "не удалось сформировать отчёт")
		return
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		log.Printf("%s report columns failed: %v", name, err)
		writeError(w, http.StatusInternalServerError, "не удалось прочитать отчёт")
		return
	}
	data := make([][]string, 0)
	for rows.Next() {
		values := make([]any, len(columns))
		destinations := make([]any, len(columns))
		for i := range values {
			destinations[i] = &values[i]
		}
		if err := rows.Scan(destinations...); err != nil {
			log.Printf("%s report scan failed: %v", name, err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения отчёта")
			return
		}
		record := make([]string, len(columns))
		for i, value := range values {
			if value == nil {
				continue
			}
			switch v := value.(type) {
			case []byte:
				record[i] = string(v)
			case time.Time:
				record[i] = v.Format(time.RFC3339)
			default:
				record[i] = fmt.Sprint(v)
			}
		}
		data = append(data, record)
	}
	if err := rows.Err(); err != nil {
		log.Printf("%s report iteration failed: %v", name, err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения отчёта")
		return
	}
	if format == "xlsx" {
		s.writeXLSX(w, name, columns, data)
		return
	}
	if format != "" && format != "csv" {
		writeError(w, http.StatusBadRequest, "формат отчёта должен быть csv, xlsx или pdf")
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name + ".csv"}))
	writer := csv.NewWriter(w)
	writer.Comma = ';'
	_ = writer.Write(columns)
	for _, record := range data {
		_ = writer.Write(record)
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		log.Printf("%s report CSV write failed: %v", name, err)
	}
}

func (s *server) writeXLSX(w http.ResponseWriter, name string, columns []string, data [][]string) {
	file := excelize.NewFile()
	defer file.Close()
	sheet := file.GetSheetName(0)
	if err := file.SetSheetRow(sheet, "A1", &columns); err != nil {
		log.Printf("%s report XLSX header write failed: %v", name, err)
		writeError(w, http.StatusInternalServerError, "не удалось сформировать XLSX")
		return
	}
	for index, row := range data {
		cell, err := excelize.CoordinatesToCellName(1, index+2)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "ошибка создания XLSX")
			return
		}
		if err := file.SetSheetRow(sheet, cell, &row); err != nil {
			log.Printf("%s report XLSX row write failed: %v", name, err)
			writeError(w, http.StatusInternalServerError, "не удалось сформировать XLSX")
			return
		}
	}
	var output bytes.Buffer
	if err := file.Write(&output); err != nil {
		log.Printf("%s report XLSX generation failed: %v", name, err)
		writeError(w, http.StatusInternalServerError, "не удалось сформировать XLSX")
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name + ".xlsx"}))
	_, _ = w.Write(output.Bytes())
}

func (s *server) auditSearch(w http.ResponseWriter, r *http.Request) {
	if !hasConfiguredSectionPermissions(r.Context()) && !hasRole(r.Context(), "vnb:auditor", "vnb:administrator") {
		writeError(w, http.StatusForbidden, "журнал аудита доступен аудиторам")
		return
	}
	actor := strings.TrimSpace(r.URL.Query().Get("actor"))
	action := strings.TrimSpace(r.URL.Query().Get("action"))
	rows, err := s.db.QueryContext(r.Context(), `
		SELECT TOP (500) id, created_at, actor, action, object_type, object_id, ip_address
		FROM dbo.audit_log
		WHERE (@actor=N'' OR actor LIKE N'%' + @actor + N'%')
			AND (@action=N'' OR action LIKE N'%' + @action + N'%')
		ORDER BY created_at DESC`,
		sql.Named("actor", actor), sql.Named("action", action))
	if err != nil {
		log.Printf("audit search failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить журнал аудита")
		return
	}
	defer rows.Close()
	type entry struct {
		ID         int64     `json:"id"`
		CreatedAt  time.Time `json:"createdAt"`
		Actor      string    `json:"actor"`
		Action     string    `json:"action"`
		ObjectType string    `json:"objectType"`
		ObjectID   *int64    `json:"objectId"`
		IPAddress  string    `json:"ipAddress"`
	}
	items := make([]entry, 0)
	for rows.Next() {
		var item entry
		var objectID sql.NullInt64
		if err := rows.Scan(&item.ID, &item.CreatedAt, &item.Actor, &item.Action,
			&item.ObjectType, &objectID, &item.IPAddress); err != nil {
			log.Printf("audit entry scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения журнала аудита")
			return
		}
		if objectID.Valid {
			value := objectID.Int64
			item.ObjectID = &value
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		log.Printf("audit search iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения журнала аудита")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

var managedEmployeeRoles = map[string]struct{}{
	"vnb:developer": {}, "vnb:owner": {}, "vnb:restricted": {},
	"vnb:administrator": {}, "vnb:auditor": {}, "vnb:secretary": {},
	"vnb:legal-reviewer": {}, "vnb:compliance-reviewer": {}, "vnb:data-migrator": {},
}

func (s *server) listEmployees(w http.ResponseWriter, r *http.Request) {
	if !hasRole(r.Context(), "vnb:administrator") {
		writeError(w, http.StatusForbidden, "список пользователей доступен администратору")
		return
	}
	rows, err := s.db.QueryContext(r.Context(), `
		WITH employee_page AS (
			SELECT TOP (1000) id, login, display_name, email, department_id,
				job_title, is_active, synced_at, last_login_at
			FROM dbo.employees ORDER BY login
		)
		SELECT e.login, e.display_name, e.email, COALESCE(d.name, N''),
			e.job_title, e.is_active, e.synced_at, e.last_login_at, er.role_name
		FROM employee_page e
		LEFT JOIN dbo.departments d ON d.id=e.department_id
		LEFT JOIN dbo.employee_roles er ON er.employee_login=e.login
		ORDER BY e.login, er.role_name`)
	if err != nil {
		log.Printf("employee list failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить пользователей")
		return
	}
	defer rows.Close()
	type employee struct {
		Login       string     `json:"login"`
		DisplayName string     `json:"displayName"`
		Email       string     `json:"email"`
		Department  string     `json:"department"`
		JobTitle    string     `json:"jobTitle"`
		IsActive    bool       `json:"isActive"`
		SyncedAt    time.Time  `json:"syncedAt"`
		LastLoginAt *time.Time `json:"lastLoginAt"`
		Roles       []string   `json:"roles"`
		Sections    []string   `json:"sections"`
	}
	items := make([]employee, 0)
	indices := make(map[string]int)
	for rows.Next() {
		var login, role sql.NullString
		var lastLoginAt sql.NullTime
		var item employee
		if err := rows.Scan(&login, &item.DisplayName, &item.Email, &item.Department,
			&item.JobTitle, &item.IsActive, &item.SyncedAt, &lastLoginAt, &role); err != nil {
			log.Printf("employee list scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения пользователей")
			return
		}
		if lastLoginAt.Valid {
			item.LastLoginAt = &lastLoginAt.Time
		}
		if !login.Valid {
			writeError(w, http.StatusInternalServerError, "в справочнике найден пользователь без логина")
			return
		}
		item.Login = login.String
		index, exists := indices[item.Login]
		if !exists {
			item.Roles = make([]string, 0)
			index = len(items)
			indices[item.Login] = index
			items = append(items, item)
		}
		if role.Valid {
			items[index].Roles = append(items[index].Roles, role.String)
		}
	}
	if err := rows.Err(); err != nil {
		log.Printf("employee list iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения пользователей")
		return
	}
	if err := rows.Close(); err != nil {
		log.Printf("employee list close failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось завершить чтение пользователей")
		return
	}
	sectionRows, err := s.db.QueryContext(r.Context(), `
		SELECT e.login, CASE WHEN setting.employee_login IS NULL THEN 0 ELSE 1 END, p.section_key
		FROM (
			SELECT TOP (1000) login FROM dbo.employees ORDER BY login
		) e
		LEFT JOIN dbo.employee_section_settings setting ON setting.employee_login=e.login
		LEFT JOIN dbo.employee_section_permissions p ON p.employee_login=e.login
		ORDER BY e.login, p.section_key`)
	if err != nil {
		log.Printf("employee section permission list failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить доступ к разделам")
		return
	}
	for sectionRows.Next() {
		var login string
		var configured int
		var section sql.NullString
		if err := sectionRows.Scan(&login, &configured, &section); err != nil {
			sectionRows.Close()
			log.Printf("employee section permission scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения доступа к разделам")
			return
		}
		index, exists := indices[login]
		if !exists {
			continue
		}
		if configured == 0 {
			items[index].Sections = append(items[index].Sections[:0], managedEmployeeSections...)
		} else if section.Valid {
			items[index].Sections = append(items[index].Sections, section.String)
		}
	}
	if err := sectionRows.Err(); err != nil {
		sectionRows.Close()
		log.Printf("employee section permission iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения доступа к разделам")
		return
	}
	if err := sectionRows.Close(); err != nil {
		log.Printf("employee section permission close failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось завершить чтение доступа к разделам")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *server) createEmployee(w http.ResponseWriter, r *http.Request) {
	if !hasRole(r.Context(), "vnb:administrator") {
		writeError(w, http.StatusForbidden, "создавать пользователей может только администратор")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	var input struct {
		Login       string   `json:"login"`
		DisplayName string   `json:"displayName"`
		Email       string   `json:"email"`
		Department  string   `json:"department"`
		JobTitle    string   `json:"jobTitle"`
		Password    string   `json:"password"`
		Sections    []string `json:"sections"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "проверьте данные пользователя")
		return
	}
	if err := validateEmployeeSections(input.Sections); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	input.Login = strings.TrimSpace(input.Login)
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	input.Email = strings.TrimSpace(input.Email)
	input.Department = strings.TrimSpace(input.Department)
	input.JobTitle = strings.TrimSpace(input.JobTitle)
	if s.authMode == "local" {
		if err := validatePassword(input.Password); err != nil {
			writeError(w, http.StatusBadRequest, "пароль должен содержать не менее 12 символов и не более 128 байт")
			return
		}
	}
	if input.Login == "" || input.DisplayName == "" || len([]rune(input.Login)) > 200 ||
		len([]rune(input.DisplayName)) > 200 || len(input.Email) > 320 ||
		len([]rune(input.Department)) > 200 || len([]rune(input.JobTitle)) > 200 ||
		strings.ContainsAny(input.Login, "\r\n") {
		writeError(w, http.StatusBadRequest, "проверьте логин и допустимую длину полей")
		return
	}
	if input.Email != "" {
		address, err := mail.ParseAddress(input.Email)
		if err != nil || address.Address != input.Email {
			writeError(w, http.StatusBadRequest, "укажите корректный адрес электронной почты")
			return
		}
	}
	var passwordHash any
	if input.Password != "" {
		hash, err := hashPassword(input.Password)
		if err != nil {
			log.Printf("employee password hashing failed: %v", err)
			writeError(w, http.StatusInternalServerError, "не удалось создать пароль пользователя")
			return
		}
		passwordHash = hash
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		log.Printf("employee creation transaction failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать пользователя")
		return
	}
	defer tx.Rollback()
	var existing string
	err = tx.QueryRowContext(r.Context(), `
		SELECT login FROM dbo.employees WHERE login=@login`,
		sql.Named("login", input.Login)).Scan(&existing)
	if err == nil {
		writeError(w, http.StatusConflict, "пользователь с таким логином уже существует")
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		log.Printf("employee duplicate check failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось проверить пользователя")
		return
	}
	var departmentID any
	if input.Department != "" {
		var id int64
		err := tx.QueryRowContext(r.Context(), `
			SELECT id FROM dbo.departments WITH (UPDLOCK, HOLDLOCK) WHERE name=@name`,
			sql.Named("name", input.Department)).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			err = tx.QueryRowContext(r.Context(), `
				INSERT INTO dbo.departments (name, code)
				OUTPUT INSERTED.id
				VALUES (@name, CONCAT(N'D', LEFT(REPLACE(CONVERT(NVARCHAR(36), NEWID()), N'-', N''), 19)))`,
				sql.Named("name", input.Department)).Scan(&id)
		}
		if err != nil {
			log.Printf("employee department lookup or creation failed: %v", err)
			writeError(w, http.StatusInternalServerError, "не удалось проверить подразделение")
			return
		}
		departmentID = id
	}
	var employeeID int64
	if s.authMode == "local" {
		err = tx.QueryRowContext(r.Context(), `
			INSERT INTO dbo.employees (login,display_name,email,department_id,job_title,is_active,password_hash)
			OUTPUT INSERTED.id
			VALUES (@login,@display,@email,@department,@title,1,@passwordHash)`,
			sql.Named("login", input.Login), sql.Named("display", input.DisplayName),
			sql.Named("email", input.Email), sql.Named("department", departmentID),
			sql.Named("title", input.JobTitle), sql.Named("passwordHash", passwordHash)).Scan(&employeeID)
	} else {
		err = tx.QueryRowContext(r.Context(), `
			INSERT INTO dbo.employees (login,display_name,email,department_id,job_title,is_active)
			OUTPUT INSERTED.id
			VALUES (@login,@display,@email,@department,@title,1)`,
			sql.Named("login", input.Login), sql.Named("display", input.DisplayName),
			sql.Named("email", input.Email), sql.Named("department", departmentID),
			sql.Named("title", input.JobTitle)).Scan(&employeeID)
	}
	if err != nil {
		log.Printf("employee insert failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось добавить пользователя")
		return
	}
	if err := replaceEmployeeSections(r.Context(), tx, input.Login, identity(r.Context()), input.Sections); err != nil {
		log.Printf("employee section permission assignment failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось назначить доступ к разделам")
		return
	}
	if err := insertAudit(r.Context(), tx, identity(r.Context()), "Создание пользователя",
		"employee", employeeID, clientIP(r)); err != nil {
		log.Printf("employee creation audit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось записать действие в журнал аудита")
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("employee creation commit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить пользователя")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"login": input.Login})
}

func (s *server) deleteEmployee(w http.ResponseWriter, r *http.Request) {
	if !hasRole(r.Context(), "vnb:administrator") {
		writeError(w, http.StatusForbidden, "удалять пользователей может только администратор")
		return
	}
	login := strings.TrimSpace(r.PathValue("login"))
	if login == "" || len([]rune(login)) > 200 || strings.ContainsAny(login, "\r\n") {
		writeError(w, http.StatusBadRequest, "укажите корректный логин пользователя")
		return
	}
	if strings.EqualFold(login, identity(r.Context())) {
		writeError(w, http.StatusConflict, "нельзя удалить собственную учётную запись")
		return
	}

	tx, err := s.db.BeginTx(r.Context(), &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		log.Printf("employee deletion transaction failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось удалить пользователя")
		return
	}
	defer tx.Rollback()

	var employeeID int64
	var employeeActive bool
	if err := tx.QueryRowContext(r.Context(), `
		SELECT id, is_active FROM dbo.employees WITH (UPDLOCK, HOLDLOCK) WHERE login=@login`,
		sql.Named("login", login)).Scan(&employeeID, &employeeActive); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "пользователь не найден")
			return
		}
		log.Printf("employee deletion target lookup failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось проверить пользователя")
		return
	}
	var otherAdministrators int
	if err := tx.QueryRowContext(r.Context(), `
		SELECT COUNT(*)
		FROM dbo.employee_roles er WITH (UPDLOCK, HOLDLOCK)
		INNER JOIN dbo.employees e ON e.login=er.employee_login AND e.is_active=1
		WHERE er.role_name=N'vnb:administrator' AND er.employee_login<>@login`,
		sql.Named("login", login)).Scan(&otherAdministrators); err != nil {
		log.Printf("remaining administrators query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось проверить права администратора")
		return
	}
	var isAdministrator bool
	if err := tx.QueryRowContext(r.Context(), `
		SELECT CASE WHEN EXISTS (
			SELECT 1 FROM dbo.employee_roles WHERE employee_login=@login
				AND role_name=N'vnb:administrator'
		) THEN 1 ELSE 0 END`,
		sql.Named("login", login)).Scan(&isAdministrator); err != nil {
		log.Printf("employee administrator role lookup failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось проверить права пользователя")
		return
	}
	if isAdministrator && employeeActive && otherAdministrators == 0 {
		writeError(w, http.StatusConflict, "нельзя удалить последнего активного администратора")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
		DELETE FROM dbo.employee_roles WHERE employee_login=@login`,
		sql.Named("login", login)); err != nil {
		log.Printf("employee role cleanup failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось удалить права пользователя")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
		DELETE FROM dbo.employees WHERE id=@id`,
		sql.Named("id", employeeID)); err != nil {
		log.Printf("employee deletion failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось удалить пользователя")
		return
	}
	if err := insertAudit(r.Context(), tx, identity(r.Context()), "Удаление пользователя",
		"employee", employeeID, clientIP(r)); err != nil {
		log.Printf("employee deletion audit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось записать действие в журнал аудита")
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("employee deletion commit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось удалить пользователя")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"login": login})
}

func (s *server) updateEmployeeRoles(w http.ResponseWriter, r *http.Request) {
	if !hasRole(r.Context(), "vnb:administrator") {
		writeError(w, http.StatusForbidden, "права доступа может изменять только администратор")
		return
	}
	login := strings.TrimSpace(r.PathValue("login"))
	if login == "" || len([]rune(login)) > 200 || strings.ContainsAny(login, "\r\n") {
		writeError(w, http.StatusBadRequest, "укажите корректный логин пользователя")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	var input struct {
		Roles    []string  `json:"roles"`
		Sections *[]string `json:"sections"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || input.Roles == nil || len(input.Roles) > len(managedEmployeeRoles) {
		writeError(w, http.StatusBadRequest, "передайте список допустимых ролей")
		return
	}
	seen := make(map[string]struct{}, len(input.Roles))
	for i, role := range input.Roles {
		role = strings.ToLower(strings.TrimSpace(role))
		if !isManagedEmployeeRole(role) {
			writeError(w, http.StatusBadRequest, "выбрана неизвестная роль")
			return
		}
		if _, duplicate := seen[role]; duplicate {
			writeError(w, http.StatusBadRequest, "список ролей содержит повтор")
			return
		}
		seen[role] = struct{}{}
		input.Roles[i] = role
	}
	if input.Sections != nil {
		if err := validateEmployeeSections(*input.Sections); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		log.Printf("employee roles transaction failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось изменить права доступа")
		return
	}
	defer tx.Rollback()
	var employeeID int64
	if err := tx.QueryRowContext(r.Context(), `
		SELECT id FROM dbo.employees WHERE login=@login`,
		sql.Named("login", login)).Scan(&employeeID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "пользователь не найден")
			return
		}
		log.Printf("employee role target lookup failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось проверить пользователя")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
		DELETE FROM dbo.employee_roles WHERE employee_login=@login`,
		sql.Named("login", login)); err != nil {
		log.Printf("employee role deletion failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось заменить права доступа")
		return
	}
	for _, role := range input.Roles {
		if _, err := tx.ExecContext(r.Context(), `
			INSERT INTO dbo.employee_roles (employee_login,role_name,assigned_by)
			VALUES (@login,@role,@actor)`,
			sql.Named("login", login), sql.Named("role", role),
			sql.Named("actor", identity(r.Context()))); err != nil {
			log.Printf("employee role assignment failed: %v", err)
			writeError(w, http.StatusInternalServerError, "не удалось назначить право доступа")
			return
		}
	}
	if input.Sections != nil {
		if err := replaceEmployeeSections(r.Context(), tx, login, identity(r.Context()), *input.Sections); err != nil {
			log.Printf("employee section permission update failed: %v", err)
			writeError(w, http.StatusInternalServerError, "не удалось сохранить доступ к разделам")
			return
		}
	}
	if err := insertAudit(r.Context(), tx, identity(r.Context()), "Изменение прав доступа пользователя",
		"employee", employeeID, clientIP(r)); err != nil {
		log.Printf("employee roles audit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось записать действие в журнал аудита")
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("employee roles commit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить права доступа")
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"roles": len(input.Roles)})
}

func replaceEmployeeSections(ctx context.Context, tx *sql.Tx, login, actor string, sections []string) error {
	if _, err := tx.ExecContext(ctx, `
		IF NOT EXISTS (SELECT 1 FROM dbo.employee_section_settings WHERE employee_login=@login)
			INSERT INTO dbo.employee_section_settings (employee_login,configured_by)
			VALUES (@login,@actor);
		DELETE FROM dbo.employee_section_permissions WHERE employee_login=@login;`,
		sql.Named("login", login), sql.Named("actor", actor)); err != nil {
		return err
	}
	for _, section := range sections {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO dbo.employee_section_permissions (employee_login,section_key,granted_by)
			VALUES (@login,@section,@actor)`,
			sql.Named("login", login), sql.Named("section", section),
			sql.Named("actor", actor)); err != nil {
			return err
		}
	}
	return nil
}

func isManagedEmployeeRole(role string) bool {
	_, ok := managedEmployeeRoles[role]
	return ok
}

func (s *server) syncEmployees(w http.ResponseWriter, r *http.Request) {
	if !hasRole(r.Context(), "vnb:administrator") {
		writeError(w, http.StatusForbidden, "синхронизация справочника доступна администратору")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
	var input []struct {
		Login       string   `json:"login"`
		DisplayName string   `json:"displayName"`
		Email       string   `json:"email"`
		Department  string   `json:"department"`
		JobTitle    string   `json:"jobTitle"`
		IsActive    bool     `json:"isActive"`
		Roles       []string `json:"roles"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || len(input) > 10000 {
		writeError(w, http.StatusBadRequest, "передайте список не более чем из 10000 сотрудников")
		return
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		log.Printf("employee sync transaction failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось синхронизировать сотрудников")
		return
	}
	defer tx.Rollback()
	seen := make(map[string]struct{}, len(input))
	for _, employee := range input {
		employee.Login = strings.TrimSpace(employee.Login)
		employee.DisplayName = strings.TrimSpace(employee.DisplayName)
		employee.Email = strings.TrimSpace(employee.Email)
		employee.Department = strings.TrimSpace(employee.Department)
		employee.JobTitle = strings.TrimSpace(employee.JobTitle)
		if employee.Login == "" || employee.DisplayName == "" ||
			len([]rune(employee.Login)) > 200 || len([]rune(employee.DisplayName)) > 200 ||
			len(employee.Email) > 320 || len([]rune(employee.Department)) > 200 ||
			len([]rune(employee.JobTitle)) > 200 || len(employee.Roles) > 30 {
			writeError(w, http.StatusBadRequest, "проверьте логин и длину полей сотрудника")
			return
		}
		for i, role := range employee.Roles {
			employee.Roles[i] = strings.ToLower(strings.TrimSpace(role))
			if !strings.HasPrefix(employee.Roles[i], "vnb:") || len(employee.Roles[i]) > 100 {
				writeError(w, http.StatusBadRequest, "роли сотрудников должны иметь формат vnb:*")
				return
			}
		}
		sort.Strings(employee.Roles)
		employee.Roles = uniqueStrings(employee.Roles)
		if _, exists := seen[strings.ToLower(employee.Login)]; exists {
			writeError(w, http.StatusBadRequest, "логины сотрудников в запросе должны быть уникальны")
			return
		}
		seen[strings.ToLower(employee.Login)] = struct{}{}
		var departmentID any
		if employee.Department != "" {
			var id int64
			if err := tx.QueryRowContext(r.Context(), `
				SELECT id FROM dbo.departments WHERE name = @name`, sql.Named("name", employee.Department)).Scan(&id); err != nil {
				log.Printf("employee sync department lookup failed: %v", err)
				writeError(w, http.StatusBadRequest, "подразделение сотрудника не найдено в справочнике")
				return
			}
			departmentID = id
		}
		result, err := tx.ExecContext(r.Context(), `
			UPDATE dbo.employees SET display_name=@display, email=@email, department_id=@department,
				job_title=@title, is_active=@active, synced_at=SYSUTCDATETIME() WHERE login=@login`,
			sql.Named("display", employee.DisplayName), sql.Named("email", employee.Email),
			sql.Named("department", departmentID), sql.Named("title", employee.JobTitle),
			sql.Named("active", employee.IsActive), sql.Named("login", employee.Login))
		if err != nil {
			log.Printf("employee sync update failed: %v", err)
			writeError(w, http.StatusInternalServerError, "не удалось обновить сотрудника")
			return
		}
		affected, err := result.RowsAffected()
		if err != nil {
			log.Printf("employee sync rows affected failed: %v", err)
			writeError(w, http.StatusInternalServerError, "не удалось проверить справочник сотрудников")
			return
		}
		if affected == 0 {
			if _, err := tx.ExecContext(r.Context(), `
				INSERT INTO dbo.employees (login, display_name, email, department_id, job_title, is_active)
				VALUES (@login, @display, @email, @department, @title, @active)`,
				sql.Named("login", employee.Login), sql.Named("display", employee.DisplayName),
				sql.Named("email", employee.Email), sql.Named("department", departmentID),
				sql.Named("title", employee.JobTitle), sql.Named("active", employee.IsActive)); err != nil {
				log.Printf("employee sync insert failed: %v", err)
				writeError(w, http.StatusInternalServerError, "не удалось добавить сотрудника")
				return
			}
		}
		if employee.Roles != nil {
			if _, err := tx.ExecContext(r.Context(), `
				DELETE FROM dbo.employee_roles WHERE employee_login=@login`,
				sql.Named("login", employee.Login)); err != nil {
				log.Printf("employee role replacement failed: %v", err)
				writeError(w, http.StatusInternalServerError, "не удалось обновить роли сотрудника")
				return
			}
			for _, role := range employee.Roles {
				if _, err := tx.ExecContext(r.Context(), `
					INSERT INTO dbo.employee_roles (employee_login, role_name, assigned_by)
					VALUES (@login, @role, @actor)`,
					sql.Named("login", employee.Login), sql.Named("role", role),
					sql.Named("actor", identity(r.Context()))); err != nil {
					log.Printf("employee role assignment failed: %v", err)
					writeError(w, http.StatusInternalServerError, "не удалось назначить роль сотруднику")
					return
				}
			}
		}
	}
	if err := insertAudit(r.Context(), tx, identity(r.Context()), "Синхронизация сотрудников",
		"employees", int64(len(input)), clientIP(r)); err != nil {
		log.Printf("employee sync audit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось записать действие в журнал аудита")
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("employee sync commit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось синхронизировать сотрудников")
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"synchronized": len(input)})
}

func (s *server) setRequiredDocuments(w http.ResponseWriter, r *http.Request) {
	if !hasRole(r.Context(), "vnb:administrator", "vnb:compliance-reviewer") {
		writeError(w, http.StatusForbidden, "перечень обязательных документов ведёт служба комплаенс")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var input struct {
		DocumentID   int64  `json:"documentId"`
		DepartmentID int64  `json:"departmentId"`
		JobTitle     string `json:"jobTitle"`
		Required     bool   `json:"required"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.DocumentID < 1 ||
		input.DepartmentID < 0 || len([]rune(input.JobTitle)) > 200 {
		writeError(w, http.StatusBadRequest, "проверьте параметры обязательного документа")
		return
	}
	input.JobTitle = strings.TrimSpace(input.JobTitle)
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		log.Printf("required document transaction failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось изменить обязательность документа")
		return
	}
	defer tx.Rollback()
	if input.Required {
		if _, err := tx.ExecContext(r.Context(), `
			IF NOT EXISTS (SELECT 1 FROM dbo.required_documents
				WHERE document_id=@document
					AND ((department_id=@department) OR (department_id IS NULL AND @department IS NULL))
					AND ((job_title=@jobTitle) OR (job_title IS NULL AND @jobTitle IS NULL)))
			INSERT INTO dbo.required_documents (document_id, department_id, job_title)
			VALUES (@document, @department, @jobTitle)`,
			sql.Named("document", input.DocumentID), sql.Named("department", nullableID(input.DepartmentID)),
			sql.Named("jobTitle", nullableString(input.JobTitle))); err != nil {
			log.Printf("required document insert failed: %v", err)
			writeError(w, http.StatusConflict, "не удалось назначить обязательный документ")
			return
		}
		if err := assignCurrentAcknowledgements(r.Context(), tx, input.DocumentID); err != nil {
			log.Printf("required document acknowledgement assignment failed: %v", err)
			writeError(w, http.StatusInternalServerError, "не удалось назначить задания ознакомления")
			return
		}
	} else if _, err := tx.ExecContext(r.Context(), `
		DELETE FROM dbo.required_documents WHERE document_id=@document
			AND ((department_id=@department) OR (department_id IS NULL AND @department IS NULL))
			AND ((job_title=@jobTitle) OR (job_title IS NULL AND @jobTitle IS NULL))`,
		sql.Named("document", input.DocumentID), sql.Named("department", nullableID(input.DepartmentID)),
		sql.Named("jobTitle", nullableString(input.JobTitle))); err != nil {
		log.Printf("required document delete failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось снять обязательность документа")
		return
	}
	if err := insertAudit(r.Context(), tx, identity(r.Context()), "Изменение перечня обязательных документов",
		"document", input.DocumentID, clientIP(r)); err != nil {
		log.Printf("required document audit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось записать действие в журнал аудита")
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("required document commit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить перечень обязательных документов")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) listRequiredDocuments(w http.ResponseWriter, r *http.Request) {
	if !hasRole(r.Context(), "vnb:administrator", "vnb:compliance-reviewer") {
		writeError(w, http.StatusForbidden, "перечень обязательных документов доступен службе комплаенс")
		return
	}
	rows, err := s.db.QueryContext(r.Context(), `
		SELECT rd.document_id, d.reg_number, d.title, rd.department_id, dep.name, rd.job_title
		FROM dbo.required_documents rd
		INNER JOIN dbo.documents d ON d.id=rd.document_id
		LEFT JOIN dbo.departments dep ON dep.id=rd.department_id
		ORDER BY d.reg_number, dep.name, rd.job_title`)
	if err != nil {
		log.Printf("required document list query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить перечень обязательных документов")
		return
	}
	defer rows.Close()
	type item struct {
		DocumentID   int64   `json:"documentId"`
		Number       string  `json:"number"`
		Title        string  `json:"title"`
		DepartmentID *int64  `json:"departmentId"`
		Department   *string `json:"department"`
		JobTitle     *string `json:"jobTitle"`
	}
	items := make([]item, 0)
	for rows.Next() {
		var current item
		var department, jobTitle sql.NullString
		var departmentID sql.NullInt64
		if err := rows.Scan(&current.DocumentID, &current.Number, &current.Title, &departmentID, &department, &jobTitle); err != nil {
			log.Printf("required document list scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения перечня обязательных документов")
			return
		}
		if departmentID.Valid {
			current.DepartmentID = &departmentID.Int64
		}
		if department.Valid {
			current.Department = &department.String
		}
		if jobTitle.Valid {
			current.JobTitle = &jobTitle.String
		}
		items = append(items, current)
	}
	if err := rows.Err(); err != nil {
		log.Printf("required document list iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения перечня обязательных документов")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *server) importTemplate(w http.ResponseWriter, r *http.Request) {
	if !hasRole(r.Context(), "vnb:administrator", "vnb:compliance-reviewer") {
		writeError(w, http.StatusForbidden, "шаблон импорта доступен администраторам библиотеки")
		return
	}
	headers := []string{
		"Регистрационный номер", "Наименование", "Вид", "Владелец", "Версия",
		"Статус", "Гриф доступа", "Аннотация", "Ключевые слова", "Разработчик",
		"Номер утверждения", "Дата утверждения", "Дата введения", "Дата пересмотра",
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": "vnb-import-template.csv"}))
	_, _ = w.Write([]byte{0xEF, 0xBB, 0xBF})
	writer := csv.NewWriter(w)
	writer.Comma = ';'
	_ = writer.Write(headers)
	writer.Flush()
	if err := writer.Error(); err != nil {
		log.Printf("import template write failed: %v", err)
	}
}

func (s *server) importDocuments(w http.ResponseWriter, r *http.Request) {
	if !hasRole(r.Context(), "vnb:administrator", "vnb:compliance-reviewer") {
		writeError(w, http.StatusForbidden, "импорт доступен администраторам библиотеки")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 12<<20)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "файл импорта повреждён или превышает 12 МБ")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "передайте CSV или XLSX в поле file")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 12<<20+1))
	if err != nil || len(data) == 0 || len(data) > 12<<20 {
		writeError(w, http.StatusBadRequest, "не удалось прочитать файл импорта")
		return
	}
	var records [][]string
	switch strings.ToLower(filepath.Ext(header.Filename)) {
	case ".csv":
		reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})))
		reader.Comma = ';'
		reader.FieldsPerRecord = -1
		records, err = reader.ReadAll()
	case ".xlsx":
		var workbook *excelize.File
		workbook, err = excelize.OpenReader(bytes.NewReader(data))
		if err == nil {
			sheets := workbook.GetSheetList()
			if len(sheets) == 0 {
				err = errors.New("XLSX file contains no worksheets")
			} else {
				records, err = workbook.GetRows(sheets[0])
			}
			if closeErr := workbook.Close(); err == nil && closeErr != nil {
				err = closeErr
			}
		}
	default:
		writeError(w, http.StatusUnsupportedMediaType, "поддерживаются файлы CSV и XLSX")
		return
	}
	if err != nil {
		log.Printf("document import parse failed: %v", err)
		writeError(w, http.StatusBadRequest, "не удалось прочитать таблицу импорта")
		return
	}
	if len(records) < 2 || len(records) > 10001 {
		writeError(w, http.StatusBadRequest, "таблица должна содержать заголовок и не более 10000 документов")
		return
	}
	headers := make(map[string]int, len(records[0]))
	for i, value := range records[0] {
		key := strings.ToLower(strings.TrimSpace(value))
		if key != "" {
			if _, duplicate := headers[key]; duplicate {
				writeError(w, http.StatusBadRequest, "заголовки столбцов должны быть уникальны")
				return
			}
			headers[key] = i
		}
	}
	get := func(record []string, names ...string) string {
		for _, name := range names {
			if index, ok := headers[strings.ToLower(name)]; ok && index < len(record) {
				return strings.TrimSpace(record[index])
			}
		}
		return ""
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		log.Printf("document import transaction failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось начать импорт")
		return
	}
	defer tx.Rollback()
	seen := make(map[string]struct{}, len(records)-1)
	imported := 0
	for rowIndex, record := range records[1:] {
		rowNumber := rowIndex + 2
		number := get(record, "регистрационный номер", "reg_number", "номер")
		title := get(record, "наименование", "title")
		typeName := get(record, "вид", "тип", "type")
		owner := get(record, "владелец", "подразделение-владелец", "department")
		version := get(record, "версия", "version")
		status := get(record, "статус", "status")
		access := get(record, "гриф доступа", "access_level")
		summary := get(record, "аннотация", "summary")
		keywords := get(record, "ключевые слова", "keywords")
		developer := get(record, "разработчик", "developer")
		approvalNumber := get(record, "номер утверждения", "approval_number")
		approvalDateText := get(record, "дата утверждения", "approval_date")
		effectiveDateText := get(record, "дата введения", "effective_at")
		reviewDateText := get(record, "дата пересмотра", "review_at")
		if number == "" || title == "" || typeName == "" || owner == "" {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("строка %d: заполните номер, наименование, вид и владельца", rowNumber))
			return
		}
		if len([]rune(number)) > 50 || len([]rune(title)) > 500 || len([]rune(summary)) > 2000 ||
			len([]rune(keywords)) > 1000 || len([]rune(developer)) > 200 {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("строка %d: превышена допустимая длина поля", rowNumber))
			return
		}
		if _, exists := seen[strings.ToLower(number)]; exists {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("строка %d: номер документа повторяется в файле", rowNumber))
			return
		}
		seen[strings.ToLower(number)] = struct{}{}
		var typeID, departmentID int64
		err = tx.QueryRowContext(r.Context(), `
			SELECT id FROM dbo.document_types WHERE name=@value OR code=@value`,
			sql.Named("value", typeName)).Scan(&typeID)
		if err != nil {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("строка %d: вид документа не найден", rowNumber))
			return
		}
		err = tx.QueryRowContext(r.Context(), `
			SELECT id FROM dbo.departments WHERE name=@value OR code=@value`,
			sql.Named("value", owner)).Scan(&departmentID)
		if err != nil {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("строка %d: подразделение не найдено", rowNumber))
			return
		}
		if version == "" {
			version = "1.0"
		}
		if _, _, err := parseVersion(version); err != nil {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("строка %d: неверный номер версии", rowNumber))
			return
		}
		if status == "" {
			status = "Черновик"
		}
		switch status {
		case "Черновик", "Действует", "На пересмотре", "Приостановлен", "Утратил силу":
		default:
			writeError(w, http.StatusBadRequest, fmt.Sprintf("строка %d: импорт допускает только черновики или существующие редакции из реестра", rowNumber))
			return
		}
		var approvalDate, effectiveDate, reviewDate *time.Time
		if status != "Черновик" {
			if !hasRole(r.Context(), "vnb:data-migrator") {
				writeError(w, http.StatusForbidden, "для переноса утверждённых документов требуется роль vnb:data-migrator")
				return
			}
			var dateErr error
			approvalDate, dateErr = parseOptionalDate(approvalDateText)
			if dateErr == nil {
				effectiveDate, dateErr = parseOptionalDate(effectiveDateText)
			}
			if dateErr == nil {
				reviewDate, dateErr = parseOptionalDate(reviewDateText)
			}
			if dateErr != nil || approvalNumber == "" || approvalDate == nil ||
				effectiveDate == nil || reviewDate == nil || len([]rune(approvalNumber)) > 100 ||
				effectiveDate.Before(*approvalDate) || reviewDate.Before(*effectiveDate) {
				writeError(w, http.StatusBadRequest, fmt.Sprintf("строка %d: для миграции укажите реквизиты утверждения и корректные даты", rowNumber))
				return
			}
			now := time.Now()
			today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
			if effectiveDate.After(today) ||
				(status == "Действует" && !reviewDate.After(today)) ||
				(status == "На пересмотре" && reviewDate.After(today)) {
				writeError(w, http.StatusBadRequest, fmt.Sprintf("строка %d: статус и даты введения/пересмотра не согласованы", rowNumber))
				return
			}
		}
		if len([]rune(approvalNumber)) > 100 {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("строка %d: номер утверждения слишком длинный", rowNumber))
			return
		}
		if access == "" {
			access = "Общего доступа"
		}
		if access != "Общего доступа" && access != "Для служебного пользования" && access != "Конфиденциально" {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("строка %d: неизвестный гриф доступа", rowNumber))
			return
		}
		var documentID int64
		err = tx.QueryRowContext(r.Context(), `
			INSERT INTO dbo.documents (reg_number,title,type_id,department_id,version,status,
				access_level,summary,keywords,developer,approval_number,approval_date,approved_at,effective_at,review_at)
			OUTPUT INSERTED.id
			VALUES (@number,@title,@type,@department,@version,@status,@access,@summary,@keywords,@developer,
				@approvalNumber,@approvalDate,@approvalDate,@effectiveDate,@reviewDate)`,
			sql.Named("number", number), sql.Named("title", title), sql.Named("type", typeID),
			sql.Named("department", departmentID), sql.Named("version", version), sql.Named("status", status),
			sql.Named("access", access), sql.Named("summary", summary), sql.Named("keywords", keywords),
			sql.Named("developer", developer), sql.Named("approvalNumber", approvalNumber),
			sql.Named("approvalDate", nullableTime(approvalDate)), sql.Named("effectiveDate", nullableTime(effectiveDate)),
			sql.Named("reviewDate", nullableTime(reviewDate))).Scan(&documentID)
		if err != nil {
			log.Printf("document import row %d insert failed: %v", rowNumber, err)
			writeError(w, http.StatusConflict, fmt.Sprintf("строка %d: не удалось импортировать документ; проверьте дубликат номера", rowNumber))
			return
		}
		if _, err := tx.ExecContext(r.Context(), `
			INSERT INTO dbo.document_versions (document_id,version,status,changed_by,
				approval_number,approval_date,effective_at,review_at)
			VALUES (@id,@version,@status,@actor,@approvalNumber,@approvalDate,@effectiveDate,@reviewDate)`,
			sql.Named("id", documentID), sql.Named("version", version),
			sql.Named("status", status), sql.Named("actor", identity(r.Context())),
			sql.Named("approvalNumber", approvalNumber), sql.Named("approvalDate", nullableTime(approvalDate)),
			sql.Named("effectiveDate", nullableTime(effectiveDate)), sql.Named("reviewDate", nullableTime(reviewDate))); err != nil {
			log.Printf("document import history row %d failed: %v", rowNumber, err)
			writeError(w, http.StatusInternalServerError, "не удалось сохранить историю импортированного документа")
			return
		}
		imported++
	}
	if err := insertAudit(r.Context(), tx, identity(r.Context()), "Пакетный импорт документов",
		"import", int64(imported), clientIP(r)); err != nil {
		log.Printf("document import audit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось записать действие импорта в аудит")
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("document import commit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось завершить импорт")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int{"imported": imported})
}

func (s *server) downloadDocumentTemplate(w http.ResponseWriter, r *http.Request) {
	typeID, err := strconv.ParseInt(r.PathValue("typeID"), 10, 64)
	if err != nil || typeID < 1 {
		writeError(w, http.StatusBadRequest, "некорректный вид документа")
		return
	}
	var typeName, typeCode string
	if err := s.db.QueryRowContext(r.Context(), `
		SELECT name, code FROM dbo.document_types WHERE id=@id AND is_active=1`,
		sql.Named("id", typeID)).Scan(&typeName, &typeCode); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "вид документа не найден")
			return
		}
		log.Printf("document template type lookup failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить шаблон")
		return
	}
	data, err := buildDocumentTemplate(typeName, typeCode)
	if err != nil {
		log.Printf("document template generation failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сформировать шаблон")
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": typeCode + "-template.docx"}))
	_, _ = w.Write(data)
}

func buildDocumentTemplate(typeName, typeCode string) ([]byte, error) {
	var output bytes.Buffer
	writer := zip.NewWriter(&output)
	files := map[string]string{
		"[Content_Types].xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`,
		"_rels/.rels":         `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`,
	}
	headings := []string{
		"Цель", "Область применения", "Термины и сокращения", "Основные положения",
		"Ответственность", "Контроль", "Заключительные положения", "Лист изменений",
	}
	var document strings.Builder
	document.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`)
	document.WriteString(wordParagraph(typeCode+" — "+typeName, "Title"))
	document.WriteString(wordParagraph("Наименование документа", "Subtitle"))
	document.WriteString(wordParagraph("Регистрационный номер: ____________________", ""))
	document.WriteString(wordParagraph("Владелец: ____________________", ""))
	document.WriteString(wordParagraph("Версия: 1.0", ""))
	for _, heading := range headings {
		document.WriteString(wordParagraph(heading, "Heading1"))
		document.WriteString(wordParagraph("", ""))
	}
	document.WriteString(`<w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1134" w:right="1134" w:bottom="1134" w:left="1701" w:header="708" w:footer="708" w:gutter="0"/></w:sectPr></w:body></w:document>`)
	files["word/document.xml"] = document.String()
	for path, content := range files {
		part, err := writer.Create(path)
		if err != nil {
			return nil, err
		}
		if _, err := io.WriteString(part, content); err != nil {
			return nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func wordParagraph(text, style string) string {
	var escaped bytes.Buffer
	if err := xml.EscapeText(&escaped, []byte(text)); err != nil {
		return ""
	}
	styleXML := ""
	if style != "" {
		var escapedStyle bytes.Buffer
		_ = xml.EscapeText(&escapedStyle, []byte(style))
		styleXML = `<w:pPr><w:pStyle w:val="` + escapedStyle.String() + `"/></w:pPr>`
	}
	return `<w:p>` + styleXML + `<w:r><w:t xml:space="preserve">` + escaped.String() + `</w:t></w:r></w:p>`
}

func insertAudit(ctx context.Context, exec interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, actor, action, objectType string, objectID int64, ip string) error {
	_, err := exec.ExecContext(ctx, `
		INSERT INTO dbo.audit_log (actor, action, object_type, object_id, ip_address)
		VALUES (@actor, @action, @type, @id, @ip)`,
		sql.Named("actor", actor), sql.Named("action", action),
		sql.Named("type", objectType), sql.Named("id", nullableID(objectID)),
		sql.Named("ip", ip))
	return err
}

func enqueueNotification(ctx context.Context, exec interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, recipient, subject, body, objectType string, objectID int64, dedupe string) error {
	if recipient == "" {
		return nil
	}
	_, err := exec.ExecContext(ctx, `
		IF NOT EXISTS (SELECT 1 FROM dbo.notifications WITH (UPDLOCK, HOLDLOCK) WHERE dedupe_key=@dedupe)
		BEGIN
			INSERT INTO dbo.notifications (recipient, subject, body, object_type, object_id, dedupe_key)
			VALUES (@recipient, @subject, @body, @type, @object, @dedupe);
			IF @recipient LIKE N'%_@_%._%'
				INSERT INTO dbo.email_outbox (recipient, subject, body, dedupe_key)
				VALUES (@recipient, @subject, @body, @mailDedupe);
		END`,
		sql.Named("recipient", recipient), sql.Named("subject", subject),
		sql.Named("body", body), sql.Named("type", objectType),
		sql.Named("object", nullableID(objectID)), sql.Named("dedupe", dedupe),
		sql.Named("mailDedupe", mailDedupeKey(dedupe)))
	return err
}

func mailDedupeKey(dedupe string) string {
	sum := sha256.Sum256([]byte(dedupe))
	return "mail:" + hex.EncodeToString(sum[:])
}

func assignCurrentAcknowledgements(ctx context.Context, tx *sql.Tx, documentID int64) error {
	var version, status string
	var effectiveDate sql.NullTime
	err := tx.QueryRowContext(ctx, `
		SELECT version, status, effective_at FROM dbo.documents WITH (UPDLOCK, ROWLOCK)
		WHERE id=@id`, sql.Named("id", documentID)).Scan(&version, &status, &effectiveDate)
	if err != nil {
		return fmt.Errorf("load document acknowledgement scope: %w", err)
	}
	if status != "Действует" {
		return nil
	}
	if !effectiveDate.Valid {
		return errors.New("active document has no effective date")
	}
	if err := activateVersion(ctx, tx, documentID, version, effectiveDate.Time); err != nil {
		return fmt.Errorf("assign acknowledgements for active version %s: %w", version, err)
	}
	return nil
}

func enqueueRoleNotification(ctx context.Context, tx *sql.Tx, role, subject, body, objectType string, objectID int64, dedupe string) error {
	rows, err := tx.QueryContext(ctx, `
		SELECT er.employee_login FROM dbo.employee_roles er
		INNER JOIN dbo.employees e ON e.login=er.employee_login AND e.is_active=1
		WHERE er.role_name=@role ORDER BY er.employee_login`,
		sql.Named("role", role))
	if err != nil {
		return fmt.Errorf("query notification recipients for %s: %w", role, err)
	}
	recipients := make([]string, 0)
	for rows.Next() {
		var recipient string
		if err := rows.Scan(&recipient); err != nil {
			rows.Close()
			return fmt.Errorf("read notification recipient for %s: %w", role, err)
		}
		recipients = append(recipients, recipient)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("iterate notification recipients for %s: %w", role, err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close notification recipients for %s: %w", role, err)
	}
	for _, recipient := range recipients {
		if err := enqueueNotification(ctx, tx, recipient, subject, body, objectType, objectID,
			dedupe+":"+recipient); err != nil {
			return fmt.Errorf("queue notification for %s: %w", recipient, err)
		}
	}
	return nil
}

func (s *server) runScheduledTasks(ctx context.Context) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		if err := s.processScheduledTasks(ctx); err != nil {
			log.Printf("scheduled task run failed: %v", err)
		}
		if err := s.deliverEmailBatch(ctx); err != nil {
			log.Printf("email outbox delivery failed: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *server) processScheduledTasks(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `
		UPDATE d SET status=N'Действует'
		FROM dbo.documents d
		WHERE d.status=N'Утверждён' AND d.effective_at <= CAST(GETDATE() AS date);
		UPDATE v SET status=N'Действует'
		FROM dbo.document_versions v JOIN dbo.documents d ON d.id=v.document_id AND d.version=v.version
		WHERE d.status=N'Действует' AND v.status=N'Утверждён' AND d.effective_at <= CAST(GETDATE() AS date)`); err != nil {
		return fmt.Errorf("activate approved documents: %w", err)
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT d.id, d.version, d.effective_at FROM dbo.documents d
		WHERE d.status=N'Действует' AND d.effective_at IS NOT NULL
			AND EXISTS (SELECT 1 FROM dbo.document_versions v
				WHERE v.document_id=d.id AND v.version=d.version AND v.status=N'Действует')
			AND EXISTS (
				SELECT 1 FROM dbo.employees e
				WHERE e.is_active=1
					AND (EXISTS (SELECT 1 FROM dbo.document_targets t
							WHERE t.document_id=d.id AND t.all_employees=1)
						OR EXISTS (SELECT 1 FROM dbo.document_targets t
							WHERE t.document_id=d.id AND t.employee=e.login)
						OR EXISTS (SELECT 1 FROM dbo.document_targets t
							WHERE t.document_id=d.id AND t.department_id=e.department_id)
						OR EXISTS (SELECT 1 FROM dbo.document_targets t
							WHERE t.document_id=d.id AND t.job_title=e.job_title)
						OR EXISTS (SELECT 1 FROM dbo.required_documents rd
							WHERE rd.document_id=d.id
								AND (rd.department_id IS NULL OR rd.department_id=e.department_id)
								AND (rd.job_title IS NULL OR rd.job_title=e.job_title)))
					AND NOT EXISTS (SELECT 1 FROM dbo.acknowledgements a
						WHERE a.document_id=d.id AND a.version=d.version AND a.employee=e.login))`)
	if err != nil {
		return fmt.Errorf("query newly effective documents: %w", err)
	}
	type activeDocument struct {
		id        int64
		version   string
		effective time.Time
	}
	newlyActive := make([]activeDocument, 0)
	for rows.Next() {
		var d activeDocument
		if err := rows.Scan(&d.id, &d.version, &d.effective); err != nil {
			rows.Close()
			return err
		}
		newlyActive = append(newlyActive, d)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	for _, d := range newlyActive {
		if err := activateVersion(ctx, tx, d.id, d.version, d.effective); err != nil {
			return fmt.Errorf("initialize newly effective document %d: %w", d.id, err)
		}
	}
	rows, err = tx.QueryContext(ctx, `
		SELECT id, developer, reg_number, title,
			DATEDIFF(day, CAST(GETDATE() AS date), review_at) AS days_left
		FROM dbo.documents
		WHERE status IN (N'Действует', N'На пересмотре') AND review_at IS NOT NULL
			AND (DATEDIFF(day, CAST(GETDATE() AS date), review_at) IN (60, 30, 7)
				OR review_at < CAST(GETDATE() AS date))`)
	if err != nil {
		return fmt.Errorf("query review reminders: %w", err)
	}
	type reminder struct {
		id                       int64
		recipient, number, title string
		days                     int
	}
	reminders := make([]reminder, 0)
	for rows.Next() {
		var item reminder
		if err := rows.Scan(&item.id, &item.recipient, &item.number, &item.title, &item.days); err != nil {
			rows.Close()
			return err
		}
		reminders = append(reminders, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	for _, item := range reminders {
		var subject, body string
		if item.days < 0 {
			subject = "Просрочен пересмотр нормативного документа"
			body = fmt.Sprintf("Документ %s «%s» просрочен на %d дней.", item.number, item.title, -item.days)
		} else {
			subject = "Скоро срок пересмотра нормативного документа"
			body = fmt.Sprintf("Для документа %s «%s» срок пересмотра наступит через %d дней.", item.number, item.title, item.days)
		}
		dedupe := fmt.Sprintf("review:%d:%s:%s", item.id, time.Now().Format("2006-01-02"), strconv.Itoa(item.days))
		if err := enqueueNotification(ctx, tx, item.recipient, subject, body, "document", item.id, dedupe); err != nil {
			return fmt.Errorf("queue review reminder: %w", err)
		}
		if item.days < 0 {
			if err := enqueueRoleNotification(ctx, tx, "vnb:compliance-reviewer", subject, body,
				"document", item.id, dedupe+":compliance"); err != nil {
				return fmt.Errorf("queue compliance reminder: %w", err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit scheduled tasks: %w", err)
	}
	return nil
}

func (s *server) deliverEmailBatch(ctx context.Context) error {
	host := os.Getenv("SMTP_HOST")
	if host == "" {
		return nil
	}
	port := env("SMTP_PORT", "587")
	from := os.Getenv("SMTP_FROM")
	fromAddress, err := mail.ParseAddress(from)
	if err != nil {
		return fmt.Errorf("SMTP_FROM must be a valid email address")
	}
	row := s.db.QueryRowContext(ctx, `
		UPDATE TOP (1) dbo.email_outbox WITH (UPDLOCK, READPAST, ROWLOCK)
		SET attempts=attempts+1
		OUTPUT INSERTED.id, INSERTED.recipient, INSERTED.subject, INSERTED.body
		WHERE sent_at IS NULL AND attempts < 10`)
	var id int64
	var recipient, subject, body string
	err = row.Scan(&id, &recipient, &subject, &body)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read email outbox: %w", err)
	}
	toAddress, err := mail.ParseAddress(recipient)
	if err != nil {
		_, updateErr := s.db.ExecContext(ctx, `
			UPDATE dbo.email_outbox SET last_error=@error WHERE id=@id`,
			sql.Named("error", err.Error()), sql.Named("id", id))
		if updateErr != nil {
			return fmt.Errorf("invalid email address: %v; mark failed: %w", err, updateErr)
		}
		return fmt.Errorf("invalid email recipient for outbox item %d", id)
	}
	var auth smtp.Auth
	if username := os.Getenv("SMTP_USER"); username != "" {
		auth = smtp.PlainAuth("", username, os.Getenv("SMTP_PASSWORD"), host)
	}
	message := []byte("From: " + fromAddress.String() + "\r\nTo: " + toAddress.String() + "\r\nSubject: " +
		mime.QEncoding.Encode("UTF-8", subject) + "\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n" + body)
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), 15*time.Second)
	if err != nil {
		return s.recordEmailFailure(ctx, id, fmt.Errorf("connect to SMTP server: %w", err))
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(30 * time.Second)); err != nil {
		return s.recordEmailFailure(ctx, id, fmt.Errorf("set SMTP deadline: %w", err))
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return s.recordEmailFailure(ctx, id, fmt.Errorf("initialize SMTP client: %w", err))
	}
	defer client.Close()
	if supported, _ := client.Extension("STARTTLS"); !supported {
		return s.recordEmailFailure(ctx, id, errors.New("SMTP server does not advertise required STARTTLS"))
	}
	if err := client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
		return s.recordEmailFailure(ctx, id, fmt.Errorf("start SMTP TLS: %w", err))
	}
	if auth != nil {
		if err := client.Auth(auth); err != nil {
			return s.recordEmailFailure(ctx, id, fmt.Errorf("authenticate to SMTP server: %w", err))
		}
	}
	if err := client.Mail(fromAddress.Address); err != nil {
		return s.recordEmailFailure(ctx, id, fmt.Errorf("set SMTP sender: %w", err))
	}
	if err := client.Rcpt(toAddress.Address); err != nil {
		return s.recordEmailFailure(ctx, id, fmt.Errorf("set SMTP recipient: %w", err))
	}
	writer, err := client.Data()
	if err != nil {
		return s.recordEmailFailure(ctx, id, fmt.Errorf("start SMTP message: %w", err))
	}
	if _, err := writer.Write(message); err != nil {
		_ = writer.Close()
		return s.recordEmailFailure(ctx, id, fmt.Errorf("write SMTP message: %w", err))
	}
	if err := writer.Close(); err != nil {
		return s.recordEmailFailure(ctx, id, fmt.Errorf("finish SMTP message: %w", err))
	}
	if err := client.Quit(); err != nil {
		return s.recordEmailFailure(ctx, id, fmt.Errorf("close SMTP session: %w", err))
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE dbo.email_outbox SET sent_at=SYSUTCDATETIME(), last_error=NULL WHERE id=@id`,
		sql.Named("id", id)); err != nil {
		return fmt.Errorf("mark email outbox item sent: %w", err)
	}
	return nil
}

func (s *server) recordEmailFailure(ctx context.Context, id int64, cause error) error {
	if _, err := s.db.ExecContext(ctx, `
		UPDATE dbo.email_outbox SET last_error=@error WHERE id=@id`,
		sql.Named("error", cause.Error()), sql.Named("id", id)); err != nil {
		return fmt.Errorf("%v; record email error: %w", cause, err)
	}
	return fmt.Errorf("send email outbox item %d: %w", id, cause)
}

func (s *server) searchDocuments(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" || len([]rune(query)) > 200 {
		writeError(w, http.StatusBadRequest, "укажите поисковый запрос длиной до 200 символов")
		return
	}
	restricted := hasRole(r.Context(), "vnb:restricted", "vnb:administrator", "vnb:auditor")
	rows, err := s.db.QueryContext(r.Context(), `
		SELECT TOP (100) d.id, d.reg_number, d.title, c.version, c.file_id,
			LEFT(c.extracted_text, 500) AS excerpt
		FROM dbo.document_search_content c
		INNER JOIN dbo.documents d ON d.id=c.document_id AND d.version=c.version
		WHERE CONTAINS(c.extracted_text, @query)
			AND (@restricted=1 OR d.access_level=N'Общего доступа')
			AND (d.status=N'Действует' OR @archive=1)
		ORDER BY d.reg_number`,
		sql.Named("query", `"`+strings.ReplaceAll(query, `"`, `""`)+`"`),
		sql.Named("restricted", restricted), sql.Named("archive", r.URL.Query().Get("archive") == "true"))
	if err != nil {
		log.Printf("full-text document search failed: %v", err)
		writeError(w, http.StatusServiceUnavailable, "полнотекстовый поиск не настроен; примените db/fulltext.sql или ищите по реквизитам")
		return
	}
	defer rows.Close()
	type result struct {
		ID      int64  `json:"id"`
		Number  string `json:"number"`
		Title   string `json:"title"`
		Version string `json:"version"`
		FileID  int64  `json:"fileId"`
		Excerpt string `json:"excerpt"`
	}
	results := make([]result, 0)
	for rows.Next() {
		var item result
		if err := rows.Scan(&item.ID, &item.Number, &item.Title, &item.Version, &item.FileID, &item.Excerpt); err != nil {
			log.Printf("full-text search result scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения результатов поиска")
			return
		}
		results = append(results, item)
	}
	if err := rows.Err(); err != nil {
		log.Printf("full-text search iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения результатов поиска")
		return
	}
	writeJSON(w, http.StatusOK, results)
}

func (s *server) dashboardJobs(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.QueryContext(r.Context(), `
		SELECT id, reg_number, title, status, review_at
		FROM dbo.documents WHERE status IN (N'Действует', N'На пересмотре')
			AND review_at <= DATEADD(day,60,CAST(GETDATE() AS date))
		ORDER BY review_at`)
	if err != nil {
		log.Printf("review queue query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить сроки пересмотра")
		return
	}
	defer rows.Close()
	type item struct {
		ID       int64      `json:"id"`
		Number   string     `json:"number"`
		Title    string     `json:"title"`
		Status   string     `json:"status"`
		ReviewAt *time.Time `json:"reviewAt"`
	}
	items := make([]item, 0)
	for rows.Next() {
		var i item
		if err := rows.Scan(&i.ID, &i.Number, &i.Title, &i.Status, &i.ReviewAt); err != nil {
			log.Printf("review queue scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения сроков пересмотра")
			return
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		log.Printf("review queue iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения сроков пересмотра")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *server) versionFilePreview(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	fileID, ok := pathID(w, r, "fileId")
	if !ok {
		return
	}
	var access, status string
	var reviewAt sql.NullTime
	if err := s.db.QueryRowContext(r.Context(), `
		SELECT d.access_level, d.status, d.review_at
		FROM dbo.document_files f JOIN dbo.documents d ON d.id=f.document_id
		WHERE f.id=@file AND f.document_id=@document`,
		sql.Named("file", fileID), sql.Named("document", id)).Scan(&access, &status, &reviewAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "файл не найден")
			return
		}
		log.Printf("preview access query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось проверить доступ к файлу")
		return
	}
	var reviewDate *time.Time
	if reviewAt.Valid {
		reviewDate = &reviewAt.Time
	}
	if !sectionCanAccessDocument(r.Context(), status, reviewDate) {
		writeError(w, http.StatusNotFound, "файл не найден")
		return
	}
	if access != "Общего доступа" && !hasRole(r.Context(), "vnb:restricted", "vnb:administrator", "vnb:auditor") {
		writeError(w, http.StatusNotFound, "файл не найден")
		return
	}
	if _, err := s.db.ExecContext(r.Context(), `
		SELECT TOP (0) extracted_text FROM dbo.document_search_content WHERE file_id=@file`,
		sql.Named("file", fileID)); err != nil {
		log.Printf("document preview query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось получить текст документа")
		return
	}
	var text string
	err := s.db.QueryRowContext(r.Context(), `
		SELECT extracted_text FROM dbo.document_search_content WHERE file_id=@file`,
		sql.Named("file", fileID)).Scan(&text)
	if err != nil {
		log.Printf("document preview query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось получить текст документа")
		return
	}
	if err := insertAudit(r.Context(), s.db, identity(r.Context()), "Просмотр текста документа", "document_file", fileID, clientIP(r)); err != nil {
		log.Printf("document text preview audit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось записать действие в журнал аудита")
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = io.WriteString(w, text)
}

func (s *server) generatePDFReport(w http.ResponseWriter, r *http.Request) {
	if !hasRole(r.Context(), "vnb:auditor", "vnb:administrator", "vnb:compliance-reviewer") {
		writeError(w, http.StatusForbidden, "отчёты доступны уполномоченным пользователям")
		return
	}
	name := r.PathValue("name")
	if name != "register" && name != "reviews" {
		writeError(w, http.StatusNotFound, "неизвестный тип PDF-отчёта")
		return
	}
	query := `SELECT TOP (1000) d.reg_number, d.title, d.status, d.version
		FROM dbo.documents d ORDER BY d.reg_number`
	if name == "reviews" {
		query = `SELECT TOP (1000) d.reg_number, d.title, d.status, CONVERT(nvarchar(10),d.review_at,23)
			FROM dbo.documents d WHERE d.review_at IS NOT NULL ORDER BY d.review_at`
	}
	rows, err := s.db.QueryContext(r.Context(), query)
	if err != nil {
		log.Printf("PDF report query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сформировать PDF-отчёт")
		return
	}
	defer rows.Close()
	fontPath := os.Getenv("PDF_FONT_PATH")
	if fontPath == "" {
		for _, candidate := range []string{
			`C:\Windows\Fonts\arial.ttf`, "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
		} {
			if _, err := os.Stat(candidate); err == nil {
				fontPath = candidate
				break
			}
		}
	}
	if fontPath == "" {
		writeError(w, http.StatusServiceUnavailable, "задайте PDF_FONT_PATH на путь к шрифту Arial или DejaVu Sans")
		return
	}
	pdfFile := gofpdf.New("L", "mm", "A4", "")
	pdfFile.AddUTF8Font("unicode", "", fontPath)
	pdfFile.AddPage()
	pdfFile.SetFont("unicode", "", 14)
	pdfFile.CellFormat(0, 10, "DS - VNB: "+name, "", 1, "L", false, 0, "")
	pdfFile.SetFont("unicode", "", 9)
	widths := []float64{38, 155, 48, 30}
	for rows.Next() {
		var cells [4]string
		values := []any{&cells[0], &cells[1], &cells[2], &cells[3]}
		if err := rows.Scan(values...); err != nil {
			log.Printf("PDF report row scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "ошибка чтения PDF-отчёта")
			return
		}
		for i, cell := range cells {
			pdfFile.CellFormat(widths[i], 7, cell, "1", 0, "L", false, 0, "")
		}
		pdfFile.Ln(-1)
	}
	if err := rows.Err(); err != nil {
		log.Printf("PDF report iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "ошибка чтения PDF-отчёта")
		return
	}
	var output bytes.Buffer
	if err := pdfFile.Output(&output); err != nil {
		log.Printf("PDF report generation failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сформировать PDF-отчёт")
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name + ".pdf"}))
	_, _ = w.Write(output.Bytes())
}

func auditRequestMiddleware(db *sql.DB, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet ||
			!strings.HasPrefix(r.URL.Path, "/api/documents") ||
			strings.Contains(r.URL.Path, "/files/") {
			next.ServeHTTP(w, r)
			return
		}
		recorder := httptest.NewRecorder()
		next.ServeHTTP(recorder, r)
		if recorder.Code < http.StatusBadRequest {
			objectID := int64(0)
			segments := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
			if len(segments) >= 3 && segments[2] != "" {
				objectID, _ = strconv.ParseInt(segments[2], 10, 64)
			}
			action := "Поиск в реестре"
			if objectID > 0 {
				action = "Просмотр карточки документа"
			}
			if err := insertAudit(r.Context(), db, identity(r.Context()),
				action, "document", objectID, clientIP(r)); err != nil {
				log.Printf("document access audit failed: %v", err)
				writeError(w, http.StatusInternalServerError, "не удалось записать действие в журнал аудита")
				return
			}
		}
		for key, values := range recorder.Header() {
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}
		w.WriteHeader(recorder.Code)
		if _, err := recorder.Body.WriteTo(w); err != nil {
			log.Printf("audited response write failed: %v", err)
		}
	})
}

func storagePath(root, key string) (string, error) {
	if key == "" || filepath.IsAbs(key) || strings.ContainsAny(key, "\\/") {
		return "", errors.New("storage key is not a flat filename")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	path := filepath.Join(root, key)
	relative, err := filepath.Rel(root, path)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", errors.New("storage path escapes root")
	}
	return path, nil
}

func pathID(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "некорректный идентификатор")
		return 0, false
	}
	return id, true
}

func identity(ctx context.Context) string {
	value, _ := ctx.Value(identityKey{}).(string)
	return value
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func nullableTime(value *time.Time) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableID(value int64) any {
	if value == 0 {
		return nil
	}
	return value
}

func uniqueStrings(values []string) []string {
	if len(values) < 2 {
		return values
	}
	result := values[:1]
	for _, value := range values[1:] {
		if value != result[len(result)-1] {
			result = append(result, value)
		}
	}
	return result
}

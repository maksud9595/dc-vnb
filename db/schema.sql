SET ANSI_NULLS ON;
SET QUOTED_IDENTIFIER ON;
SET ANSI_PADDING ON;
SET ANSI_WARNINGS ON;
SET ARITHABORT ON;
SET CONCAT_NULL_YIELDS_NULL ON;
SET NUMERIC_ROUNDABORT OFF;
GO

IF DB_ID(N'DS_VNB') IS NULL
BEGIN
    CREATE DATABASE DS_VNB;
END;
GO

USE DS_VNB;
GO

IF OBJECT_ID(N'dbo.document_types', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.document_types (
        id BIGINT IDENTITY(1,1) NOT NULL CONSTRAINT PK_document_types PRIMARY KEY,
        name NVARCHAR(100) NOT NULL,
        code NVARCHAR(10) NOT NULL,
        sort_order INT NOT NULL CONSTRAINT DF_document_types_sort_order DEFAULT (0),
        is_active BIT NOT NULL CONSTRAINT DF_document_types_is_active DEFAULT (1),
        CONSTRAINT UQ_document_types_name UNIQUE (name),
        CONSTRAINT UQ_document_types_code UNIQUE (code)
    );
END;
GO

IF OBJECT_ID(N'dbo.departments', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.departments (
        id BIGINT IDENTITY(1,1) NOT NULL CONSTRAINT PK_departments PRIMARY KEY,
        name NVARCHAR(200) NOT NULL,
        code NVARCHAR(20) NOT NULL,
        CONSTRAINT UQ_departments_name UNIQUE (name),
        CONSTRAINT UQ_departments_code UNIQUE (code)
    );
END;
GO

IF OBJECT_ID(N'dbo.documents', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.documents (
        id BIGINT IDENTITY(1,1) NOT NULL CONSTRAINT PK_documents PRIMARY KEY,
        reg_number NVARCHAR(50) NOT NULL,
        title NVARCHAR(500) NOT NULL,
        type_id BIGINT NOT NULL,
        department_id BIGINT NOT NULL,
        version NVARCHAR(20) NOT NULL CONSTRAINT DF_documents_version DEFAULT (N'0.1'),
        status NVARCHAR(40) NOT NULL CONSTRAINT DF_documents_status DEFAULT (N'Черновик'),
        access_level NVARCHAR(50) NOT NULL CONSTRAINT DF_documents_access_level DEFAULT (N'Общего доступа'),
        approved_at DATE NULL,
        effective_at DATE NULL,
        review_at DATE NULL,
        summary NVARCHAR(MAX) NOT NULL CONSTRAINT DF_documents_summary DEFAULT (N''),
        keywords NVARCHAR(1000) NOT NULL CONSTRAINT DF_documents_keywords DEFAULT (N''),
        approval_body NVARCHAR(500) NOT NULL CONSTRAINT DF_documents_approval_body DEFAULT (N''),
        developer NVARCHAR(200) NOT NULL CONSTRAINT DF_documents_developer DEFAULT (N''),
        created_at DATETIME2(0) NOT NULL CONSTRAINT DF_documents_created_at DEFAULT (SYSUTCDATETIME()),
        CONSTRAINT UQ_documents_reg_number UNIQUE (reg_number),
        CONSTRAINT FK_documents_type FOREIGN KEY (type_id) REFERENCES dbo.document_types(id),
        CONSTRAINT FK_documents_department FOREIGN KEY (department_id) REFERENCES dbo.departments(id),
        CONSTRAINT CK_documents_status CHECK (status IN
            (N'Черновик', N'На согласовании', N'На доработке', N'Согласован', N'Утверждён',
             N'Действует', N'На пересмотре', N'Приостановлен', N'Утратил силу')),
        CONSTRAINT CK_documents_access_level CHECK (access_level IN
            (N'Общего доступа', N'Для служебного пользования', N'Конфиденциально'))
    );
    CREATE INDEX IX_documents_status_type ON dbo.documents(status, type_id);
    CREATE INDEX IX_documents_review_at ON dbo.documents(review_at) INCLUDE (reg_number, title, department_id);
END;
GO

IF OBJECT_ID(N'dbo.document_versions', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.document_versions (
        id BIGINT IDENTITY(1,1) NOT NULL CONSTRAINT PK_document_versions PRIMARY KEY,
        document_id BIGINT NOT NULL,
        version NVARCHAR(20) NOT NULL,
        status NVARCHAR(40) NOT NULL,
        file_name NVARCHAR(260) NULL,
        file_sha256 CHAR(64) NULL,
        approval_number NVARCHAR(100) NOT NULL CONSTRAINT DF_document_versions_approval_number DEFAULT (N''),
        approval_date DATE NULL,
        effective_at DATE NULL,
        review_at DATE NULL,
        changed_by NVARCHAR(200) NOT NULL,
        created_at DATETIME2(0) NOT NULL CONSTRAINT DF_document_versions_created_at DEFAULT (SYSUTCDATETIME()),
        CONSTRAINT FK_document_versions_document FOREIGN KEY (document_id) REFERENCES dbo.documents(id),
        CONSTRAINT UQ_document_versions_document_version UNIQUE (document_id, version)
    );
END;
GO

IF COL_LENGTH(N'dbo.document_versions', N'approval_number') IS NULL
    ALTER TABLE dbo.document_versions ADD approval_number NVARCHAR(100) NOT NULL
        CONSTRAINT DF_document_versions_approval_number_migration DEFAULT (N'');
IF COL_LENGTH(N'dbo.document_versions', N'approval_date') IS NULL
    ALTER TABLE dbo.document_versions ADD approval_date DATE NULL;
IF COL_LENGTH(N'dbo.document_versions', N'effective_at') IS NULL
    ALTER TABLE dbo.document_versions ADD effective_at DATE NULL;
IF COL_LENGTH(N'dbo.document_versions', N'review_at') IS NULL
    ALTER TABLE dbo.document_versions ADD review_at DATE NULL;
GO

IF OBJECT_ID(N'dbo.acknowledgements', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.acknowledgements (
        id BIGINT IDENTITY(1,1) NOT NULL CONSTRAINT PK_acknowledgements PRIMARY KEY,
        document_id BIGINT NOT NULL,
        employee NVARCHAR(200) NOT NULL,
        version NVARCHAR(20) NOT NULL CONSTRAINT DF_acknowledgements_version DEFAULT (N'1.0'),
        acknowledged_at DATETIME2(0) NULL,
        due_at DATE NULL,
        CONSTRAINT FK_acknowledgements_document FOREIGN KEY (document_id) REFERENCES dbo.documents(id),
        CONSTRAINT UQ_acknowledgements_document_employee_version UNIQUE (document_id, employee, version)
    );
END;
GO

IF COL_LENGTH(N'dbo.acknowledgements', N'version') IS NULL
BEGIN
    ALTER TABLE dbo.acknowledgements ADD version NVARCHAR(20) NOT NULL
        CONSTRAINT DF_acknowledgements_version_migration DEFAULT (N'1.0');
    IF EXISTS (SELECT 1 FROM sys.key_constraints
        WHERE name = N'UQ_acknowledgements_document_employee' AND parent_object_id = OBJECT_ID(N'dbo.acknowledgements'))
        ALTER TABLE dbo.acknowledgements DROP CONSTRAINT UQ_acknowledgements_document_employee;
    ALTER TABLE dbo.acknowledgements ADD CONSTRAINT UQ_acknowledgements_document_employee_version
        UNIQUE (document_id, employee, version);
END;
GO

IF OBJECT_ID(N'dbo.audit_log', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.audit_log (
        id BIGINT IDENTITY(1,1) NOT NULL CONSTRAINT PK_audit_log PRIMARY KEY,
        actor NVARCHAR(200) NOT NULL,
        action NVARCHAR(200) NOT NULL,
        object_type NVARCHAR(100) NOT NULL,
        object_id BIGINT NULL,
        ip_address NVARCHAR(45) NULL,
        created_at DATETIME2(0) NOT NULL CONSTRAINT DF_audit_log_created_at DEFAULT (SYSUTCDATETIME())
    );
    CREATE INDEX IX_audit_log_created_at ON dbo.audit_log(created_at);
END;
GO

IF COL_LENGTH(N'dbo.documents', N'approval_number') IS NULL
    ALTER TABLE dbo.documents ADD approval_number NVARCHAR(100) NOT NULL
        CONSTRAINT DF_documents_approval_number DEFAULT (N'');
IF COL_LENGTH(N'dbo.documents', N'approval_date') IS NULL
    ALTER TABLE dbo.documents ADD approval_date DATE NULL;
IF COL_LENGTH(N'dbo.documents', N'review_interval_months') IS NULL
    ALTER TABLE dbo.documents ADD review_interval_months INT NOT NULL
        CONSTRAINT DF_documents_review_interval DEFAULT (12);
IF COL_LENGTH(N'dbo.documents', N'replaced_by_id') IS NULL
    ALTER TABLE dbo.documents ADD replaced_by_id BIGINT NULL;
IF NOT EXISTS (SELECT 1 FROM sys.foreign_keys WHERE name = N'FK_documents_replaced_by')
    ALTER TABLE dbo.documents ADD CONSTRAINT FK_documents_replaced_by
        FOREIGN KEY (replaced_by_id) REFERENCES dbo.documents(id);
GO

IF OBJECT_ID(N'dbo.document_files', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.document_files (
        id BIGINT IDENTITY(1,1) NOT NULL CONSTRAINT PK_document_files PRIMARY KEY,
        document_id BIGINT NOT NULL,
        version NVARCHAR(20) NOT NULL,
        file_name NVARCHAR(260) NOT NULL,
        storage_key NVARCHAR(500) NOT NULL,
        mime_type NVARCHAR(100) NOT NULL,
        file_size BIGINT NOT NULL,
        file_sha256 CHAR(64) NOT NULL,
        category NVARCHAR(40) NOT NULL CONSTRAINT DF_document_files_category DEFAULT (N'Основной документ'),
        language NVARCHAR(10) NOT NULL CONSTRAINT DF_document_files_language DEFAULT (N'ru'),
        uploaded_by NVARCHAR(200) NOT NULL,
        created_at DATETIME2(0) NOT NULL CONSTRAINT DF_document_files_created_at DEFAULT (SYSUTCDATETIME()),
        CONSTRAINT FK_document_files_document FOREIGN KEY (document_id) REFERENCES dbo.documents(id),
        CONSTRAINT UQ_document_files_storage_key UNIQUE (storage_key),
        CONSTRAINT CK_document_files_size CHECK (file_size > 0),
        CONSTRAINT CK_document_files_category CHECK (category IN
            (N'Основной документ', N'Приложение', N'Лист изменений', N'Выписка из решения'))
    );
    CREATE INDEX IX_document_files_document_version ON dbo.document_files(document_id, version);
END;
GO

IF OBJECT_ID(N'dbo.approval_routes', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.approval_routes (
        id BIGINT IDENTITY(1,1) NOT NULL CONSTRAINT PK_approval_routes PRIMARY KEY,
        document_type_id BIGINT NOT NULL,
        name NVARCHAR(200) NOT NULL,
        is_active BIT NOT NULL CONSTRAINT DF_approval_routes_is_active DEFAULT (1),
        created_at DATETIME2(0) NOT NULL CONSTRAINT DF_approval_routes_created_at DEFAULT (SYSUTCDATETIME()),
        CONSTRAINT FK_approval_routes_type FOREIGN KEY (document_type_id) REFERENCES dbo.document_types(id),
        CONSTRAINT UQ_approval_routes_type_name UNIQUE (document_type_id, name)
    );
END;
GO

IF OBJECT_ID(N'dbo.approval_route_steps', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.approval_route_steps (
        id BIGINT IDENTITY(1,1) NOT NULL CONSTRAINT PK_approval_route_steps PRIMARY KEY,
        route_id BIGINT NOT NULL,
        step_order INT NOT NULL,
        approver_login NVARCHAR(200) NULL,
        approver_role NVARCHAR(100) NULL,
        required BIT NOT NULL CONSTRAINT DF_approval_route_steps_required DEFAULT (1),
        CONSTRAINT FK_approval_route_steps_route FOREIGN KEY (route_id) REFERENCES dbo.approval_routes(id),
        CONSTRAINT CK_approval_route_steps_assignee CHECK (approver_login IS NOT NULL OR approver_role IS NOT NULL),
        CONSTRAINT UQ_approval_route_steps UNIQUE (route_id, step_order, approver_login, approver_role)
    );
END;
GO

IF OBJECT_ID(N'dbo.document_approvals', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.document_approvals (
        id BIGINT IDENTITY(1,1) NOT NULL CONSTRAINT PK_document_approvals PRIMARY KEY,
        document_id BIGINT NOT NULL,
        version NVARCHAR(20) NOT NULL,
        step_order INT NOT NULL,
        approver_login NVARCHAR(200) NULL,
        approver_role NVARCHAR(100) NULL,
        required BIT NOT NULL CONSTRAINT DF_document_approvals_required DEFAULT (1),
        status NVARCHAR(30) NOT NULL CONSTRAINT DF_document_approvals_status DEFAULT (N'Ожидает'),
        comment NVARCHAR(2000) NOT NULL CONSTRAINT DF_document_approvals_comment DEFAULT (N''),
        due_at DATE NULL,
        decided_at DATETIME2(0) NULL,
        created_at DATETIME2(0) NOT NULL CONSTRAINT DF_document_approvals_created_at DEFAULT (SYSUTCDATETIME()),
        CONSTRAINT FK_document_approvals_document FOREIGN KEY (document_id) REFERENCES dbo.documents(id),
        CONSTRAINT CK_document_approvals_status CHECK (status IN
            (N'Ожидает', N'Согласовано', N'Замечания', N'Отклонено')),
        CONSTRAINT UQ_document_approvals_assignee UNIQUE
            (document_id, version, step_order, approver_login, approver_role)
    );
    CREATE INDEX IX_document_approvals_inbox ON dbo.document_approvals(approver_login, status, due_at);
END;
GO

IF OBJECT_ID(N'dbo.document_approval_history', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.document_approval_history (
        id BIGINT IDENTITY(1,1) NOT NULL CONSTRAINT PK_document_approval_history PRIMARY KEY,
        document_id BIGINT NOT NULL,
        version NVARCHAR(20) NOT NULL,
        iteration INT NOT NULL,
        step_order INT NOT NULL,
        approver_login NVARCHAR(200) NULL,
        approver_role NVARCHAR(100) NULL,
        status NVARCHAR(30) NOT NULL,
        comment NVARCHAR(2000) NOT NULL,
        due_at DATE NULL,
        decided_at DATETIME2(0) NULL,
        archived_at DATETIME2(0) NOT NULL CONSTRAINT DF_document_approval_history_archived DEFAULT (SYSUTCDATETIME()),
        CONSTRAINT FK_document_approval_history_document FOREIGN KEY (document_id) REFERENCES dbo.documents(id)
    );
    CREATE INDEX IX_document_approval_history_document ON dbo.document_approval_history(document_id, version, iteration);
END;
GO

IF OBJECT_ID(N'dbo.document_relations', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.document_relations (
        id BIGINT IDENTITY(1,1) NOT NULL CONSTRAINT PK_document_relations PRIMARY KEY,
        source_document_id BIGINT NOT NULL,
        target_document_id BIGINT NOT NULL,
        relation_type NVARCHAR(30) NOT NULL,
        created_by NVARCHAR(200) NOT NULL,
        created_at DATETIME2(0) NOT NULL CONSTRAINT DF_document_relations_created_at DEFAULT (SYSUTCDATETIME()),
        CONSTRAINT FK_document_relations_source FOREIGN KEY (source_document_id) REFERENCES dbo.documents(id),
        CONSTRAINT FK_document_relations_target FOREIGN KEY (target_document_id) REFERENCES dbo.documents(id),
        CONSTRAINT CK_document_relations_type CHECK (relation_type IN
            (N'Отменяет', N'Заменяет', N'Изменяет', N'Ссылается на', N'Детализирует')),
        CONSTRAINT CK_document_relations_distinct CHECK (source_document_id <> target_document_id),
        CONSTRAINT UQ_document_relations UNIQUE (source_document_id, target_document_id, relation_type)
    );
END;
GO

IF OBJECT_ID(N'dbo.regulatory_acts', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.regulatory_acts (
        id BIGINT IDENTITY(1,1) NOT NULL CONSTRAINT PK_regulatory_acts PRIMARY KEY,
        title NVARCHAR(500) NOT NULL,
        act_number NVARCHAR(100) NOT NULL CONSTRAINT DF_regulatory_acts_number DEFAULT (N''),
        act_date DATE NULL,
        current_version NVARCHAR(100) NOT NULL CONSTRAINT DF_regulatory_acts_version DEFAULT (N''),
        official_url NVARCHAR(2000) NOT NULL CONSTRAINT DF_regulatory_acts_url DEFAULT (N''),
        status NVARCHAR(30) NOT NULL CONSTRAINT DF_regulatory_acts_status DEFAULT (N'Действует'),
        changed_at DATETIME2(0) NULL,
        created_by NVARCHAR(200) NOT NULL,
        created_at DATETIME2(0) NOT NULL CONSTRAINT DF_regulatory_acts_created_at DEFAULT (SYSUTCDATETIME()),
        CONSTRAINT CK_regulatory_acts_status CHECK (status IN (N'Действует', N'Изменён', N'Отменён'))
    );
END;
GO

IF OBJECT_ID(N'dbo.document_regulations', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.document_regulations (
        id BIGINT IDENTITY(1,1) NOT NULL CONSTRAINT PK_document_regulations PRIMARY KEY,
        document_id BIGINT NOT NULL,
        regulatory_act_id BIGINT NOT NULL,
        clause_reference NVARCHAR(200) NOT NULL CONSTRAINT DF_document_regulations_clause DEFAULT (N''),
        CONSTRAINT FK_document_regulations_document FOREIGN KEY (document_id) REFERENCES dbo.documents(id),
        CONSTRAINT FK_document_regulations_act FOREIGN KEY (regulatory_act_id) REFERENCES dbo.regulatory_acts(id),
        CONSTRAINT UQ_document_regulations UNIQUE (document_id, regulatory_act_id, clause_reference)
    );
END;
GO

IF OBJECT_ID(N'dbo.document_targets', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.document_targets (
        id BIGINT IDENTITY(1,1) NOT NULL CONSTRAINT PK_document_targets PRIMARY KEY,
        document_id BIGINT NOT NULL,
        employee NVARCHAR(200) NULL,
        department_id BIGINT NULL,
        job_title NVARCHAR(200) NULL,
        all_employees BIT NOT NULL CONSTRAINT DF_document_targets_all DEFAULT (0),
        CONSTRAINT FK_document_targets_document FOREIGN KEY (document_id) REFERENCES dbo.documents(id),
        CONSTRAINT FK_document_targets_department FOREIGN KEY (department_id) REFERENCES dbo.departments(id),
        CONSTRAINT CK_document_targets_scope CHECK
            (employee IS NOT NULL OR department_id IS NOT NULL OR job_title IS NOT NULL OR all_employees = 1),
        CONSTRAINT UQ_document_targets UNIQUE (document_id, employee, department_id, job_title)
    );
END;
GO

IF COL_LENGTH(N'dbo.document_targets', N'all_employees') IS NULL
    ALTER TABLE dbo.document_targets ADD all_employees BIT NOT NULL
        CONSTRAINT DF_document_targets_all_migration DEFAULT (0);
IF EXISTS (SELECT 1 FROM sys.check_constraints WHERE name = N'CK_document_targets_scope'
    AND parent_object_id = OBJECT_ID(N'dbo.document_targets'))
    ALTER TABLE dbo.document_targets DROP CONSTRAINT CK_document_targets_scope;
ALTER TABLE dbo.document_targets ADD CONSTRAINT CK_document_targets_scope
    CHECK (employee IS NOT NULL OR department_id IS NOT NULL OR job_title IS NOT NULL OR all_employees = 1);
GO

IF OBJECT_ID(N'dbo.employees', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.employees (
        id BIGINT IDENTITY(1,1) NOT NULL CONSTRAINT PK_employees PRIMARY KEY,
        login NVARCHAR(200) NOT NULL,
        display_name NVARCHAR(200) NOT NULL,
        email NVARCHAR(320) NOT NULL CONSTRAINT DF_employees_email DEFAULT (N''),
        department_id BIGINT NULL,
        job_title NVARCHAR(200) NOT NULL CONSTRAINT DF_employees_job_title DEFAULT (N''),
        is_active BIT NOT NULL CONSTRAINT DF_employees_active DEFAULT (1),
        password_hash NVARCHAR(255) NULL,
        synced_at DATETIME2(0) NOT NULL CONSTRAINT DF_employees_synced_at DEFAULT (SYSUTCDATETIME()),
        last_login_at DATETIME2(0) NULL,
        CONSTRAINT UQ_employees_login UNIQUE (login),
        CONSTRAINT FK_employees_department FOREIGN KEY (department_id) REFERENCES dbo.departments(id)
    );
    CREATE INDEX IX_employees_scope ON dbo.employees(department_id, job_title, is_active);
END;
GO

IF COL_LENGTH(N'dbo.employees', N'password_hash') IS NULL
    ALTER TABLE dbo.employees ADD password_hash NVARCHAR(255) NULL;
GO

IF COL_LENGTH(N'dbo.employees', N'last_login_at') IS NULL
    ALTER TABLE dbo.employees ADD last_login_at DATETIME2(0) NULL;
GO

IF OBJECT_ID(N'dbo.employee_roles', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.employee_roles (
        employee_login NVARCHAR(200) NOT NULL,
        role_name NVARCHAR(100) NOT NULL,
        assigned_by NVARCHAR(200) NOT NULL,
        assigned_at DATETIME2(0) NOT NULL CONSTRAINT DF_employee_roles_assigned_at DEFAULT (SYSUTCDATETIME()),
        CONSTRAINT PK_employee_roles PRIMARY KEY (employee_login, role_name),
        CONSTRAINT FK_employee_roles_employee FOREIGN KEY (employee_login) REFERENCES dbo.employees(login),
        CONSTRAINT CK_employee_roles_role CHECK (role_name LIKE N'vnb:%')
    );
    CREATE INDEX IX_employee_roles_role ON dbo.employee_roles(role_name, employee_login);
END;
GO

IF OBJECT_ID(N'dbo.employee_section_settings', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.employee_section_settings (
        employee_login NVARCHAR(200) NOT NULL CONSTRAINT PK_employee_section_settings PRIMARY KEY,
        configured_by NVARCHAR(200) NOT NULL,
        configured_at DATETIME2(0) NOT NULL CONSTRAINT DF_employee_section_settings_configured_at DEFAULT (SYSUTCDATETIME()),
        CONSTRAINT FK_employee_section_settings_employee FOREIGN KEY (employee_login)
            REFERENCES dbo.employees(login) ON DELETE CASCADE
    );
END;
GO

IF OBJECT_ID(N'dbo.employee_section_permissions', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.employee_section_permissions (
        employee_login NVARCHAR(200) NOT NULL,
        section_key NVARCHAR(40) NOT NULL,
        granted_by NVARCHAR(200) NOT NULL,
        granted_at DATETIME2(0) NOT NULL CONSTRAINT DF_employee_section_permissions_granted_at DEFAULT (SYSUTCDATETIME()),
        CONSTRAINT PK_employee_section_permissions PRIMARY KEY (employee_login, section_key),
        CONSTRAINT FK_employee_section_permissions_employee FOREIGN KEY (employee_login)
            REFERENCES dbo.employee_section_settings(employee_login) ON DELETE CASCADE,
        CONSTRAINT CK_employee_section_permissions_section CHECK (section_key IN
            (N'home',N'register',N'approvals',N'acknowledgements',N'projects',N'review',N'requirements',N'reports',N'audit'))
    );
END;
GO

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
END;
GO

IF OBJECT_ID(N'dbo.document_search_content', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.document_search_content (
        file_id BIGINT NOT NULL CONSTRAINT PK_document_search_content PRIMARY KEY,
        document_id BIGINT NOT NULL,
        version NVARCHAR(20) NOT NULL,
        extracted_text NVARCHAR(MAX) NOT NULL,
        indexed_at DATETIME2(0) NOT NULL CONSTRAINT DF_document_search_indexed_at DEFAULT (SYSUTCDATETIME()),
        CONSTRAINT FK_document_search_content_file FOREIGN KEY (file_id) REFERENCES dbo.document_files(id),
        CONSTRAINT FK_document_search_content_document FOREIGN KEY (document_id) REFERENCES dbo.documents(id)
    );
END;
GO

IF OBJECT_ID(N'dbo.required_documents', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.required_documents (
        id BIGINT IDENTITY(1,1) NOT NULL CONSTRAINT PK_required_documents PRIMARY KEY,
        document_id BIGINT NOT NULL,
        department_id BIGINT NULL,
        job_title NVARCHAR(200) NULL,
        CONSTRAINT FK_required_documents_document FOREIGN KEY (document_id) REFERENCES dbo.documents(id),
        CONSTRAINT FK_required_documents_department FOREIGN KEY (department_id) REFERENCES dbo.departments(id),
        CONSTRAINT UQ_required_documents UNIQUE (document_id, department_id, job_title)
    );
END;
GO

IF OBJECT_ID(N'dbo.notifications', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.notifications (
        id BIGINT IDENTITY(1,1) NOT NULL CONSTRAINT PK_notifications PRIMARY KEY,
        recipient NVARCHAR(200) NOT NULL,
        subject NVARCHAR(300) NOT NULL,
        body NVARCHAR(2000) NOT NULL,
        object_type NVARCHAR(100) NOT NULL,
        object_id BIGINT NULL,
        dedupe_key NVARCHAR(250) NULL,
        is_mandatory BIT NOT NULL CONSTRAINT DF_notifications_mandatory DEFAULT (1),
        read_at DATETIME2(0) NULL,
        created_at DATETIME2(0) NOT NULL CONSTRAINT DF_notifications_created_at DEFAULT (SYSUTCDATETIME())
    );
    CREATE INDEX IX_notifications_inbox ON dbo.notifications(recipient, read_at, created_at);
END;
GO

IF COL_LENGTH(N'dbo.notifications', N'dedupe_key') IS NULL
    ALTER TABLE dbo.notifications ADD dedupe_key NVARCHAR(250) NULL;
IF NOT EXISTS (SELECT 1 FROM sys.indexes WHERE name = N'UX_notifications_dedupe' AND object_id = OBJECT_ID(N'dbo.notifications'))
    CREATE UNIQUE INDEX UX_notifications_dedupe ON dbo.notifications(dedupe_key) WHERE dedupe_key IS NOT NULL;
GO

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
END;
GO

IF OBJECT_ID(N'dbo.email_outbox', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.email_outbox (
        id BIGINT IDENTITY(1,1) NOT NULL CONSTRAINT PK_email_outbox PRIMARY KEY,
        recipient NVARCHAR(320) NOT NULL,
        subject NVARCHAR(300) NOT NULL,
        body NVARCHAR(4000) NOT NULL,
        dedupe_key NVARCHAR(250) NULL,
        sent_at DATETIME2(0) NULL,
        attempts INT NOT NULL CONSTRAINT DF_email_outbox_attempts DEFAULT (0),
        last_error NVARCHAR(1000) NULL,
        created_at DATETIME2(0) NOT NULL CONSTRAINT DF_email_outbox_created_at DEFAULT (SYSUTCDATETIME())
    );
    CREATE INDEX IX_email_outbox_pending ON dbo.email_outbox(sent_at, created_at) INCLUDE (attempts);
END;
GO

IF COL_LENGTH(N'dbo.email_outbox', N'dedupe_key') IS NULL
    ALTER TABLE dbo.email_outbox ADD dedupe_key NVARCHAR(250) NULL;
IF NOT EXISTS (SELECT 1 FROM sys.indexes WHERE name=N'UX_email_outbox_dedupe'
    AND object_id=OBJECT_ID(N'dbo.email_outbox'))
    CREATE UNIQUE INDEX UX_email_outbox_dedupe ON dbo.email_outbox(dedupe_key)
        WHERE dedupe_key IS NOT NULL;
GO

IF OBJECT_ID(N'dbo.document_templates', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.document_templates (
        id BIGINT IDENTITY(1,1) NOT NULL CONSTRAINT PK_document_templates PRIMARY KEY,
        document_type_id BIGINT NOT NULL,
        language NVARCHAR(10) NOT NULL CONSTRAINT DF_document_templates_language DEFAULT (N'ru'),
        file_name NVARCHAR(260) NOT NULL,
        storage_key NVARCHAR(500) NOT NULL,
        uploaded_by NVARCHAR(200) NOT NULL,
        created_at DATETIME2(0) NOT NULL CONSTRAINT DF_document_templates_created_at DEFAULT (SYSUTCDATETIME()),
        CONSTRAINT FK_document_templates_type FOREIGN KEY (document_type_id) REFERENCES dbo.document_types(id),
        CONSTRAINT UQ_document_templates_type_language UNIQUE (document_type_id, language)
    );
END;
GO

IF NOT EXISTS (SELECT 1 FROM sys.triggers WHERE name = N'tr_audit_log_immutable')
    EXEC(N'CREATE TRIGGER dbo.tr_audit_log_immutable ON dbo.audit_log
        INSTEAD OF UPDATE, DELETE AS
        BEGIN
            SET NOCOUNT ON;
            THROW 51000, ''Audit log entries cannot be updated or deleted.'', 1;
        END;');
GO

INSERT INTO dbo.document_types (name, code, sort_order)
SELECT seed.name, seed.code, seed.sort_order
FROM (VALUES
    (N'Кодекс', N'КД', 1),
    (N'Политика', N'ПЛ', 2),
    (N'Положение', N'ПЛЖ', 3),
    (N'Регламент', N'РГ', 4),
    (N'Процедура', N'ПР', 5),
    (N'Методика', N'МТ', 6),
    (N'Инструкция', N'ИН', 7),
    (N'Стандарт', N'СТ', 8),
    (N'Приказ', N'ПРК', 9)
) AS seed(name, code, sort_order)
WHERE NOT EXISTS (SELECT 1 FROM dbo.document_types existing
    WHERE existing.code = seed.code OR existing.name = seed.name);
GO

INSERT INTO dbo.departments (name, code)
SELECT seed.name, seed.code
FROM (VALUES
    (N'Служба комплаенс', N'КС'),
    (N'Юридическое управление', N'ЮУ'),
    (N'Управление рисков', N'УР'),
    (N'Казначейство', N'КЗ'),
    (N'Методология', N'МЕТОД')
) AS seed(name, code)
WHERE NOT EXISTS (SELECT 1 FROM dbo.departments existing
    WHERE existing.code = seed.code OR existing.name = seed.name);
GO

IF NOT EXISTS (SELECT 1 FROM dbo.documents)
    AND EXISTS (SELECT 1 FROM dbo.document_types WHERE code = N'ПЛ')
    AND EXISTS (SELECT 1 FROM dbo.document_types WHERE code = N'ПЛЖ')
    AND EXISTS (SELECT 1 FROM dbo.document_types WHERE code = N'ПР')
    AND EXISTS (SELECT 1 FROM dbo.document_types WHERE code = N'РГ')
    AND EXISTS (SELECT 1 FROM dbo.departments WHERE code = N'КС')
    AND EXISTS (SELECT 1 FROM dbo.departments WHERE code = N'УР')
    AND EXISTS (SELECT 1 FROM dbo.departments WHERE code = N'КЗ')
BEGIN
    DECLARE @policy BIGINT = (SELECT id FROM dbo.document_types WHERE code = N'ПЛ');
    DECLARE @position BIGINT = (SELECT id FROM dbo.document_types WHERE code = N'ПЛЖ');
    DECLARE @procedure BIGINT = (SELECT id FROM dbo.document_types WHERE code = N'ПР');
    DECLARE @regulation BIGINT = (SELECT id FROM dbo.document_types WHERE code = N'РГ');
    DECLARE @compliance BIGINT = (SELECT id FROM dbo.departments WHERE code = N'КС');
    DECLARE @risk BIGINT = (SELECT id FROM dbo.departments WHERE code = N'УР');
    DECLARE @treasury BIGINT = (SELECT id FROM dbo.departments WHERE code = N'КЗ');

    INSERT INTO dbo.documents
        (reg_number, title, type_id, department_id, version, status, approved_at, effective_at,
         review_at, summary, keywords, approval_body, developer)
    VALUES
        (N'ПЛ-КС-001', N'Политика по противодействию ОД/ФТ/ФРОМУ', @policy, @compliance, N'4.2', N'Действует',
         '2026-06-24', '2026-07-01', '2027-07-01', N'Политика по противодействию отмыванию денег и финансированию терроризма.',
         N'комплаенс, ОД/ФТ, ФРОМУ', N'Наблюдательный совет. Протокол № 7 от 24.06.2026', N'Служба комплаенс'),
        (N'ПЛЖ-КС-004', N'Положение о службе комплаенс', @position, @compliance, N'2.0', N'На пересмотре',
         '2025-03-15', '2025-03-15', '2026-03-15', N'Функции и полномочия службы комплаенс.',
         N'комплаенс, структура', N'Правление. Протокол № 3', N'Служба комплаенс'),
        (N'ПР-КС-012', N'Процедура надлежащей проверки клиентов (KYC/CDD)', @procedure, @compliance, N'3.1', N'Действует',
         '2026-09-10', '2026-09-10', '2027-09-10', N'Порядок идентификации и проверки клиентов.',
         N'KYC, CDD, клиенты', N'Правление. Протокол № 11', N'Служба комплаенс'),
        (N'ПР-КС-015', N'Процедура санкционного скрининга', @procedure, @compliance, N'1.0', N'На согласовании',
         NULL, NULL, NULL, N'Порядок проведения санкционного скрининга.',
         N'санкции, скрининг', N'', N'Служба комплаенс'),
        (N'ПЛ-УР-002', N'Политика управления операционным риском', @policy, @risk, N'2.3', N'Действует',
         '2026-01-02', '2026-01-02', '2027-01-02', N'Принципы управления операционным риском.',
         N'риски, операционный риск', N'Наблюдательный совет. Протокол № 1', N'Управление рисков'),
        (N'РГ-КЗ-007', N'Регламент установления внутренних курсов валют', @regulation, @treasury, N'0.3', N'Черновик',
         NULL, NULL, NULL, N'Проект регламента установления внутренних курсов.',
         N'валюты, курсы', N'', N'Казначейство');
END;
GO

IF NOT EXISTS (SELECT 1 FROM dbo.document_versions)
BEGIN
    INSERT INTO dbo.document_versions (document_id, version, status, changed_by, created_at)
    SELECT id, version, status, developer, COALESCE(approved_at, CAST(created_at AS date))
    FROM dbo.documents;
END;
GO

IF NOT EXISTS (SELECT 1 FROM dbo.acknowledgements)
BEGIN
    DECLARE @active_document BIGINT = (SELECT id FROM dbo.documents WHERE reg_number = N'ПЛ-КС-001');
    IF @active_document IS NOT NULL
        INSERT INTO dbo.acknowledgements (document_id, employee, version, acknowledged_at, due_at) VALUES
            (@active_document, N'Иванов И.И.', N'4.2', SYSUTCDATETIME(), '2026-07-15'),
            (@active_document, N'Петрова М.С.', N'4.2', SYSUTCDATETIME(), '2026-07-15'),
            (@active_document, N'Саидов Ф.А.', N'4.2', NULL, '2026-07-15'),
            (@active_document, N'Каримова Н.Б.', N'4.2', SYSUTCDATETIME(), '2026-07-15'),
            (@active_document, N'demo@bank.local', N'4.2', NULL, '2026-07-15');
END;
GO

IF NOT EXISTS (SELECT 1 FROM dbo.employees WHERE login = N'demo@bank.local')
    INSERT INTO dbo.employees (login, display_name, email, department_id, job_title, is_active)
    SELECT N'demo@bank.local', N'Демо-пользователь', N'', id, N'Администратор библиотеки', 1
    FROM dbo.departments WHERE code=N'КС';
GO

INSERT INTO dbo.employee_roles (employee_login, role_name, assigned_by)
SELECT N'demo@bank.local', seed.role_name, N'schema-seed'
FROM (VALUES
    (N'vnb:developer'), (N'vnb:owner'), (N'vnb:restricted'),
    (N'vnb:administrator'), (N'vnb:auditor'), (N'vnb:secretary'),
    (N'vnb:legal-reviewer'), (N'vnb:compliance-reviewer'), (N'vnb:data-migrator')
) AS seed(role_name)
WHERE NOT EXISTS (SELECT 1 FROM dbo.employee_roles existing
    WHERE existing.employee_login=N'demo@bank.local' AND existing.role_name=seed.role_name);
GO

INSERT INTO dbo.approval_routes (document_type_id, name)
SELECT t.id, N'Базовый маршрут ЮУ и СК'
FROM dbo.document_types t
WHERE NOT EXISTS (SELECT 1 FROM dbo.approval_routes r WHERE r.document_type_id=t.id);
GO
IF NOT EXISTS (SELECT 1 FROM dbo.approval_route_steps)
BEGIN
    INSERT INTO dbo.approval_route_steps (route_id, step_order, approver_role, required)
        SELECT r.id, 1, N'vnb:legal-reviewer', 1 FROM dbo.approval_routes r;
    INSERT INTO dbo.approval_route_steps (route_id, step_order, approver_role, required)
        SELECT r.id, 2, N'vnb:compliance-reviewer', 1 FROM dbo.approval_routes r;
END;
GO

UPDATE d SET approval_number = CASE WHEN d.approval_number = N'' THEN d.approval_body ELSE d.approval_number END,
	approval_date = COALESCE(d.approval_date, d.approved_at)
FROM dbo.documents d;
GO

UPDATE v SET approval_number = d.approval_number,
	approval_date = COALESCE(v.approval_date, d.approval_date),
	effective_at = COALESCE(v.effective_at, CASE WHEN v.version = d.version THEN d.effective_at END),
	review_at = COALESCE(v.review_at, CASE WHEN v.version = d.version THEN d.review_at END)
FROM dbo.document_versions v INNER JOIN dbo.documents d ON d.id = v.document_id;
GO

const translations = {
  ru: {
    brandSubtitle: "Библиотека ВНД", home: "Главная", register: "Реестр документов", myApprovals: "Мои согласования",
    acknowledgements: "Ознакомление", projects: "Проекты документов", control: "Контроль", reviewDeadlines: "Сроки пересмотра",
    requirements: "Регуляторные требования", reports: "Отчёты", system: "Система", auditLog: "Журнал аудита",
    administration: "Администрирование", users: "Пользователи", accessRights: "Права доступа",
    usersSubtitle: "Управление пользователями библиотеки", accessRightsSubtitle: "Назначение ролей и прав пользователей",
    newUser: "Новый пользователь", login: "Логин", email: "Электронная почта", activeUser: "Активен",
    inactiveUser: "Отключён", lastSync: "Последнее обновление", manageRights: "Права",
    deleteUser: "Удалить", confirmDeleteUser: "Удалить пользователя",
    userDeleted: "Пользователь удалён",
    password: "Пароль для входа", passwordHint: "Не менее 12 символов",
    logout: "Выйти", accountLabel: "Учётная запись",
    accessDenied: "У вашей учётной записи нет доступа к этому разделу.",
    createUser: "Создать пользователя", saveRights: "Сохранить права", role: "Роль",
    sectionAccessTitle: "Доступные разделы",
    sectionAccessHint: "Выберите разделы, доступные пользователю. Без выбора доступ к разделам будет закрыт.",
    assignedUsers: "Пользователей", noUsers: "Пользователи не найдены", noRoles: "Роли не назначены",
    roleDeveloper: "Разработчик", roleOwner: "Владелец документов", roleRestricted: "Доступ к документам ограниченного доступа",
    roleAdministrator: "Администратор", roleAuditor: "Аудитор", roleSecretary: "Секретарь",
    roleLegalReviewer: "Юридический согласующий", roleComplianceReviewer: "Комплаенс-согласующий",
    roleDataMigrator: "Перенос исторических документов",
    sectionHome: "Главная", sectionRegister: "Реестр документов", sectionApprovals: "Мои согласования",
    sectionAcknowledgements: "Ознакомление", sectionProjects: "Проекты документов",
    sectionReview: "Сроки пересмотра", sectionRequirements: "Регуляторные требования",
    sectionReports: "Отчёты", sectionAudit: "Журнал аудита",
    roleAccessNote: "Доступ к выбранным разделам проверяется и в интерфейсе, и на сервере. Роли отдельно определяют доступные действия и согласования.",
    noSections: "Разделы не выбраны",
    librarian: "Администратор библиотеки", searchPlaceholder: "Поиск по названию, номеру, тексту документа и ключевым словам",
    import: "Импорт", newDocument: "Новый документ", pageTitle: "Реестр внутренних нормативных документов",
    pageSubtitle: "Единый источник актуальных документов банка", activeDocs: "Действующих документов",
    activeHint: "политики, положения, процедуры", pendingDocs: "На согласовании", pendingHint: "средний срок 4 рабочих дня",
    statusActive: "Действует", statusPending: "На согласовании", statusReview: "На пересмотре",
    statusDraft: "Черновик", statusArchived: "Утратил силу",
    reviewDocs: "Требуют пересмотра", reviewHint: "срок истекает в течение 30 дней", ackCoverage: "Ознакомление сотрудников",
    ackHint: "по документам за квартал", typeFilter: "Вид документа", allTypes: "Все типы", ownerFilter: "Подразделение-владелец",
    allOwners: "Все подразделения", statusFilter: "Статус", allStatuses: "Все статусы", dateFilter: "Дата введения",
    anyDate: "Дата введения", thisYear: "Этот год", archive: "Архив", resetFilters: "Сбросить фильтры",
    number: "Номер", name: "Наименование", type: "Тип", owner: "Владелец", version: "Версия", status: "Статус",
    loading: "Загрузка реестра…", maxRows: "Показаны документы с учётом фильтров", selectDocument: "Выберите документ",
    selectHint: "Откройте карточку из реестра, чтобы увидеть сведения и историю версий.", draftLabel: "Новый проект",
    createDocumentTitle: "Создать документ", documentName: "Наименование", accessLevel: "Гриф доступа",
    summaryLabel: "Краткое описание", keywordsLabel: "Ключевые слова", developerLabel: "Разработчик",
    cancel: "Отмена", createDraft: "Создать черновик", approvalBody: "Утверждён", effectiveDate: "Введён в действие",
    ownerLabel: "Владелец", nextReview: "Следующий пересмотр", access: "Доступ", summary: "Описание",
    versions: "История версий", related: "Связанные документы и требования", openDocument: "Открыть документ",
    pdf: "PDF", versionButton: "Версии", acknowledge: "Подтвердить ознакомление", notAvailable: "Документ не найден",
    comments: "Комментарии", commentText: "Комментарий", sendComment: "Отправить", sendCommentTitle: "Написать администратору",
    commentSent: "Комментарий отправлен администратору", commentError: "Не удалось отправить комментарий", noComments: "Комментариев пока нет",
    archiveNotice: "Архив", importNotice: "Загрузите файл CSV или XLSX с данными документов.",
    draftCreated: "Черновик создан", loadError: "Не удалось загрузить данные. Проверьте подключение к SQL Server.",
    emptyResults: "Документы не найдены", formError: "Не удалось создать документ. Проверьте обязательные поля.",
    acknowledgeError: "Не удалось подтвердить ознакомление.", acknowledged: "Ознакомление подтверждено.",
    acknowledgePrompt: "Введите учётную запись работника для фиксации ознакомления:", searchCount: "документов",
    notApproved: "Не утверждён", noReview: "Не назначен", genericError: "Произошла ошибка",
    importingSoon: "Для импорта выберите подготовленный CSV или XLSX.",
    notifications: "Уведомления", fontSize: "Размер шрифта", smallerText: "Уменьшить размер шрифта",
    largerText: "Увеличить размер шрифта", resetTextSize: "Сбросить размер шрифта",
    lightTheme: "Светлая тема", darkTheme: "Тёмная тема",
    secretaryLabel: "Секретарь органа", registerApprovalTitle: "Реквизиты утверждения",
    approvalNumber: "Номер решения", approvalDate: "Дата утверждения", reviewInterval: "Период пересмотра, месяцев",
    registerApproval: "Зарегистрировать утверждение", files: "Файлы и версии", uploadFile: "Загрузить файл",
    submitApproval: "Отправить на согласование", approve: "Согласовать", requestChanges: "Вернуть с замечаниями",
    reject: "Отклонить", newVersion: "Новая версия", preview: "Просмотр", download: "Скачать",
    noFiles: "Файлы не загружены", routeTitle: "Маршруты согласования", requiredRole: "Роль или логин",
    step: "Шаг", saveRoute: "Сохранить маршрут", decisionComment: "Комментарий к решению:",
    saved: "Сохранено", failed: "Не удалось выполнить действие", noTasks: "Заданий нет",
    allEmployees: "Все сотрудники", reportsRegister: "Реестр ВНД", reportsReviews: "Сроки пересмотра",
    reportsApprovals: "Согласования", reportsAcknowledgements: "Ознакомление", reportsChanges: "Изменения за год",
    reportsRegulations: "Соответствие НПА", reportsAudit: "Журнал аудита", downloadCSV: "CSV",
    downloadXLSX: "XLSX", downloadPDF: "PDF", searchAudit: "Поиск по журналу", regulatoryAdd: "Добавить НПА",
    actTitle: "Наименование акта", actNumber: "Номер", actVersion: "Редакция", actURL: "Официальная HTTPS-ссылка",
    actStatus: "Статус НПА", relatedDocuments: "Связанные документы", employeeSync: "Синхронизация сотрудников",
    employeeSyncHint: "Справочник сотрудников передаётся корпоративным каталогом через защищённый API.",
    reviewSoon: "Истекающие и просроченные документы", accessLevel: "Гриф доступа", category: "Категория файла",
    fileLanguage: "Язык файла", primaryFile: "Основной документ", attachment: "Приложение",
    confidentialDownloadBlocked: "Для конфиденциальных документов доступен только просмотр.",
    requiredDocumentsTitle: "Обязательные документы", requiredDocument: "Документ",
    requiredAudience: "Круг ознакомления", department: "Подразделение", jobTitle: "Должность",
    allEmployeesScope: "Все сотрудники", addRequirement: "Назначить обязательным",
    allDepartmentsScope: "Все подразделения", removeRequirement: "Снять обязательность",
    noRequirements: "Обязательные документы не назначены"
  },
  tj: {
    brandSubtitle: "Китобхонаи ҲМД", home: "Асосӣ", register: "Феҳристи ҳуҷҷатҳо", myApprovals: "Мувофиқаҳои ман",
    acknowledgements: "Шиносоӣ", projects: "Лоиҳаҳои ҳуҷҷатҳо", control: "Назорат", reviewDeadlines: "Муҳлатҳои бозбинӣ",
    requirements: "Талаботи танзимӣ", reports: "Ҳисоботҳо", system: "Система", auditLog: "Журнали аудит",
    administration: "Идоракунӣ", users: "Истифодабарандагон", accessRights: "Ҳуқуқҳои дастрасӣ",
    usersSubtitle: "Идоракунии истифодабарандагони китобхона", accessRightsSubtitle: "Таъини нақшҳо ва ҳуқуқҳои истифодабарандагон",
    newUser: "Истифодабарандаи нав", login: "Номи корбар", email: "Почтаи электронӣ", activeUser: "Фаъол",
    inactiveUser: "Ғайрифаъол", lastSync: "Навсозии охирин", manageRights: "Ҳуқуқҳо",
    deleteUser: "Нест кардан", confirmDeleteUser: "Истифодабарандаро нест кунед",
    userDeleted: "Истифодабаранда нест карда шуд",
    password: "Рамз барои воридшавӣ", passwordHint: "На камтар аз 12 аломат",
    logout: "Баромадан", accountLabel: "Ҳисоби корбар",
    accessDenied: "Ҳисоби шумо ба ин бахш дастрасӣ надорад.",
    createUser: "Эҷоди истифодабаранда", saveRights: "Захира кардани ҳуқуқҳо", role: "Нақш",
    sectionAccessTitle: "Бахшҳои дастрас",
    sectionAccessHint: "Бахшҳои дастрасро интихоб кунед. Агар чизе интихоб нашавад, дастрасӣ ба бахшҳо баста мешавад.",
    assignedUsers: "Истифодабарандагон", noUsers: "Истифодабарандагон ёфт нашуданд", noRoles: "Нақш таъин нашудааст",
    roleDeveloper: "Таҳиякунанда", roleOwner: "Масъули ҳуҷҷат", roleRestricted: "Дастрасӣ ба ҳуҷҷатҳои маҳдуд",
    roleAdministrator: "Маъмур", roleAuditor: "Аудитор", roleSecretary: "Котиб",
    roleLegalReviewer: "Мувофиқакунандаи ҳуқуқӣ", roleComplianceReviewer: "Мувофиқакунандаи комплаенс",
    roleDataMigrator: "Интиқоли ҳуҷҷатҳои таърихӣ",
    sectionHome: "Асосӣ", sectionRegister: "Феҳристи ҳуҷҷатҳо", sectionApprovals: "Мувофиқаҳои ман",
    sectionAcknowledgements: "Шиносоӣ", sectionProjects: "Лоиҳаҳои ҳуҷҷатҳо",
    sectionReview: "Муҳлатҳои бозбинӣ", sectionRequirements: "Талаботи танзимӣ",
    sectionReports: "Ҳисоботҳо", sectionAudit: "Журнали аудит",
    roleAccessNote: "Дастрасӣ ба бахшҳои интихобшуда дар интерфейс ва сервер санҷида мешавад. Нақшҳо амалҳо ва мувофиқаҳои дастрасро алоҳида муайян мекунанд.",
    noSections: "Бахшҳо интихоб нашудаанд",
    librarian: "Маъмури китобхона", searchPlaceholder: "Ҷустуҷӯ аз рӯи ном, рақам ва калимаҳои калидӣ",
    import: "Воридот", newDocument: "Ҳуҷҷати нав", pageTitle: "Феҳристи ҳуҷҷатҳои меъёрии дохилӣ",
    pageSubtitle: "Манбаи ягонаи ҳуҷҷатҳои амалкунандаи бонк", activeDocs: "Ҳуҷҷатҳои амалкунанда",
    activeHint: "сиёсатҳо, низомномаҳо, тартибот", pendingDocs: "Дар мувофиқа", pendingHint: "муҳлати миёна 4 рӯзи корӣ",
    statusActive: "Амал мекунад", statusPending: "Дар мувофиқа", statusReview: "Дар бозбинӣ",
    statusDraft: "Лоиҳа", statusArchived: "Аз эътибор соқит шудааст",
    reviewDocs: "Бозбинӣ талаб мекунанд", reviewHint: "муҳлат дар 30 рӯзи наздик ба анҷом мерасад",
    ackCoverage: "Шиносоии кормандон", ackHint: "аз рӯи ҳуҷҷатҳо дар семоҳа", typeFilter: "Навъи ҳуҷҷат",
    allTypes: "Ҳамаи намудҳо", ownerFilter: "Шуъбаи масъул", allOwners: "Ҳамаи шуъбаҳо", statusFilter: "Ҳолат",
    allStatuses: "Ҳамаи ҳолатҳо", dateFilter: "Санаи амал", anyDate: "Санаи амал", thisYear: "Имсол",
    archive: "Бойгонӣ", resetFilters: "Тоза кардани филтрҳо", number: "Рақам", name: "Ном",
    type: "Навъ", owner: "Масъул", version: "Нусха", status: "Ҳолат", loading: "Феҳрист бор мешавад…",
    maxRows: "Ҳуҷҷатҳои мувофиқи филтрҳо", selectDocument: "Ҳуҷҷатро интихоб кунед",
    selectHint: "Барои дидани маълумот ва таърихи нусхаҳо ҳуҷҷатро кушоед.", draftLabel: "Лоиҳаи нав",
    createDocumentTitle: "Эҷоди ҳуҷҷат", documentName: "Ном", accessLevel: "Дараҷаи дастрасӣ",
    summaryLabel: "Тавсифи кӯтоҳ", keywordsLabel: "Калимаҳои калидӣ", developerLabel: "Таҳиякунанда",
    cancel: "Бекор кардан", createDraft: "Эҷоди лоиҳа", approvalBody: "Тасдиқ шудааст", effectiveDate: "Ба амал даромад",
    ownerLabel: "Масъул", nextReview: "Бозбинии навбатӣ", access: "Дастрасӣ", summary: "Тавсиф",
    versions: "Таърихи нусхаҳо", related: "Ҳуҷҷатҳои алоқаманд", openDocument: "Кушодани ҳуҷҷат",
    pdf: "PDF", versionButton: "Нусхаҳо", acknowledge: "Тасдиқи шиносоӣ", notAvailable: "Ҳуҷҷат ёфт нашуд",
    comments: "Шарҳҳо", commentText: "Шарҳ", sendComment: "Фиристодан", sendCommentTitle: "Ба маъмур навиштан",
    commentSent: "Шарҳ ба маъмур фиристода шуд", commentError: "Фиристодани шарҳ муваффақ нашуд", noComments: "Ҳоло шарҳ вуҷуд надорад",
    archiveNotice: "Бойгонӣ", importNotice: "Барои воридот файли CSV ё XLSX-ро интихоб кунед.",
    draftCreated: "Лоиҳа эҷод шуд", loadError: "Боркунии маълумот муваффақ нашуд. Пайвастшавии SQL Server-ро санҷед.",
    emptyResults: "Ҳуҷҷатҳо ёфт нашуданд", formError: "Эҷоди ҳуҷҷат муваффақ нашуд. Майдонҳои ҳатмиро санҷед.",
    acknowledgeError: "Тасдиқи шиносоӣ муваффақ нашуд.", acknowledged: "Шиносоӣ тасдиқ шуд.",
    acknowledgePrompt: "Барои сабти шиносоӣ номи корбарро ворид кунед:", searchCount: "ҳуҷҷат",
    notApproved: "Тасдиқ нашудааст", noReview: "Таъин нашудааст", genericError: "Хато рух дод",
    importingSoon: "Барои воридот файли CSV ё XLSX-ро интихоб кунед.",
    notifications: "Огоҳиномаҳо", fontSize: "Андозаи ҳуруф", smallerText: "Ҳуруфро хурд кардан",
    largerText: "Ҳуруфро калон кардан", resetTextSize: "Андозаи ҳуруфро барқарор кардан",
    lightTheme: "Намуди равшан", darkTheme: "Намуди торик",
    secretaryLabel: "Котиби мақом", registerApprovalTitle: "Маълумоти тасдиқ",
    approvalNumber: "Рақами қарор", approvalDate: "Санаи тасдиқ", reviewInterval: "Давраи бозбинӣ, моҳ",
    registerApproval: "Бақайдгирии тасдиқ", files: "Файлҳо ва нусхаҳо", uploadFile: "Боркунии файл",
    submitApproval: "Фиристодан барои мувофиқа", approve: "Мувофиқат кардан",
    requestChanges: "Баргардонидан бо эродҳо", reject: "Рад кардан", newVersion: "Нусхаи нав",
    preview: "Намоиш", download: "Боргирӣ", noFiles: "Файл бор карда нашудааст",
    routeTitle: "Масирҳои мувофиқа", requiredRole: "Нақш ё номи корбар", step: "Қадам",
    saveRoute: "Захира кардани масир", decisionComment: "Шарҳи қарор:", saved: "Захира шуд",
    failed: "Иҷрои амал муваффақ нашуд", noTasks: "Вазифа вуҷуд надорад",
    allEmployees: "Ҳамаи кормандон", reportsRegister: "Феҳристи ҲМД", reportsReviews: "Муҳлатҳои бозбинӣ",
    reportsApprovals: "Мувофиқаҳо", reportsAcknowledgements: "Шиносоӣ", reportsChanges: "Тағйирот дар сол",
    reportsRegulations: "Мутобиқат ба НПА", reportsAudit: "Журнали аудит", downloadCSV: "CSV",
    downloadXLSX: "XLSX", downloadPDF: "PDF", searchAudit: "Ҷустуҷӯ дар журнал", regulatoryAdd: "Иловаи НПА",
    actTitle: "Номи санад", actNumber: "Рақам", actVersion: "Таҳрир", actURL: "Пайванди расмии HTTPS",
    actStatus: "Ҳолати НПА", relatedDocuments: "Ҳуҷҷатҳои алоқаманд", employeeSync: "Ҳамоҳангсозии кормандон",
    employeeSyncHint: "Маълумоти кормандон аз феҳристи корпоративӣ тавассути API-и муҳофизатшуда гирифта мешавад.",
    reviewSoon: "Ҳуҷҷатҳои мӯҳлаташон наздик ва гузашта", accessLevel: "Дараҷаи дастрасӣ",
    category: "Гурӯҳи файл", fileLanguage: "Забони файл", primaryFile: "Ҳуҷҷати асосӣ",
    attachment: "Замима", confidentialDownloadBlocked: "Барои ҳуҷҷатҳои махфӣ танҳо тамошо дастрас аст.",
    requiredDocumentsTitle: "Ҳуҷҷатҳои ҳатмӣ", requiredDocument: "Ҳуҷҷат",
    requiredAudience: "Доираи шиносоӣ", department: "Шӯъба", jobTitle: "Вазифа",
    allEmployeesScope: "Ҳамаи кормандон", addRequirement: "Ҳатмӣ таъин кардан",
    allDepartmentsScope: "Ҳамаи шуъбаҳо", removeRequirement: "Бекор кардани ҳатмият",
    noRequirements: "Ҳуҷҷатҳои ҳатмӣ таъин нашудаанд"
  },
  en: {
    brandSubtitle: "Internal Policies Library", home: "Home", register: "Document register", myApprovals: "My approvals",
    acknowledgements: "Acknowledgements", projects: "Document projects", control: "Control", reviewDeadlines: "Review deadlines",
    requirements: "Regulatory requirements", reports: "Reports", system: "System", auditLog: "Audit log",
    administration: "Administration", users: "Users", accessRights: "Access rights",
    usersSubtitle: "Manage library users", accessRightsSubtitle: "Assign user roles and access rights",
    newUser: "New user", login: "Login", email: "Email", activeUser: "Active",
    inactiveUser: "Inactive", lastSync: "Last updated", manageRights: "Rights",
    deleteUser: "Delete", confirmDeleteUser: "Delete user",
    userDeleted: "User deleted",
    password: "Login password", passwordHint: "At least 12 characters",
    logout: "Sign out", accountLabel: "Account",
    accessDenied: "Your account does not have access to this section.",
    createUser: "Create user", saveRights: "Save rights", role: "Role",
    sectionAccessTitle: "Available sections",
    sectionAccessHint: "Select sections available to this user. If none are selected, section access will be denied.",
    assignedUsers: "Users", noUsers: "No users found", noRoles: "No roles assigned",
    roleDeveloper: "Developer", roleOwner: "Document owner", roleRestricted: "Restricted-document access",
    roleAdministrator: "Administrator", roleAuditor: "Auditor", roleSecretary: "Secretary",
    roleLegalReviewer: "Legal reviewer", roleComplianceReviewer: "Compliance reviewer",
    roleDataMigrator: "Historical document migration",
    sectionHome: "Home", sectionRegister: "Document register", sectionApprovals: "My approvals",
    sectionAcknowledgements: "Acknowledgements", sectionProjects: "Document projects",
    sectionReview: "Review deadlines", sectionRequirements: "Regulatory requirements",
    sectionReports: "Reports", sectionAudit: "Audit log",
    roleAccessNote: "Access to selected sections is checked by both the interface and the server. Roles separately control available actions and approvals.",
    noSections: "No sections selected",
    librarian: "Library administrator", searchPlaceholder: "Search by title, number, document text or keywords",
    import: "Import", newDocument: "New document", pageTitle: "Internal regulatory document register",
    pageSubtitle: "The bank's single source of current documents", activeDocs: "Active documents",
    activeHint: "policies, regulations, procedures", pendingDocs: "Pending approval", pendingHint: "average: 4 working days",
    statusActive: "Active", statusPending: "Pending approval", statusReview: "Under review",
    statusDraft: "Draft", statusArchived: "Superseded",
    reviewDocs: "Require review", reviewHint: "due within 30 days", ackCoverage: "Employee acknowledgement",
    ackHint: "documents this quarter", typeFilter: "Document type", allTypes: "All types", ownerFilter: "Owner department",
    allOwners: "All departments", statusFilter: "Status", allStatuses: "All statuses", dateFilter: "Effective date",
    anyDate: "Effective date", thisYear: "This year", archive: "Archive", resetFilters: "Reset filters",
    number: "Number", name: "Name", type: "Type", owner: "Owner", version: "Version", status: "Status",
    loading: "Loading register…", maxRows: "Documents matching the selected filters", selectDocument: "Select a document",
    selectHint: "Open a register entry to see its details and version history.", draftLabel: "New project",
    createDocumentTitle: "Create document", documentName: "Title", accessLevel: "Access level",
    summaryLabel: "Summary", keywordsLabel: "Keywords", developerLabel: "Developer",
    cancel: "Cancel", createDraft: "Create draft", approvalBody: "Approved", effectiveDate: "Effective date",
    ownerLabel: "Owner", nextReview: "Next review", access: "Access", summary: "Summary",
    versions: "Version history", related: "Related documents and requirements", openDocument: "Open document",
    pdf: "PDF", versionButton: "Versions", acknowledge: "Acknowledge", notAvailable: "Document not found",
    comments: "Comments", commentText: "Comment", sendComment: "Send", sendCommentTitle: "Message administrator",
    commentSent: "Comment sent to administrator", commentError: "Could not send comment", noComments: "No comments yet",
    archiveNotice: "Archive", importNotice: "Choose a CSV or XLSX file to import.",
    draftCreated: "Draft created", loadError: "Could not load data. Check the SQL Server connection.",
    emptyResults: "No documents found", formError: "Could not create document. Check required fields.",
    acknowledgeError: "Could not record acknowledgement.", acknowledged: "Acknowledgement recorded.",
    acknowledgePrompt: "Enter the employee account to record acknowledgement:", searchCount: "documents",
    notApproved: "Not approved", noReview: "Not scheduled", genericError: "An error occurred",
    importingSoon: "Choose a prepared CSV or XLSX file to import.",
    notifications: "Notifications", fontSize: "Text size", smallerText: "Decrease text size",
    largerText: "Increase text size", resetTextSize: "Reset text size",
    lightTheme: "Light theme", darkTheme: "Dark theme",
    secretaryLabel: "Approving secretary", registerApprovalTitle: "Approval details",
    approvalNumber: "Decision number", approvalDate: "Approval date", reviewInterval: "Review interval, months",
    registerApproval: "Register approval", files: "Files and versions", uploadFile: "Upload file",
    submitApproval: "Submit for approval", approve: "Approve", requestChanges: "Return with comments",
    reject: "Reject", newVersion: "New version", preview: "Preview", download: "Download",
    noFiles: "No files uploaded", routeTitle: "Approval routes", requiredRole: "Role or login",
    step: "Step", saveRoute: "Save route", decisionComment: "Decision comment:",
    saved: "Saved", failed: "Action failed", noTasks: "No tasks",
    allEmployees: "All employees", reportsRegister: "Document register", reportsReviews: "Review deadlines",
    reportsApprovals: "Approvals", reportsAcknowledgements: "Acknowledgements", reportsChanges: "Changes this year",
    reportsRegulations: "Regulatory compliance", reportsAudit: "Audit log", downloadCSV: "CSV",
    downloadXLSX: "XLSX", downloadPDF: "PDF", searchAudit: "Search audit log", regulatoryAdd: "Add regulation",
    actTitle: "Act title", actNumber: "Number", actVersion: "Revision", actURL: "Official HTTPS URL",
    actStatus: "Regulatory status", relatedDocuments: "Related documents", employeeSync: "Employee sync",
    employeeSyncHint: "Employee directory is synchronized by the corporate directory using the protected API.",
    reviewSoon: "Upcoming and overdue reviews", accessLevel: "Access level", category: "File category",
    fileLanguage: "File language", primaryFile: "Primary document", attachment: "Attachment",
    confidentialDownloadBlocked: "Only preview is available for confidential documents.",
    requiredDocumentsTitle: "Mandatory documents", requiredDocument: "Document",
    requiredAudience: "Acknowledgement audience", department: "Department", jobTitle: "Job title",
    allEmployeesScope: "All employees", addRequirement: "Mark as mandatory",
    allDepartmentsScope: "All departments", removeRequirement: "Remove requirement",
    noRequirements: "No mandatory documents assigned"
  }
};

const state = { documents: [], selectedId: null, documentTypes: [], departments: [], language: "ru", searchTimer: null, login: "", roles: [], sections: [] };
let localAuthMode = false;
let currentCommentDocument = null;
const managedRoles = [
  ["vnb:developer", "roleDeveloper"], ["vnb:owner", "roleOwner"],
  ["vnb:restricted", "roleRestricted"], ["vnb:administrator", "roleAdministrator"],
  ["vnb:auditor", "roleAuditor"], ["vnb:secretary", "roleSecretary"],
  ["vnb:legal-reviewer", "roleLegalReviewer"], ["vnb:compliance-reviewer", "roleComplianceReviewer"],
  ["vnb:data-migrator", "roleDataMigrator"]
];
const managedSections = [
  ["home", "sectionHome"], ["register", "sectionRegister"], ["approvals", "sectionApprovals"],
  ["acknowledgements", "sectionAcknowledgements"], ["projects", "sectionProjects"],
  ["review", "sectionReview"], ["requirements", "sectionRequirements"],
  ["reports", "sectionReports"], ["audit", "sectionAudit"]
];
const $ = (selector) => document.querySelector(selector);
const t = (key) => translations[state.language]?.[key] ?? translations.ru[key] ?? key;
const isAdministrator = () => state.roles.includes("vnb:administrator");
const hasSection = (section) => isAdministrator() || state.sections.includes(section);
const canCreateDocument = () => state.roles.some((role) =>
  ["vnb:developer", "vnb:owner", "vnb:administrator"].includes(role));
const canImportDocuments = () => state.roles.some((role) =>
  ["vnb:administrator", "vnb:compliance-reviewer"].includes(role));
function sectionOptionsMarkup(selected = []) {
  return managedSections.map(([section, label]) => `
    <label class="section-option"><input type="checkbox" name="sections" value="${escapeHTML(section)}" ${selected.includes(section) ? "checked" : ""}>
      <span>${escapeHTML(t(label))}</span></label>`).join("");
}
function employeeSectionLabels(sections) {
  return sections.length
    ? sections.map((section) => {
      const definition = managedSections.find(([key]) => key === section);
      return `<span class="role-chip">${escapeHTML(definition ? t(definition[1]) : section)}</span>`;
    }).join("")
    : `<span class="muted-text">${escapeHTML(t("noSections"))}</span>`;
}
function applySectionPermissions() {
  document.querySelectorAll("[data-section]").forEach((element) => {
    element.hidden = !hasSection(element.dataset.section);
  });
  document.querySelectorAll("[data-admin-only]").forEach((element) => {
    element.hidden = !isAdministrator();
  });
  const homeToggle = $("#primaryNavToggle");
  const submenu = $("#primaryNavSubmenu");
  const hasSubmenuAccess = [...submenu.querySelectorAll("[data-section]")].some((element) => hasSection(element.dataset.section));
  homeToggle.closest(".nav-group").hidden = !hasSection("home") && !hasSubmenuAccess;
  homeToggle.querySelector(".nav-chevron").hidden = !hasSubmenuAccess;
  if (!hasSubmenuAccess) {
    homeToggle.setAttribute("aria-expanded", "false");
    submenu.hidden = true;
  }
  document.querySelectorAll(".navigation > .nav-heading").forEach((heading) => {
    let sibling = heading.nextElementSibling;
    let hasVisibleSection = false;
    while (sibling && !sibling.matches(".nav-heading")) {
      if (sibling.matches(".nav-link[href]") && !sibling.hidden) {
        hasVisibleSection = true;
        break;
      }
      sibling = sibling.nextElementSibling;
    }
    heading.hidden = !hasVisibleSection;
  });
  $("#searchInput").closest(".search-box").hidden = !hasSection("register");
  $("#importButton").hidden = !hasSection("register") || !canImportDocuments();
  $("#newDocumentButton").hidden = !hasSection("register") || !canCreateDocument();
}
const defaultFontScale = 1;
const minFontScale = 0.8;
const maxFontScale = 1.5;
const fontScaleStep = 0.1;
const setFontScale = (scale, persist = true) => {
  state.fontScale = Math.min(maxFontScale, Math.max(minFontScale, Math.round(scale * 10) / 10));
  document.documentElement.style.setProperty("--font-scale", state.fontScale);
  const percent = `${Math.round(state.fontScale * 100)}%`;
  $("#resetFontSize").textContent = percent;
  $("#resetFontSize").setAttribute("aria-label", `${t("resetTextSize")}: ${percent}`);
  $("#resetFontSize").title = `${t("resetTextSize")}: ${percent}`;
  $("#decreaseFontSize").disabled = state.fontScale <= minFontScale;
  $("#increaseFontSize").disabled = state.fontScale >= maxFontScale;
  if (persist) {
    try {
      localStorage.setItem("vnb-font-scale", String(state.fontScale));
    } catch (error) {
      console.warn("Could not save font size preference:", error);
    }
  }
};
const setTheme = (theme) => {
  const dark = theme === "dark";
  document.documentElement.dataset.theme = dark ? "dark" : "light";
  const button = $("#themeToggle");
  button.setAttribute("aria-pressed", String(dark));
  button.setAttribute("aria-label", t(dark ? "lightTheme" : "darkTheme"));
  button.title = t(dark ? "lightTheme" : "darkTheme");
  try {
    localStorage.setItem("vnb-theme", dark ? "dark" : "light");
  } catch (error) {
    console.warn("Could not save theme preference:", error);
  }
};
const escapeHTML = (value) => String(value ?? "").replace(/[&<>"']/g, (char) => ({
  "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"
})[char]);
const dateText = (value) => value ? new Intl.DateTimeFormat(state.language === "en" ? "en-GB" : "ru-RU").format(new Date(value)) : "—";
const dateTimeText = (value) => value ? new Intl.DateTimeFormat(state.language === "en" ? "en-GB" : "ru-RU", {
  year: "numeric", month: "2-digit", day: "2-digit",
  hour: "2-digit", minute: "2-digit", second: "2-digit", hourCycle: "h23"
}).format(new Date(value)) : "—";

function localize() {
  document.documentElement.lang = state.language;
  document.querySelectorAll("[data-i18n]").forEach((el) => { el.textContent = t(el.dataset.i18n); });
  document.querySelectorAll("[data-i18n-placeholder]").forEach((el) => { el.placeholder = t(el.dataset.i18nPlaceholder); });
  document.querySelectorAll("[data-i18n-aria-label]").forEach((el) => { el.setAttribute("aria-label", t(el.dataset.i18nAriaLabel)); });
  if (currentSection === "register") {
    const statusFilter = $("#statusFilter");
    const selectedStatus = statusFilter.value;
    statusFilter.innerHTML = `<option value="">${escapeHTML(t("allStatuses"))}</option>` + [
      ["Действует", "statusActive"],
      ["На согласовании", "statusPending"],
      ["Черновик", "statusDraft"],
      ["На пересмотре", "statusReview"],
      ["Утратил силу", "statusArchived"]
    ].map(([value, key]) => `<option value="${escapeHTML(value)}">${escapeHTML(t(key))}</option>`).join("");
    statusFilter.value = selectedStatus;
    loadDocuments();
    if (state.selectedId) loadDetails(state.selectedId);
  } else {
    showSection(currentSection);
  }
}

async function request(path, options = {}) {
  const headers = { ...options.headers };
  if (!(options.body instanceof FormData) && options.body !== undefined) {
    headers["Content-Type"] = "application/json";
  }
  const response = await fetch(path, { ...options, headers });
  if (!response.ok) {
    const body = await response.json().catch(() => ({}));
    throw new Error(body.error || `${response.status} ${response.statusText}`);
  }
  if (response.status === 204) return null;
  return response.json();
}

async function loadDashboard() {
  try {
    const data = await request("/api/dashboard");
    if ($("#activeCount")) $("#activeCount").textContent = data.activeDocuments;
    if ($("#pendingCount")) $("#pendingCount").textContent = data.pendingApproval;
    if ($("#reviewCount")) $("#reviewCount").textContent = data.needsReview;
    if ($("#ackCount")) $("#ackCount").textContent = data.acknowledged;
    if ($("#acknowledgementBadge")) {
      $("#acknowledgementBadge").textContent = data.myAcknowledgements;
      $("#acknowledgementBadge").hidden = !data.myAcknowledgements;
    }
  } catch (error) {
    showToast(t("loadError"));
    console.error(error);
  }
}

async function loadOptions() {
  try {
    const [types, departments] = await Promise.all([
      request("/api/document-types"),
      request("/api/departments")
    ]);
    state.documentTypes = types;
    state.departments = departments;
    $("#typeFilter").innerHTML = `<option value="">${escapeHTML(t("allTypes"))}</option>` + types.map((item) =>
      `<option value="${escapeHTML(item.name)}">${escapeHTML(item.name)}</option>`).join("");
    $("#newTypeSelect").innerHTML = types.map((item) =>
      `<option value="${item.id}">${escapeHTML(item.name)}</option>`).join("");
    $("#ownerFilter").innerHTML = `<option value="">${escapeHTML(t("allOwners"))}</option>` + departments.map((item) =>
      `<option value="${item.name}">${escapeHTML(item.name)}</option>`).join("");
    $("#newOwnerSelect").innerHTML = departments.map((item) =>
      `<option value="${item.id}">${escapeHTML(item.name)}</option>`).join("");
  } catch (error) {
    showToast(t("loadError"));
    console.error(error);
  }
}

async function loadDocuments() {
  const params = new URLSearchParams();
  const query = $("#searchInput").value.trim();
  const status = $("#statusFilter").value;
  const type = $("#typeFilter").value;
  const owner = $("#ownerFilter").value;
  const effectiveYear = $("#dateFilter").value;
  if (query) params.set("q", query);
  if (status) params.set("status", status);
  if (type) params.set("type", type);
  if (owner) params.set("owner", owner);
  if (effectiveYear) params.set("effectiveYear", "current");
  if ($("#archiveToggle").checked || status === "Утратил силу") params.set("archive", "true");
  const body = $("#documentRows");
  try {
    state.documents = await request(`/api/documents?${params}`);
    const visible = state.documents;
    body.innerHTML = visible.length ? visible.map(rowHTML).join("") :
      `<tr><td class="empty-state" colspan="6">${escapeHTML(t("emptyResults"))}</td></tr>`;
    $("#resultCount").textContent = `${visible.length} ${t("searchCount")}`;
    if (state.selectedId && !visible.some((item) => item.id === state.selectedId)) {
      state.selectedId = null;
      renderPlaceholder();
    }
    if (state.selectedId) highlightSelected();
  } catch (error) {
    body.innerHTML = `<tr><td class="empty-state" colspan="6">${escapeHTML(t("loadError"))}</td></tr>`;
    showToast(t("loadError"));
    console.error(error);
  }
}

function rowHTML(doc) {
  const statusClass = statusCSS(doc.status);
  const subtitle = doc.approvedAt ? `${t("approvalBody")} · ${escapeHTML(dateText(doc.approvedAt))}` : escapeHTML(doc.summary || "");
  return `<tr data-document-id="${doc.id}" class="${state.selectedId === doc.id ? "selected" : ""}">
    <td class="number-cell">${escapeHTML(doc.regNumber)}</td>
    <td><span class="doc-title">${escapeHTML(doc.title)}</span><span class="doc-subtitle">${subtitle}</span></td>
    <td><span class="type-chip">${escapeHTML(doc.type)}</span></td>
    <td>${escapeHTML(doc.owner)}</td>
    <td>${escapeHTML(doc.version)}</td>
    <td><span class="status ${statusClass}">${escapeHTML(statusLabel(doc.status))}</span></td>
  </tr>`;
}

function statusCSS(status) {
  if (status === "Действует") return "status-active";
  if (status === "На пересмотре") return "status-review";
  if (status === "На согласовании") return "status-pending";
  if (status === "Черновик") return "status-draft";
  if (status === "Утратил силу") return "status-archived";
  return "status-other";
}

function statusLabel(status) {
  const keys = {
    "Действует": "statusActive",
    "На согласовании": "statusPending",
    "На пересмотре": "statusReview",
    "Черновик": "statusDraft",
    "Утратил силу": "statusArchived"
  };
  return t(keys[status]) || status;
}

function renderPlaceholder() {
  $("#detailPanel").innerHTML = `<div class="detail-placeholder"><div class="placeholder-icon">▤</div><h2>${escapeHTML(t("selectDocument"))}</h2><p>${escapeHTML(t("selectHint"))}</p></div>`;
}

const registerMarkup = $(".workspace").innerHTML;
let currentSection = "register";
let currentApprovalDocument = null;
let currentRoutes = [];

function sectionHeading(title, subtitle = "") {
  return `<div class="breadcrumbs">${escapeHTML(t("home"))} / ${escapeHTML(title)}</div>
    <div class="page-heading"><div><h1>${escapeHTML(title)}</h1><p>${escapeHTML(subtitle)}</p></div></div>`;
}

async function showSection(section) {
  const adminSections = new Set(["admin", "users", "access"]);
  if (adminSections.has(section) && !isAdministrator()) {
    showToast(t("accessDenied"));
    section = managedSections.find(([key]) => hasSection(key))?.[0] || "register";
  }
  const moduleSections = new Set(managedSections.map(([key]) => key));
  if (moduleSections.has(section) && !hasSection(section)) {
    showToast(t("accessDenied"));
    const fallback = managedSections.find(([key]) => hasSection(key));
    if (!fallback) {
      currentSection = section;
      $(".detail-panel").hidden = true;
      $(".workspace").innerHTML = `<div class="empty-state">${escapeHTML(t("accessDenied"))}</div>`;
      return;
    }
    section = fallback[0];
  }
  currentSection = section;
  document.querySelectorAll(".navigation .nav-link[href]").forEach((link) => {
    const target = sectionForHash(link.getAttribute("href"));
    link.classList.toggle("active", target === section);
  });
  $("#primaryNavToggle").classList.toggle("active", section === "home");
  if (section === "register") {
    $(".workspace").innerHTML = registerMarkup;
    $(".detail-panel").hidden = false;
    $(".content").style.gridTemplateColumns = "";
    state.selectedId = null;
    renderPlaceholder();
    bindRegisterControls();
    await Promise.all([loadOptions(), loadDashboard(), loadDocuments()]);
    return;
  }
  const titleKey = ({
    home: "home", approvals: "myApprovals", acknowledgements: "acknowledgements",
    projects: "projects", review: "reviewDeadlines", requirements: "requirements",
    reports: "reports", audit: "auditLog", admin: "administration", notifications: "notifications",
    users: "users", access: "accessRights"
  })[section] || "register";
  const title = t(titleKey);
  $(".detail-panel").hidden = true;
  $(".content").style.gridTemplateColumns = "minmax(0, 1fr)";
  $(".workspace").innerHTML = `${sectionHeading(title)}<div id="sectionContent" class="section-content"><div class="empty-state"><span class="spinner"></span></div></div>`;
  try {
    if (section === "home") await renderHome();
    else if (section === "approvals") await renderApprovals();
    else if (section === "acknowledgements") await renderAcknowledgements();
    else if (section === "projects") await renderProjects();
    else if (section === "review") await renderReviewQueue();
    else if (section === "requirements") await renderRegulations();
    else if (section === "reports") renderReports();
    else if (section === "audit") await renderAudit();
    else if (section === "admin") await renderAdministration();
    else if (section === "users") await renderUsers();
    else if (section === "access") await renderAccessRights();
    else if (section === "notifications") await renderNotifications();
  } catch (error) {
    $("#sectionContent").innerHTML = `<div class="empty-state">${escapeHTML(error.message)}</div>`;
    showToast(t("failed"));
  }
  if ($("#sectionContent")) bindSectionActions();
}

function sectionForHash(hash) {
  return ({
    "#home": "home", "#register": "register", "#tasks-approvals": "approvals", "#tasks": "acknowledgements",
    "#projects": "projects", "#review": "review", "#requirements": "requirements", "#reports": "reports",
    "#audit": "audit", "#admin": "admin", "#users": "users", "#access": "access"
  })[hash] || "register";
}

async function renderHome() {
  const [stats, docs] = await Promise.all([
    request("/api/dashboard"),
    hasSection("review") ? request("/api/review-queue") : Promise.resolve([])
  ]);
  $("#sectionContent").innerHTML = `<section class="stats-grid">
      ${statCard(t("activeDocs"), stats.activeDocuments)}${statCard(t("pendingDocs"), stats.pendingApproval)}
      ${statCard(t("reviewDocs"), stats.needsReview)}${statCard(t("ackCoverage"), `${stats.acknowledged}%`)}
    </section>${hasSection("review") ? `<div class="section-heading"><h2>${escapeHTML(t("reviewSoon"))}</h2><button class="button button-outline" data-open-section="review">${escapeHTML(t("reviewDeadlines"))}</button></div>
    ${docs.length ? `<div class="table-card"><table><thead><tr><th>${escapeHTML(t("number"))}</th><th>${escapeHTML(t("name"))}</th><th>${escapeHTML(t("nextReview"))}</th></tr></thead><tbody>${docs.slice(0, 8).map((doc) =>
      `<tr><td class="number-cell">${escapeHTML(doc.number)}</td><td>${escapeHTML(doc.title)}</td><td>${escapeHTML(dateText(doc.reviewAt))}</td></tr>`).join("")}</tbody></table></div>` : `<div class="empty-state">${escapeHTML(t("noTasks"))}</div>`}` : ""}`;
}

function statCard(label, value) {
  return `<article class="stat-card"><span>${escapeHTML(label)}</span><strong>${escapeHTML(value)}</strong></article>`;
}

async function renderApprovals() {
  const tasks = await request("/api/approvals/inbox");
  $("#sectionContent").innerHTML = tasks.length ? `<div class="task-list">${tasks.map((task) =>
    `<article class="task-card"><div><span class="type-chip">${escapeHTML(task.number)} · ${escapeHTML(task.role || task.step)}</span><h2>${escapeHTML(task.title)}</h2><p>${escapeHTML(t("nextReview"))}: ${escapeHTML(dateText(task.dueAt))}</p></div><div class="task-actions"><button class="button button-primary" data-decision="approve" data-id="${task.documentId}">${escapeHTML(t("approve"))}</button><button class="button button-outline" data-decision="changes" data-id="${task.documentId}">${escapeHTML(t("requestChanges"))}</button><button class="button button-outline" data-decision="reject" data-id="${task.documentId}">${escapeHTML(t("reject"))}</button></div></article>`).join("")}</div>` : `<div class="empty-state">${escapeHTML(t("noTasks"))}</div>`;
}

async function renderAcknowledgements() {
  const tasks = await request("/api/acknowledgements/inbox");
  $("#sectionContent").innerHTML = tasks.length ? `<div class="task-list">${tasks.map((task) =>
    `<article class="task-card"><div><span class="type-chip">${escapeHTML(task.number)} · ${escapeHTML(t("version"))} ${escapeHTML(task.version)}</span><h2>${escapeHTML(task.title)}</h2><p>${escapeHTML(task.acknowledgedAt ? t("acknowledged") : `${t("nextReview")}: ${dateText(task.dueAt)}`)}</p></div>${task.acknowledgedAt ? `<span class="status status-active">${escapeHTML(t("acknowledged"))}</span>` : `<button class="button button-primary" data-ack-id="${task.documentId}">${escapeHTML(t("acknowledge"))}</button>`}</article>`).join("")}</div>` : `<div class="empty-state">${escapeHTML(t("noTasks"))}</div>`;
}

async function renderProjects() {
  const docs = await request("/api/documents?status=Черновик");
  $("#sectionContent").innerHTML = docs.length ? `<div class="table-card"><table><thead><tr><th>${escapeHTML(t("number"))}</th><th>${escapeHTML(t("name"))}</th><th>${escapeHTML(t("type"))}</th><th>${escapeHTML(t("owner"))}</th><th>${escapeHTML(t("status"))}</th></tr></thead><tbody>${docs.map((doc) =>
    `<tr data-open-document="${doc.id}"><td class="number-cell">${escapeHTML(doc.regNumber)}</td><td>${escapeHTML(doc.title)}</td><td>${escapeHTML(doc.type)}</td><td>${escapeHTML(doc.owner)}</td><td>${escapeHTML(statusLabel(doc.status))}</td></tr>`).join("")}</tbody></table></div>` : `<div class="empty-state">${escapeHTML(t("noTasks"))}</div>`;
}

async function renderReviewQueue() {
  const docs = await request("/api/review-queue");
  $("#sectionContent").innerHTML = docs.length ? `<div class="table-card"><table><thead><tr><th>${escapeHTML(t("number"))}</th><th>${escapeHTML(t("name"))}</th><th>${escapeHTML(t("status"))}</th><th>${escapeHTML(t("nextReview"))}</th></tr></thead><tbody>${docs.map((doc) =>
    `<tr data-open-document="${doc.id}"><td class="number-cell">${escapeHTML(doc.number)}</td><td>${escapeHTML(doc.title)}</td><td>${escapeHTML(statusLabel(doc.status))}</td><td>${escapeHTML(dateText(doc.reviewAt))}</td></tr>`).join("")}</tbody></table></div>` : `<div class="empty-state">${escapeHTML(t("noTasks"))}</div>`;
}

async function renderRegulations() {
  const acts = await request("/api/regulatory-acts");
  $("#sectionContent").innerHTML = `<form id="actForm" class="inline-form">
      <input name="title" maxlength="500" required placeholder="${escapeHTML(t("actTitle"))}">
      <input name="number" maxlength="100" placeholder="${escapeHTML(t("actNumber"))}">
      <input name="date" type="date" aria-label="${escapeHTML(t("approvalDate"))}">
      <input name="version" maxlength="100" placeholder="${escapeHTML(t("actVersion"))}">
      <input name="officialUrl" type="url" maxlength="2000" placeholder="${escapeHTML(t("actURL"))}">
      <button class="button button-primary" type="submit">${escapeHTML(t("regulatoryAdd"))}</button>
    </form>
    ${acts.length ? `<div class="task-list">${acts.map((act) => `<article class="task-card"><div><span class="type-chip">${escapeHTML(act.number || t("actNumber"))} · ${escapeHTML(act.version)}</span><h2>${escapeHTML(act.title)}</h2><p>${escapeHTML(act.status)} · ${act.linkedDocuments} ${escapeHTML(t("relatedDocuments").toLowerCase())}</p>${act.officialUrl ? `<a class="related-link" href="${escapeHTML(act.officialUrl)}" target="_blank" rel="noopener noreferrer">${escapeHTML(act.officialUrl)}</a>` : ""}</div><select data-act-status="${act.id}" aria-label="${escapeHTML(t("actStatus"))}"><option ${act.status === "Действует" ? "selected" : ""}>Действует</option><option ${act.status === "Изменён" ? "selected" : ""}>Изменён</option><option ${act.status === "Отменён" ? "selected" : ""}>Отменён</option></select></article>`).join("")}</div>` : `<div class="empty-state">${escapeHTML(t("noTasks"))}</div>`}`;
  $("#actForm").addEventListener("submit", async (event) => {
    event.preventDefault();
    const data = Object.fromEntries(new FormData(event.currentTarget).entries());
    try { await request("/api/regulatory-acts", { method: "POST", body: JSON.stringify(data) }); showToast(t("saved")); await renderRegulations(); }
    catch (error) { showToast(`${t("failed")}: ${error.message}`); }
  });
  document.querySelectorAll("[data-act-status]").forEach((select) => select.addEventListener("change", async (event) => {
    const status = event.target.value;
    try { await request(`/api/regulatory-acts/${event.target.dataset.actStatus}/status`, { method: "PUT", body: JSON.stringify({ status }) }); showToast(t("saved")); }
    catch (error) { showToast(`${t("failed")}: ${error.message}`); }
  }));
}

function renderReports() {
  const reports = [
    ["register", "reportsRegister", true], ["reviews", "reportsReviews", true],
    ["approvals", "reportsApprovals", false], ["acknowledgements", "reportsAcknowledgements", false],
    ["changes", "reportsChanges", false], ["regulations", "reportsRegulations", false], ["audit", "reportsAudit", false]
  ];
  $("#sectionContent").innerHTML = `<div class="report-grid">${reports.map(([name, label, pdf]) =>
    `<article class="report-card"><h2>${escapeHTML(t(label))}</h2><div class="report-actions"><a class="button button-outline" href="/api/reports/${name}?format=csv">${escapeHTML(t("downloadCSV"))}</a><a class="button button-outline" href="/api/reports/${name}?format=xlsx">${escapeHTML(t("downloadXLSX"))}</a>${pdf ? `<a class="button button-outline" href="/api/reports/${name}?format=pdf">${escapeHTML(t("downloadPDF"))}</a>` : ""}</div></article>`).join("")}</div>`;
}

async function renderAudit() {
  const params = new URLSearchParams();
  if ($("#auditActor")?.value) params.set("actor", $("#auditActor").value);
  if ($("#auditAction")?.value) params.set("action", $("#auditAction").value);
  const entries = await request(`/api/audit?${params}`);
  $("#sectionContent").innerHTML = `<form id="auditSearchForm" class="inline-form"><input id="auditActor" name="actor" value="${escapeHTML(params.get("actor") || "")}" placeholder="${escapeHTML(t("developerLabel"))}"><input id="auditAction" name="action" value="${escapeHTML(params.get("action") || "")}" placeholder="${escapeHTML(t("searchAudit"))}"><button class="button button-primary">${escapeHTML(t("searchAudit"))}</button></form>
    <div class="table-card"><table><thead><tr><th>${escapeHTML(t("approvalDate"))}</th><th>${escapeHTML(t("developerLabel"))}</th><th>${escapeHTML(t("status"))}</th><th>IP</th></tr></thead><tbody>${entries.length ? entries.map((item) =>
      `<tr><td>${escapeHTML(dateText(item.createdAt))}</td><td>${escapeHTML(item.actor)}</td><td>${escapeHTML(item.action)}</td><td>${escapeHTML(item.ipAddress)}</td></tr>`).join("") : `<tr><td class="empty-state" colspan="4">${escapeHTML(t("noTasks"))}</td></tr>`}</tbody></table></div>`;
  $("#auditSearchForm").addEventListener("submit", async (event) => { event.preventDefault(); await renderAudit(); });
}

async function renderNotifications() {
  const notifications = await request("/api/notifications");
  const unread = notifications.filter((item) => !item.readAt).length;
  $("#notificationBadge").hidden = !unread;
  $("#notificationBadge").textContent = unread;
  $("#sectionContent").innerHTML = notifications.length ? `<div class="task-list">${notifications.map((item) =>
    `<article class="task-card ${item.readAt ? "" : "notification-unread"}"><div><h2>${escapeHTML(item.subject)}</h2><p>${escapeHTML(item.body)}</p><span class="doc-subtitle">${escapeHTML(dateText(item.createdAt))}</span></div>${item.readAt ? "" : `<button class="button button-outline" data-notification-read="${item.id}">${escapeHTML(t("saved"))}</button>`}</article>`).join("")}</div>` : `<div class="empty-state">${escapeHTML(t("noTasks"))}</div>`;
}

function employeeRoleLabels(roles) {
  return roles.length
    ? roles.map((role) => {
      const definition = managedRoles.find(([name]) => name === role);
      return `<span class="role-chip">${escapeHTML(definition ? t(definition[1]) : role)}</span>`;
    }).join("")
    : `<span class="muted-text">${escapeHTML(t("noRoles"))}</span>`;
}

function openEmployeeRights(employee) {
  $("#employeeRightsLogin").value = employee.login;
  $("#employeeRightsName").textContent = employee.displayName;
  $("#employeeRoleOptions").innerHTML = managedRoles.map(([role, label]) => `
    <label class="role-option"><input type="checkbox" name="roles" value="${escapeHTML(role)}" ${employee.roles.includes(role) ? "checked" : ""}>
      <span><strong>${escapeHTML(t(label))}</strong><small>${escapeHTML(role)}</small></span></label>`).join("");
  $("#employeeSectionOptions").innerHTML = sectionOptionsMarkup(employee.sections || []);
  $("#employeeRightsDialog").showModal();
}

async function renderUsers() {
  const employees = await request("/api/admin/employees");
  $("#sectionContent").innerHTML = `<div class="admin-page-actions"><span class="helper-text">${escapeHTML(t("usersSubtitle"))}</span>
      <button class="button button-primary" id="newEmployeeButton"><span aria-hidden="true">＋</span> ${escapeHTML(t("newUser"))}</button></div>
    ${employees.length ? `<div class="table-card"><table><thead><tr>
      <th>${escapeHTML(t("login"))}</th><th>${escapeHTML(t("name"))}</th><th>${escapeHTML(t("role"))}</th>
      <th>${escapeHTML(t("status"))}</th><th>${escapeHTML(t("lastSync"))}</th><th></th>
    </tr></thead><tbody>${employees.map((employee) => `<tr>
      <td class="user-login">${escapeHTML(employee.login)}</td>
      <td>${escapeHTML(employee.displayName)}${employee.department ? `<span class="doc-subtitle">${escapeHTML(employee.department)}</span>` : ""}</td>
      <td><div class="role-chip-list">${employeeRoleLabels(employee.roles)}${employeeSectionLabels(employee.sections || [])}</div></td>
      <td><span class="user-status ${employee.isActive ? "user-status-active" : "user-status-inactive"}">${escapeHTML(t(employee.isActive ? "activeUser" : "inactiveUser"))}</span></td>
      <td>${escapeHTML(dateTimeText(employee.lastLoginAt || employee.syncedAt))}</td>
      <td><button class="button button-outline" data-edit-employee-rights="${escapeHTML(employee.login)}">${escapeHTML(t("manageRights"))}</button></td>
    </tr>`).join("")}</tbody></table></div>` : `<div class="empty-state">${escapeHTML(t("noUsers"))}</div>`}`;
  const passwordInput = $("#newEmployeeForm [name=password]");
  $("#newEmployeePasswordField").hidden = !localAuthMode;
  passwordInput.required = localAuthMode;
  $("#newEmployeeSectionOptions").innerHTML = sectionOptionsMarkup();
  $("#newEmployeeButton").addEventListener("click", () => {
    $("#employeeCreateError").textContent = "";
    $("#newEmployeeForm").reset();
    $("#newEmployeeDialog").showModal();
  });
  $("#sectionContent").addEventListener("click", (event) => {
    const button = event.target.closest("[data-edit-employee-rights]");
    if (!button) return;
    const employee = employees.find((item) => item.login === button.dataset.editEmployeeRights);
    if (employee) openEmployeeRights(employee);
  });
}

async function renderAccessRights() {
  const employees = await request("/api/admin/employees");
  $("#sectionContent").innerHTML = `<p class="helper-text access-rights-note">${escapeHTML(t("roleAccessNote"))}</p>
    <div class="role-card-grid">${managedRoles.map(([role, label]) => {
      const count = employees.filter((employee) => employee.roles.includes(role)).length;
      return `<article class="role-card"><span class="type-chip">${escapeHTML(t(label))}</span><code>${escapeHTML(role)}</code>
        <strong>${count}</strong><small>${escapeHTML(t("assignedUsers"))}</small></article>`;
    }).join("")}</div>
    <h2 class="section-heading">${escapeHTML(t("users"))}</h2>
    ${employees.length ? `<div class="table-card"><table><thead><tr>
      <th>${escapeHTML(t("login"))}</th><th>${escapeHTML(t("name"))}</th><th>${escapeHTML(t("role"))}</th><th></th>
    </tr></thead><tbody>${employees.map((employee) => `<tr>
      <td class="user-login">${escapeHTML(employee.login)}</td><td>${escapeHTML(employee.displayName)}</td>
      <td><div class="role-chip-list">${employeeRoleLabels(employee.roles)}${employeeSectionLabels(employee.sections || [])}</div></td>
      <td class="user-actions">
        <button class="button button-outline" data-edit-employee-rights="${escapeHTML(employee.login)}">${escapeHTML(t("manageRights"))}</button>
        <button class="button button-danger" data-delete-employee="${escapeHTML(employee.login)}">${escapeHTML(t("deleteUser"))}</button>
      </td>
    </tr>`).join("")}</tbody></table></div>` : `<div class="empty-state">${escapeHTML(t("noUsers"))}</div>`}`;
  $("#sectionContent").addEventListener("click", async (event) => {
    const deleteButton = event.target.closest("[data-delete-employee]");
    if (deleteButton) {
      const employee = employees.find((item) => item.login === deleteButton.dataset.deleteEmployee);
      if (employee) await deleteEmployee(employee);
      return;
    }
    const button = event.target.closest("[data-edit-employee-rights]");
    if (!button) return;
    const employee = employees.find((item) => item.login === button.dataset.editEmployeeRights);
    if (employee) openEmployeeRights(employee);
  });
}

async function deleteEmployee(employee) {
  if (!confirm(`${t("confirmDeleteUser")} ${employee.displayName} (${employee.login})?`)) return;
  try {
    await request(`/api/admin/employees/${encodeURIComponent(employee.login)}`, { method: "DELETE" });
    showToast(t("userDeleted"));
    if (currentSection === "access") await renderAccessRights();
    else await renderUsers();
  } catch (error) {
    showToast(`${t("failed")}: ${error.message}`);
  }
}

async function renderAdministration() {
  const [routes, requiredDocuments, routeTypes, departments, documents] = await Promise.all([
    request("/api/admin/approval-routes"),
    request("/api/admin/required-documents"),
    state.documentTypes.length ? Promise.resolve(state.documentTypes) : request("/api/document-types"),
    state.departments.length ? Promise.resolve(state.departments) : request("/api/departments"),
    request("/api/documents?archive=true")
  ]);
  currentRoutes = routes;
  $("#sectionContent").innerHTML = `<h2 class="section-heading">${escapeHTML(t("routeTitle"))}</h2>
    <form id="routeForm" class="inline-form"><select name="typeId" required>${routeTypes.map((type) => `<option value="${type.id}">${escapeHTML(type.name)}</option>`).join("")}</select><input name="name" maxlength="200" required placeholder="${escapeHTML(t("routeTitle"))}"><textarea name="steps" rows="3" required aria-label="${escapeHTML(t("requiredRole"))}" placeholder='[{"order":1,"role":"vnb:legal-reviewer","required":true},{"order":2,"role":"vnb:compliance-reviewer","required":true}]'></textarea><button class="button button-primary">${escapeHTML(t("saveRoute"))}</button></form>
    ${currentRoutes.length ? `<div class="table-card"><table><thead><tr><th>${escapeHTML(t("type"))}</th><th>${escapeHTML(t("routeTitle"))}</th><th>${escapeHTML(t("step"))}</th><th>${escapeHTML(t("requiredRole"))}</th></tr></thead><tbody>${currentRoutes.map((route) => `<tr><td>${escapeHTML(route.type)}</td><td>${escapeHTML(route.name)}</td><td>${route.order ?? "—"}</td><td>${escapeHTML(route.login || route.role)}</td></tr>`).join("")}</tbody></table></div>` : ""}
    <h2 class="section-heading">${escapeHTML(t("requiredDocumentsTitle"))}</h2>
    <form id="requiredDocumentForm" class="inline-form">
      <select name="documentId" required aria-label="${escapeHTML(t("requiredDocument"))}"><option value="">${escapeHTML(t("requiredDocument"))}</option>${documents.map((doc) => `<option value="${doc.id}">${escapeHTML(doc.regNumber)} · ${escapeHTML(doc.title)}</option>`).join("")}</select>
      <select name="departmentId" aria-label="${escapeHTML(t("requiredAudience"))}"><option value="0">${escapeHTML(t("allEmployeesScope"))}</option>${departments.map((department) => `<option value="${department.id}">${escapeHTML(department.name)}</option>`).join("")}</select>
      <input name="jobTitle" maxlength="200" placeholder="${escapeHTML(t("jobTitle"))}">
      <button class="button button-primary">${escapeHTML(t("addRequirement"))}</button>
    </form>
    <div id="requiredDocumentsTable" class="table-card">${requiredDocuments.length ? `<table><thead><tr><th>${escapeHTML(t("requiredDocument"))}</th><th>${escapeHTML(t("requiredAudience"))}</th><th></th></tr></thead><tbody>${requiredDocuments.map((item) =>
      `<tr><td>${escapeHTML(item.number)} · ${escapeHTML(item.title)}</td><td>${escapeHTML(item.department || (item.jobTitle ? t("allDepartmentsScope") : t("allEmployeesScope")))}${item.jobTitle ? ` · ${escapeHTML(item.jobTitle)}` : ""}</td><td><button class="button button-outline" data-remove-required data-document-id="${item.documentId}" data-department-id="${item.departmentId || 0}" data-job-title="${escapeHTML(item.jobTitle || "")}">${escapeHTML(t("removeRequirement"))}</button></td></tr>`).join("")}</tbody></table>` : `<div class="empty-state">${escapeHTML(t("noRequirements"))}</div>`}</div>
    <h2 class="section-heading">${escapeHTML(t("employeeSync"))}</h2><p class="helper-text">${escapeHTML(t("employeeSyncHint"))}</p>
    <form id="employeeSyncForm" class="inline-form"><textarea name="employees" rows="4" required placeholder='[{"login":"person@bank.local","displayName":"Имя","email":"person@bank.local","department":"Служба комплаенс","jobTitle":"Специалист","isActive":true}]'></textarea><button class="button button-outline">${escapeHTML(t("employeeSync"))}</button></form>`;
  $("#routeForm").addEventListener("submit", async (event) => {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    try {
      const steps = JSON.parse(data.get("steps"));
      await request("/api/admin/approval-routes", { method: "POST", body: JSON.stringify({ typeId: Number(data.get("typeId")), name: data.get("name"), steps }) });
      showToast(t("saved")); await renderAdministration();
    } catch (error) { showToast(`${t("failed")}: ${error.message}`); }
  });
  $("#employeeSyncForm")?.addEventListener("submit", async (event) => {
    event.preventDefault();
    try {
      const employees = JSON.parse(new FormData(event.currentTarget).get("employees"));
      await request("/api/admin/employees/sync", { method: "POST", body: JSON.stringify(employees) });
      showToast(t("saved"));
    } catch (error) { showToast(`${t("failed")}: ${error.message}`); }
  });
  $("#requiredDocumentForm").addEventListener("submit", async (event) => {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    try {
      await request("/api/admin/required-documents", {
        method: "PUT",
        body: JSON.stringify({
          documentId: Number(data.get("documentId")),
          departmentId: Number(data.get("departmentId") || 0),
          jobTitle: data.get("jobTitle"),
          required: true
        })
      });
      showToast(t("saved"));
      await renderAdministration();
    } catch (error) {
      showToast(`${t("failed")}: ${error.message}`);
    }
  });
  $("#requiredDocumentsTable").addEventListener("click", async (event) => {
    const button = event.target.closest("[data-remove-required]");
    if (!button) return;
    try {
      await request("/api/admin/required-documents", {
        method: "PUT",
        body: JSON.stringify({
          documentId: Number(button.dataset.documentId),
          departmentId: Number(button.dataset.departmentId),
          jobTitle: button.dataset.jobTitle,
          required: false
        })
      });
      showToast(t("saved"));
      await renderAdministration();
    } catch (error) {
      showToast(`${t("failed")}: ${error.message}`);
    }
  });
}

function bindSectionActions() {
  $("#sectionContent").addEventListener("click", async (event) => {
    const openButton = event.target.closest("[data-open-section]");
    if (openButton) {
      showSection(openButton.dataset.openSection);
      return;
    }
    const row = event.target.closest("[data-open-document]");
    if (row) {
      const id = Number(row.dataset.openDocument);
      await showSection("register");
      loadDetails(id);
      return;
    }
    const decisionButton = event.target.closest("[data-decision]");
    if (decisionButton) {
      const decision = decisionButton.dataset.decision;
      const comment = decision === "approve" ? "" : window.prompt(t("decisionComment"));
      if (decision !== "approve" && !comment?.trim()) return;
      try {
        await request(`/api/documents/${decisionButton.dataset.id}/decisions`, {
          method: "POST", body: JSON.stringify({ decision, comment: comment || "" })
        });
        showToast(t("saved")); await showSection("approvals"); await loadDashboard();
      } catch (error) { showToast(`${t("failed")}: ${error.message}`); }
      return;
    }
    const acknowledgement = event.target.closest("[data-ack-id]");
    if (acknowledgement) {
      try {
        await request(`/api/documents/${acknowledgement.dataset.ackId}/acknowledge`, { method: "POST" });
        showToast(t("acknowledged")); await showSection("acknowledgements"); await loadDashboard();
      } catch (error) { showToast(`${t("failed")}: ${error.message}`); }
      return;
    }
    const readButton = event.target.closest("[data-notification-read]");
    if (readButton) {
      try {
        await request(`/api/notifications/${readButton.dataset.notificationRead}/read`, { method: "POST" });
        await showSection("notifications");
      } catch (error) { showToast(`${t("failed")}: ${error.message}`); }
    }
  });
}

function highlightSelected() {
  document.querySelectorAll("#documentRows tr[data-document-id]").forEach((row) => {
    row.classList.toggle("selected", Number(row.dataset.documentId) === state.selectedId);
  });
}

async function loadDetails(id) {
  state.selectedId = Number(id);
  highlightSelected();
  $("#detailPanel").innerHTML = `<div class="detail-placeholder"><span class="spinner"></span></div>`;
  try {
    const result = await request(`/api/documents/${id}`);
    let commentsResult;
    try {
      commentsResult = await request(`/api/documents/${id}/comments`);
    } catch (error) {
      commentsResult = { comments: [], error: error.message };
    }
    const comments = commentsResult.comments || [];
    const doc = result.document;
    const acknowledged = doc.status === "Действует" ? `<button class="button button-outline" id="acknowledgeButton">${escapeHTML(t("acknowledge"))}</button>` : "";
    const editable = ["Черновик", "На доработке", "На пересмотре"].includes(doc.status);
    const canChangeDocument = true;
    const files = result.files.map((file) => {
      const base = `/api/documents/${doc.id}/files/${file.id}`;
      const previewURL = file.mimeType === "application/pdf" ? `${base}?inline=true` : `${base}/preview`;
      const confidential = doc.accessLevel === "Конфиденциально";
      return `<div class="version-row"><span>${escapeHTML(file.name)} · ${escapeHTML(file.version)} · ${Math.ceil(file.size / 1024)} KB</span>
        <span class="file-actions"><a class="related-link" href="${escapeHTML(previewURL)}" target="_blank" rel="noopener noreferrer">${escapeHTML(t("preview"))}</a>
        ${confidential ? "" : `<a class="related-link" href="${escapeHTML(base)}">${escapeHTML(t("download"))}</a>`}</span></div>`;
    }).join("");
    const approvalActions = doc.status === "На согласовании" ? "" :
      doc.status === "Согласован" ? `<button class="button button-primary" id="registerApprovalButton">${escapeHTML(t("registerApproval"))}</button>` :
      editable && canChangeDocument ? `<button class="button button-primary" id="submitApprovalButton">${escapeHTML(t("submitApproval"))}</button>` : "";
    $("#detailPanel").innerHTML = `<div class="detail-content">
      <div class="detail-top"><span class="detail-type">${escapeHTML(doc.type)}</span><span class="status ${statusCSS(doc.status)}">${escapeHTML(statusLabel(doc.status))}</span></div>
      <h2 class="detail-title">${escapeHTML(doc.title)}</h2>
      <dl class="detail-meta">
        <dt>${escapeHTML(t("number"))}</dt><dd><strong>${escapeHTML(doc.regNumber)}, ${escapeHTML(t("version"))} ${escapeHTML(doc.version)}</strong></dd>
        <dt>${escapeHTML(t("approvalBody"))}</dt><dd>${escapeHTML(doc.approvalBody || t("notApproved"))}</dd>
        <dt>${escapeHTML(t("approvalDate"))}</dt><dd>${escapeHTML(dateText(doc.approvalDate))}</dd>
        <dt>${escapeHTML(t("effectiveDate"))}</dt><dd>${escapeHTML(dateText(doc.effectiveAt))}</dd>
        <dt>${escapeHTML(t("ownerLabel"))}</dt><dd>${escapeHTML(doc.owner)}</dd>
        <dt>${escapeHTML(t("nextReview"))}</dt><dd>${escapeHTML(dateText(doc.reviewAt))}</dd>
        <dt>${escapeHTML(t("access"))}</dt><dd>${escapeHTML(doc.accessLevel)}</dd>
        ${doc.summary ? `<dt>${escapeHTML(t("summary"))}</dt><dd class="summary">${escapeHTML(doc.summary)}</dd>` : ""}
      </dl>
      <div class="acknowledgement"><div class="acknowledgement-label"><span>${escapeHTML(t("acknowledgements"))}</span><strong>${result.acknowledgements.completed} / ${result.acknowledgements.required}${result.acknowledgements.required ? ` (${result.acknowledgements.percent}%)` : ""}</strong></div><div class="progress-track"><span class="progress-fill" data-percent="${Math.round(result.acknowledgements.percent / 10) * 10}"></span></div></div>
      <section class="detail-section"><h3>${escapeHTML(t("versions"))}</h3>
        ${result.versions.map((version) => `<div class="version-row"><span>${escapeHTML(version.version)} · ${escapeHTML(statusLabel(version.status))}</span><time>${escapeHTML(dateText(version.createdAt))}</time></div>`).join("")}
      </section>
      <section class="detail-section"><h3>${escapeHTML(t("files"))}</h3>
        ${files || `<span class="doc-subtitle">${escapeHTML(t("noFiles"))}</span>`}
        ${doc.accessLevel === "Конфиденциально" ? `<span class="doc-subtitle">${escapeHTML(t("confidentialDownloadBlocked"))}</span>` : ""}
        ${editable && canChangeDocument ? `<input type="file" id="documentFileInput" accept=".pdf,.docx" hidden><label class="form-field">${escapeHTML(t("category"))}<select id="fileCategory"><option>Основной документ</option><option>Приложение</option><option>Лист изменений</option><option>Выписка из решения</option></select></label><button class="button button-outline" id="uploadFileButton">${escapeHTML(t("uploadFile"))}</button>` : ""}
      </section>
      <section class="detail-section"><h3>${escapeHTML(t("related"))}</h3>
        ${result.relations.map((item) => `<span class="related-link">${escapeHTML(item.relationType)}: ${escapeHTML(item.regNumber)} ${escapeHTML(item.title)}</span>`).join("")}
        ${result.regulations.map((item) => `<span class="related-link">${escapeHTML(item.title)} ${escapeHTML(item.clause)}</span>`).join("")}
        ${!result.relations.length && !result.regulations.length ? `<span class="related-link">${escapeHTML(doc.keywords || doc.title)}</span>` : ""}
      </section>
      <section class="detail-section"><h3>${escapeHTML(t("comments"))}</h3>
        ${commentsResult.error ? `<p class="form-error">${escapeHTML(commentsResult.error)}</p>` : ""}
        ${comments.map((item) => `<div class="comment-row"><strong>${escapeHTML(item.author)}</strong><time>${escapeHTML(dateText(item.createdAt))}</time><p>${escapeHTML(item.text)}</p></div>`).join("")}
        ${commentsResult.error || comments.length ? "" : `<span class="doc-subtitle">${escapeHTML(t("noComments"))}</span>`}
      </section>
      <div class="detail-actions">
        ${approvalActions}
        ${acknowledged}
        ${["Действует", "На пересмотре", "Утратил силу"].includes(doc.status) && canChangeDocument ? `<button class="button button-outline" id="newVersionButton">${escapeHTML(t("newVersion"))}</button>` : ""}
        <button class="button button-outline" id="versionsButton">${escapeHTML(t("versionButton"))}</button>
        <button class="button button-primary" id="commentButton">${escapeHTML(t("comments"))}</button>
      </div>
    </div>`;
    $("#acknowledgeButton")?.addEventListener("click", () => confirmAcknowledgement(doc.id));
    $("#submitApprovalButton")?.addEventListener("click", async () => {
      try {
        await request(`/api/documents/${doc.id}/submit`, { method: "POST" });
        showToast(t("saved")); await loadDocuments(); await loadDetails(doc.id);
      } catch (error) { showToast(`${t("failed")}: ${error.message}`); }
    });
    $("#registerApprovalButton")?.addEventListener("click", () => {
      currentApprovalDocument = doc.id;
      $("#approvalForm").reset();
      $("#approvalError").textContent = "";
      $("#approvalDialog").showModal();
    });
    $("#uploadFileButton")?.addEventListener("click", () => $("#documentFileInput").click());
    $("#documentFileInput")?.addEventListener("change", (event) => uploadDocumentFile(doc.id, event.target.files[0]));
    $("#newVersionButton")?.addEventListener("click", () => createDocumentVersion(doc.id));
    $("#versionsButton")?.addEventListener("click", () => $("#detailPanel").querySelector(".detail-section")?.scrollIntoView({ behavior: "smooth" }));
    $("#commentButton")?.addEventListener("click", () => {
      currentCommentDocument = doc.id;
      $("#commentText").value = "";
      $("#commentError").textContent = "";
      $("#commentDialog").showModal();
    });
  } catch (error) {
    $("#detailPanel").innerHTML = `<div class="detail-placeholder"><h2>${escapeHTML(t("genericError"))}</h2><p>${escapeHTML(error.message)}</p></div>`;
    console.error(error);
  }
}

async function confirmAcknowledgement(id) {
  try {
    await request(`/api/documents/${id}/acknowledge`, {
      method: "POST"
    });
    showToast(t("acknowledged"));
    await loadDashboard();
    await loadDetails(id);
  } catch (error) {
    showToast(`${t("acknowledgeError")} ${error.message}`);
  }
}

async function uploadDocumentFile(id, file) {
  if (!file) return;
  const form = new FormData();
  form.append("file", file);
  form.append("category", $("#fileCategory").value);
  form.append("language", state.language);
  try {
    await request(`/api/documents/${id}/files`, { method: "POST", body: form });
    showToast(t("saved"));
    await loadDetails(id);
  } catch (error) {
    showToast(`${t("failed")}: ${error.message}`);
  }
}

async function createDocumentVersion(id) {
  const fullRevision = window.confirm(t("newVersion"));
  try {
    await request(`/api/documents/${id}/versions`, {
      method: "POST",
      body: JSON.stringify({ fullRevision })
    });
    showToast(t("saved"));
    await loadDocuments();
    await loadDetails(id);
  } catch (error) {
    showToast(`${t("failed")}: ${error.message}`);
  }
}

function showToast(message) {
  const toast = $("#toast");
  toast.textContent = message;
  toast.classList.add("visible");
  clearTimeout(showToast.timer);
  showToast.timer = setTimeout(() => toast.classList.remove("visible"), 3500);
}

function closeDialog() {
  $("#newDocumentDialog").close();
  $("#formError").textContent = "";
}

function bindRegisterControls() {
  $("#documentRows").addEventListener("click", (event) => {
    const row = event.target.closest("tr[data-document-id]");
    if (row) loadDetails(row.dataset.documentId);
  });
  $("#searchInput").addEventListener("input", () => {
    clearTimeout(state.searchTimer);
    state.searchTimer = setTimeout(loadDocuments, 250);
  });
  ["typeFilter", "statusFilter", "ownerFilter", "dateFilter", "archiveToggle"].forEach((id) =>
    $(`#${id}`).addEventListener("change", loadDocuments));
  $("#resetFilters").addEventListener("click", () => {
    $("#searchInput").value = "";
    $("#typeFilter").value = "";
    $("#ownerFilter").value = "";
    $("#statusFilter").value = "";
    $("#dateFilter").value = "";
    $("#archiveToggle").checked = false;
    loadDocuments();
  });
}

$("#languageSelect").addEventListener("change", (event) => {
  state.language = event.target.value;
  localize();
  setTheme(document.documentElement.dataset.theme);
  $("#font-size-control").setAttribute("aria-label", t("fontSize"));
  $("#decreaseFontSize").setAttribute("aria-label", t("smallerText"));
  $("#decreaseFontSize").title = t("smallerText");
  $("#increaseFontSize").setAttribute("aria-label", t("largerText"));
  $("#increaseFontSize").title = t("largerText");
  setFontScale(state.fontScale);
});
$("#decreaseFontSize").addEventListener("click", () => setFontScale(state.fontScale - fontScaleStep));
$("#increaseFontSize").addEventListener("click", () => setFontScale(state.fontScale + fontScaleStep));
$("#resetFontSize").addEventListener("click", () => setFontScale(defaultFontScale));
$("#themeToggle").addEventListener("click", () => {
  setTheme(document.documentElement.dataset.theme === "dark" ? "light" : "dark");
});
$("#documentRows") && bindRegisterControls();
document.querySelectorAll(".navigation .nav-link").forEach((link) => {
  link.addEventListener("click", (event) => {
    if (link.matches("[data-nav-group-toggle]")) {
      event.preventDefault();
      const submenu = $("#primaryNavSubmenu");
      const expanded = link.getAttribute("aria-expanded") === "true";
      const hasSubmenuItems = [...submenu.querySelectorAll(".nav-link")].some((item) => !item.hidden);
      const collapseSubmenu = event.target.closest(".nav-chevron") && expanded;
      const nextExpanded = hasSubmenuItems && !collapseSubmenu;
      link.setAttribute("aria-expanded", String(nextExpanded));
      submenu.hidden = !nextExpanded;
      if (hasSection("home")) showSection("home");
      return;
    }
    const section = sectionForHash(link.getAttribute("href"));
    if (section !== "register" || currentSection !== "register") {
      event.preventDefault();
      showSection(section);
    } else {
      event.preventDefault();
      showSection("register");
    }
  });
});
$("#notificationsButton").addEventListener("click", () => showSection("notifications"));
$("#importButton").addEventListener("click", () => $("#importFileInput").click());
$("#importFileInput").addEventListener("change", async (event) => {
  const file = event.target.files[0];
  if (!file) return;
  const form = new FormData();
  form.append("file", file);
  try {
    const result = await request("/api/import", { method: "POST", body: form });
    showToast(`${t("saved")}: ${result.imported}`);
    await showSection("register");
  } catch (error) {
    showToast(`${t("failed")}: ${error.message}`);
  } finally {
    event.target.value = "";
  }
});
$("#newDocumentButton").addEventListener("click", async () => {
  await loadOptions();
  $("#newDocumentDialog").showModal();
});
$("#closeNewEmployeeDialog").addEventListener("click", () => $("#newEmployeeDialog").close());
$("#cancelNewEmployeeDialog").addEventListener("click", () => $("#newEmployeeDialog").close());
$("#newEmployeeForm").addEventListener("submit", async (event) => {
  event.preventDefault();
  const form = Object.fromEntries(new FormData(event.currentTarget).entries());
  form.sections = [...$("#newEmployeeSectionOptions").querySelectorAll('input[name="sections"]:checked')]
    .map((input) => input.value);
  try {
    await request("/api/admin/employees", { method: "POST", body: JSON.stringify(form) });
    $("#newEmployeeDialog").close();
    event.currentTarget.reset();
    showToast(t("saved"));
    await renderUsers();
  } catch (error) {
    $("#employeeCreateError").textContent = error.message;
  }
});
$("#closeEmployeeRightsDialog").addEventListener("click", () => $("#employeeRightsDialog").close());
$("#cancelEmployeeRightsDialog").addEventListener("click", () => $("#employeeRightsDialog").close());
$("#employeeRightsForm").addEventListener("submit", async (event) => {
  event.preventDefault();
  const login = $("#employeeRightsLogin").value;
  const roles = [...$("#employeeRoleOptions").querySelectorAll('input[name="roles"]:checked')].map((input) => input.value);
  const sections = [...$("#employeeSectionOptions").querySelectorAll('input[name="sections"]:checked')]
    .map((input) => input.value);
  try {
    await request(`/api/admin/employees/${encodeURIComponent(login)}/roles`, {
      method: "PUT",
      body: JSON.stringify({ roles, sections })
    });
    $("#employeeRightsDialog").close();
    showToast(t("saved"));
    if (currentSection === "access") await renderAccessRights();
    else await renderUsers();
  } catch (error) {
    showToast(`${t("failed")}: ${error.message}`);
  }
});
$("#closeDialog").addEventListener("click", closeDialog);
$("#cancelDialog").addEventListener("click", closeDialog);
$("#closeApprovalDialog").addEventListener("click", () => $("#approvalDialog").close());
$("#cancelApprovalDialog").addEventListener("click", () => $("#approvalDialog").close());
$("#closeCommentDialog").addEventListener("click", () => $("#commentDialog").close());
$("#cancelCommentDialog").addEventListener("click", () => $("#commentDialog").close());
$("#commentForm").addEventListener("submit", async (event) => {
  event.preventDefault();
  if (!currentCommentDocument) return;
  const text = $("#commentText").value.trim();
  if (!text) {
    $("#commentError").textContent = t("commentError");
    return;
  }
  try {
    await request(`/api/documents/${currentCommentDocument}/comments`, {
      method: "POST",
      body: JSON.stringify({ text })
    });
    $("#commentDialog").close();
    showToast(t("commentSent"));
    await loadDetails(currentCommentDocument);
  } catch (error) {
    $("#commentError").textContent = `${t("commentError")}: ${error.message}`;
  }
});
$("#approvalForm").addEventListener("submit", async (event) => {
  event.preventDefault();
  if (!currentApprovalDocument) return;
  const data = Object.fromEntries(new FormData(event.currentTarget).entries());
  data.reviewIntervalMonths = Number(data.reviewIntervalMonths);
  try {
    await request(`/api/documents/${currentApprovalDocument}/approve`, { method: "POST", body: JSON.stringify(data) });
    $("#approvalDialog").close();
    showToast(t("saved"));
    await loadDocuments();
    await loadDetails(currentApprovalDocument);
  } catch (error) {
    $("#approvalError").textContent = error.message;
  }
});
$("#newDocumentForm").addEventListener("submit", async (event) => {
  event.preventDefault();
  const formElement = event.currentTarget;
  const form = new FormData(formElement);
  const input = Object.fromEntries(form.entries());
  input.typeId = Number(input.typeId);
  input.departmentId = Number(input.departmentId);
  try {
    const result = await request("/api/documents", { method: "POST", body: JSON.stringify(input) });
    closeDialog();
    formElement.reset();
    showToast(t("draftCreated"));
    await loadDocuments();
    await loadDashboard();
    loadDetails(result.id);
  } catch (error) {
    $("#formError").textContent = `${t("formError")} ${error.message}`;
  }
});

let initialTheme = "light";
try {
  initialTheme = localStorage.getItem("vnb-theme") || "light";
} catch (error) {
  console.warn("Could not read saved theme preference:", error);
}
setTheme(initialTheme);
let initialFontScale = defaultFontScale;
try {
  const savedFontScale = Number(localStorage.getItem("vnb-font-scale"));
  if (Number.isFinite(savedFontScale) && savedFontScale >= minFontScale && savedFontScale <= maxFontScale) {
    initialFontScale = savedFontScale;
  }
} catch (error) {
  console.warn("Could not read saved font size preference:", error);
}
setFontScale(initialFontScale, false);
async function initializeApp() {
  try {
    const auth = await request("/api/auth/mode");
    localAuthMode = auth.mode === "local";
    const user = await request("/api/auth/me");
    state.login = user.login;
    state.roles = Array.isArray(user.roles) ? user.roles : [];
    state.sections = Array.isArray(user.sections) ? user.sections : [];
    applySectionPermissions();
    if (localAuthMode) {
      $("#currentUserName").textContent = user.login;
      $("#currentUserAvatar").textContent = [...user.login].slice(0, 2).join("").toUpperCase();
      $("#logoutButton").hidden = false;
    }
    document.body.classList.remove("auth-pending");
    renderPlaceholder();
    const initialSection = hasSection("register")
      ? "register"
      : managedSections.find(([section]) => hasSection(section))?.[0];
    if (initialSection) {
      await showSection(initialSection);
    } else {
      $(".detail-panel").hidden = true;
      $(".workspace").innerHTML = `<div class="empty-state">${escapeHTML(t("accessDenied"))}</div>`;
    }
  } catch (error) {
    if (error.message.startsWith("требуется вход") || error.message.startsWith("401")) {
      location.replace("/login.html");
      return;
    }
    document.body.classList.remove("auth-pending");
    showToast(`${t("failed")}: ${error.message}`);
  }
}
initializeApp();
$("#logoutButton").addEventListener("click", async () => {
  try {
    await request("/api/auth/logout", { method: "POST", body: "{}" });
    location.replace("/login.html");
  } catch (error) {
    showToast(`${t("failed")}: ${error.message}`);
  }
});

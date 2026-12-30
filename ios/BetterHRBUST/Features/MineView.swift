import SwiftUI
import UniformTypeIdentifiers

struct MineView: View {
    @EnvironmentObject var app: AppState
    @EnvironmentObject var atrust: ATrustClient

    @State private var showLogout = false
    @State private var showClearCache = false
    @State private var showPortableBackup = false
    @State private var showATrust = false
    @State private var showAISettings = false
    @State private var showUpdateDialog = false
    @State private var checkingUpdate = false
    @State private var updateStatus = ""
    @State private var selectedNotice: NoticeItem?

    private let currentVersion = "2.3.0"

    var body: some View {
        VStack(spacing: 0) {
            AppStatusBannerBar()
            List {
            if !app.syncBannerText.isEmpty {
                Section {
                    Label(app.syncBannerText, systemImage: app.syncBannerIsError ? "exclamationmark.triangle.fill" : "checkmark.circle.fill")
                        .font(.subheadline.weight(.medium))
                        .foregroundStyle(app.syncBannerIsError ? .red : AppTheme.emerald)
                }
            }

            // 1. Profile Header
            Section {
                Button {
                    app.openSecondary(.profile)
                } label: {
                    HStack(spacing: 14) {
                        Image("Mascot")
                            .resizable()
                            .scaledToFit()
                            .frame(width: 56, height: 56)
                            .clipShape(Circle())
                            .background(AppTheme.brand.opacity(0.12), in: Circle())
                        VStack(alignment: .leading, spacing: 4) {
                            HStack(spacing: 6) {
                                Text(app.realName.isEmpty ? "查看学籍档案" : app.realName)
                                    .font(.headline)
                                    .foregroundStyle(.primary)
                                if !app.profile.grade.isEmpty {
                                    StatusPill(text: "\(app.profile.grade)级", color: AppTheme.brand)
                                }
                            }
                            Text(profileSubtitle)
                                .font(.caption)
                                .foregroundStyle(.secondary)
                                .lineLimit(1)
                        }
                        Spacer()
                        Image(systemName: "chevron.right")
                            .font(.caption.weight(.semibold))
                            .foregroundStyle(.tertiary)
                    }
                    .padding(.vertical, 4)
                }
            }

            // 2. Academic Notices Preview
            Section {
                if app.notices.isEmpty {
                    Text("暂无教务通知")
                        .font(.subheadline)
                        .foregroundStyle(.secondary)
                } else {
                    ForEach(app.notices.prefix(2)) { notice in
                        Button {
                            selectedNotice = notice
                        } label: {
                            HStack {
                                VStack(alignment: .leading, spacing: 2) {
                                    Text(notice.title)
                                        .font(.subheadline)
                                        .foregroundStyle(.primary)
                                        .lineLimit(1)
                                    if !notice.date.isEmpty {
                                        Text(notice.date)
                                            .font(.caption2)
                                            .foregroundStyle(.secondary)
                                    }
                                }
                                Spacer()
                                Image(systemName: "chevron.right")
                                    .font(.caption2)
                                    .foregroundStyle(.tertiary)
                            }
                        }
                    }
                }
            } header: {
                HStack {
                    Text("教务通知")
                    Spacer()
                    Button("全部 (\(app.notices.count))") {
                        app.openSecondary(.portalAllNotices)
                    }
                    .font(.caption.weight(.semibold))
                    .textCase(nil)
                }
            }

            // 3. Tools
            Section("教务工具") {
                toolRow("教学评价助手", subtitle: "一键完成期末教学质量评价", icon: "star.bubble.fill", tint: .orange) {
                    app.openSecondary(.evaluation)
                }
                toolRow("选课中心", subtitle: "选课查询、余量刷新与状态提醒", icon: "checklist.checked", tint: AppTheme.brand) {
                    app.openSecondary(.elective)
                }
                toolRow("资料查找", subtitle: "检索历年试卷与课程学习资料", icon: "folder.fill", tint: .teal) {
                    app.openSecondary(.resources)
                }
                toolRow("教务资料", subtitle: "资料下载、常用资料与机构制度", icon: "books.vertical.fill", tint: .indigo) {
                    app.openSecondary(.portalFiles)
                }
                toolRow("教务源站", subtitle: "完整进入教务在线原站", icon: "globe", tint: .blue) {
                    app.webTarget = WebContainerTarget(url: app.resolvedBaseUrl() + "index_new.jsp", title: "教务原站")
                }
                toolRow("教务原生功能", subtitle: "选课、等级考试报名、重修报名与修改密码", icon: "arrow.up.right.square.fill", tint: AppTheme.brand) {
                    app.openSecondary(.nativeEntries)
                }
                toolRow(
                    "AI 模型设置",
                    subtitle: app.aiKeyConfigured ? "已配置 \(app.aiSettings.model) · 用于 AI 助手对话" : "未配置 · 填入 DeepSeek API Key 后开启在线对话",
                    icon: "sparkles",
                    tint: .purple
                ) {
                    showAISettings = true
                }
            }

            // 4. Appearance
            Section("外观与提醒") {
                Picker("深浅色主题", selection: $app.appearance) {
                    ForEach(AppearanceMode.allCases) { Text($0.title).tag($0) }
                }
                .pickerStyle(.segmented)
                Toggle(isOn: $app.powerSaving) {
                    VStack(alignment: .leading, spacing: 2) {
                        Text("节能模式")
                        Text("关闭高级材质效果").font(.caption).foregroundStyle(.secondary)
                    }
                }
            }

            // 5. Account & Data
            Section("账号与数据") {
                toolRow("本地备份", subtitle: "迁移手动课程和外观", icon: "archivebox", tint: AppTheme.brand) {
                    showPortableBackup = true
                }

                Button {
                    showClearCache = true
                } label: {
                    labelRow("清理离线缓存", subtitle: "课表、成绩和考试等缓存保存在本机", icon: "trash", tint: .orange)
                }
                toolRow("意见反馈", subtitle: "提交使用中遇到的问题、建议或数据偏差", icon: "bubble.left.and.exclamationmark.bubble.right.fill", tint: .teal) {
                    app.openSecondary(.feedback)
                }
                toolRow("校外访问（aTrust）", subtitle: connectionSubtitle, icon: "lock.shield.fill", tint: atrust.status.connected ? AppTheme.emerald : .blue) {
                    showATrust = true
                }
                Button {
                    app.isLoggedIn = false
                    app.sessionExpired = true
                } label: {
                    labelRow("重新登录", subtitle: "重新认证教务会话", icon: "arrow.triangle.2.circlepath", tint: AppTheme.brand)
                }
                Button(role: .destructive) {
                    showLogout = true
                } label: {
                    labelRow("退出登录", subtitle: "清除会话并返回登录页", icon: "rectangle.portrait.and.arrow.right", tint: .red)
                }
            }

            // 6. About & Update
            Section("关于与更新") {
                HStack {
                    VStack(alignment: .leading, spacing: 2) {
                        Text("版本更新")
                        Text("当前版本 v\(currentVersion)")
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    }
                    Spacer()
                    if checkingUpdate {
                        ProgressView().controlSize(.small)
                    } else {
                        Button(updateStatus.isEmpty ? "检查更新" : updateStatus) {
                            Task { await performUpdateCheck() }
                        }
                        .font(.subheadline.weight(.medium))
                    }
                }

                if let info = app.updateInfo, !info.version.isEmpty {
                    Button {
                        showUpdateDialog = true
                    } label: {
                        TintedCard(tint: .orange, padding: 12, cornerRadius: 14) {
                            HStack {
                                VStack(alignment: .leading, spacing: 2) {
                                    Text("发现新版本 \(info.version)")
                                        .font(.subheadline.weight(.semibold))
                                        .foregroundStyle(.primary)
                                    Text("点击查看更新说明")
                                        .font(.caption)
                                        .foregroundStyle(.secondary)
                                }
                                Spacer()
                                Text("查看").font(.caption.weight(.bold)).foregroundStyle(.orange)
                            }
                        }
                    }
                    .buttonStyle(.plain)
                    .listRowInsets(EdgeInsets(top: 6, leading: 16, bottom: 6, trailing: 16))
                }

                toolRow("功能导览", subtitle: "快速了解应用主要功能", icon: "map.fill", tint: .blue) {
                    app.showGuide = true
                    app.guideStep = 0
                }
                toolRow("开源清单与许可声明", subtitle: "MIT License · 查看第三方开源组件与协议", icon: "doc.text.fill", tint: .secondary) {
                    app.openSecondary(.licenses)
                }
            }
        }
        .listStyle(.insetGrouped)
        .adaptiveListReadableMargins(maxWidth: 820, compactBottom: 108, regularBottom: 28)
        }
        .background(Color(.systemGroupedBackground))
        .navigationTitle("我的")
        .navigationBarTitleDisplayMode(.inline)
        .refreshable {
            await app.syncAll(manual: true)
        }
        .toolbar {
            ToolbarItem(placement: .topBarTrailing) {
                Button {
                    Task { await app.syncAll(manual: true) }
                } label: {
                    if app.isSyncing {
                        ProgressView().controlSize(.small)
                    } else {
                        Image(systemName: "arrow.clockwise")
                    }
                }
                .accessibilityLabel("手动刷新教务数据")
            }
        }
        .alert("退出登录", isPresented: $showLogout) {
            Button("确定退出", role: .destructive) { Task { await app.logout() } }
            Button("取消", role: .cancel) {}
        } message: {
            Text("确定退出当前账号并返回登录页？")
        }
        .alert("清理离线缓存", isPresented: $showClearCache) {
            Button("清理", role: .destructive) {
                CacheStore.clearAcademic()
                #if DEBUG
                if app.isDemoMode { app.enterDemo(skipGuide: true) }
                #endif
            }
            Button("取消", role: .cancel) {}
        } message: {
            Text("将清理本机保存的课表、成绩、考试和通知缓存。")
        }
        .sheet(isPresented: $showPortableBackup) {
            PortableBackupSheet()
        }
        .sheet(isPresented: $showATrust) {
            ATrustSettingsSheet()
        }
        .sheet(isPresented: $showAISettings) {
            AISettingsSheet()
        }
        .sheet(item: $selectedNotice) { notice in
            NoticeDetailSheet(notice: notice)
        }
        .sheet(isPresented: $showUpdateDialog) {
            if let info = app.updateInfo {
                UpdateSheet(info: info, currentVersion: currentVersion)
            }
        }
        .onChange(of: app.appearance) { _, _ in app.persistPreferences() }
        .onChange(of: app.powerSaving) { _, _ in app.persistPreferences() }
    }

    private var profileSubtitle: String {
        let base = app.profile.studentNumber.ifEmpty(app.username)
        let tail = app.profile.major.ifEmpty(app.profile.college)
        if base.isEmpty && tail.isEmpty { return "点击查看详细学籍信息" }
        return [base, tail].filter { !$0.isEmpty }.joined(separator: " · ")
    }

    private var connectionSubtitle: String {
        switch app.connectionMode {
        case .direct:
            return "校园网直连 · 校外可切换 aTrust"
        case .atrust:
            return atrust.status.connected ? "校外 aTrust · 已连接" : "校外 aTrust · 未连接，点击管理"
        case .custom:
            return "自定义地址 · \(app.customBaseUrl)"
        }
    }

    private func toolRow(_ title: String, subtitle: String, icon: String, tint: Color, action: @escaping () -> Void) -> some View {
        Button(action: action) {
            HStack(spacing: 12) {
                IconTile(systemImage: icon, tint: tint, size: 34)
                VStack(alignment: .leading, spacing: 2) {
                    Text(title).font(.subheadline.weight(.medium)).foregroundStyle(.primary)
                    Text(subtitle).font(.caption).foregroundStyle(.secondary).lineLimit(2)
                }
                Spacer()
                Image(systemName: "chevron.right").font(.caption2.weight(.semibold)).foregroundStyle(.tertiary)
            }
            .padding(.vertical, 2)
        }
    }

    private func labelRow(_ title: String, subtitle: String, icon: String, tint: Color) -> some View {
        HStack(spacing: 12) {
            IconTile(systemImage: icon, tint: tint, size: 34)
            VStack(alignment: .leading, spacing: 2) {
                Text(title).font(.subheadline.weight(.medium)).foregroundStyle(tint == .red ? .red : .primary)
                Text(subtitle).font(.caption).foregroundStyle(.secondary).lineLimit(2)
            }
        }
        .padding(.vertical, 2)
    }

    private func performUpdateCheck() async {
        checkingUpdate = true
        updateStatus = ""
        defer { checkingUpdate = false }
        await app.checkUpdate()
        if let info = app.updateInfo, !info.version.isEmpty {
            updateStatus = "发现 \(info.version)"
            showUpdateDialog = true
        } else {
            updateStatus = "已是最新"
        }
    }
}

struct ATrustSettingsSheet: View {
    @EnvironmentObject var app: AppState
    @EnvironmentObject var atrust: ATrustClient
    @Environment(\.dismiss) private var dismiss
    @State private var checking = false
    @State private var showBrowser = false

    var body: some View {
        NavigationStack {
            Form {
                Section("当前状态") {
                    LabeledContent("连接模式", value: app.connectionMode.title)
                    LabeledContent("aTrust 通道", value: atrust.status.connected ? "已连接" : "未连接")
                    if !atrust.status.message.isEmpty {
                        Text(atrust.status.message)
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    }
                }
                Section("操作") {
                    if !atrust.status.connected {
                        Button("连接 aTrust（内置浏览器）") {
                            showBrowser = true
                        }
                    }
                    Button {
                        checking = true
                        Task {
                            _ = await atrust.checkOnline()
                            checking = false
                        }
                    } label: {
                        HStack {
                            Text(checking ? "正在检测…" : "检测在线状态")
                            Spacer()
                            if checking { ProgressView().controlSize(.small) }
                        }
                    }
                    if atrust.status.connected {
                        Button("断开 aTrust", role: .destructive) {
                            Task { await atrust.logout() }
                        }
                    }
                    Button("前往登录页连接 / 切换") {
                        dismiss()
                        app.connectionMode = .atrust
                        app.isLoggedIn = false
                    }
                }
            }
            .navigationTitle("校外访问（aTrust）")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .confirmationAction) {
                    Button("完成") { dismiss() }
                }
            }
            .sheet(isPresented: $showBrowser) {
                ATrustBrowserView(onConnected: {
                    app.applyConnectionMode(.atrust)
                })
            }
        }
        .presentationDetents([.medium])
        .adaptiveSheetSizing(.form)
    }
}

struct UpdateSheet: View {
    @Environment(\.dismiss) private var dismiss
    let info: ReleaseInfo
    let currentVersion: String

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 14) {
                    HStack {
                        VStack(alignment: .leading, spacing: 2) {
                            Text("发现新版本 \(info.version)").font(.title3.bold())
                            Text("当前版本 v\(currentVersion)").font(.caption).foregroundStyle(.secondary)
                        }
                        Spacer()
                        StatusPill(text: "可更新", color: AppTheme.emerald)
                    }
                    Divider()
                    Text(info.notes.isEmpty ? "该版本未提供更新说明，可前往 Release 页面查看详情。" : info.notes)
                        .font(.body)
                        .textSelection(.enabled)
                    if let url = URL(string: info.htmlUrl) {
                        Link(destination: url) {
                            Label("前往下载 / Release 页面", systemImage: "arrow.down.circle.fill")
                                .frame(maxWidth: .infinity)
                        }
                        .buttonStyle(.borderedProminent)
                        .padding(.top, 8)
                    }
                }
                .padding()
                .frame(maxWidth: .infinity, alignment: .leading)
            }
            .navigationTitle("版本更新")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .confirmationAction) {
                    Button("稍后") { dismiss() }
                }
            }
        }
        .presentationDetents([.medium, .large])
        .adaptiveSheetSizing(.form)
    }
}

private struct BackupDocument: FileDocument {
    static var readableContentTypes: [UTType] { [.json] }
    var data: Data
    init(data: Data = Data()) { self.data = data }
    init(configuration: ReadConfiguration) throws {
        guard let data = configuration.file.regularFileContents, data.count <= PortableBackup.maxBytes else { throw PortableBackup.Invalid.size }
        self.data = data
    }
    func fileWrapper(configuration: WriteConfiguration) throws -> FileWrapper { FileWrapper(regularFileWithContents: data) }
}

private struct PortableBackupSheet: View {
    @EnvironmentObject var app: AppState
    @Environment(\.dismiss) var dismiss
    @State private var includeCourses = false
    @State private var includeAppearance = false
    @State private var exporting = false
    @State private var importing = false
    @State private var document = BackupDocument()
    @State private var backup: PortableBackup.File?
    @State private var preview: PortableBackup.Plan?
    @State private var expected: TimetableAcademicScope?
    @State private var message = ""
    @State private var previewError = ""

    private func snapshot() throws -> (TimetableAcademicScope, String, [PortableBackup.Course]) {
        guard let scope = app.timetableEditingScope,
              let semester = SchoolCalendar.normalizeSemesterId(year: scope.year, term: scope.term) else {
            throw PortableBackup.Invalid.term
        }
        let courses = try PortableBackup.courseRows(app.overrides.customCourses, teachingWeeks: app.semesterTotalWeeks)
        return (scope, semester, courses)
    }
    var body: some View {
        NavigationStack {
            Form {
                Section {
                    Toggle("本学期手动课程", isOn: $includeCourses).disabled(app.timetableEditingScope == nil)
                    if app.timetableEditingScope == nil { Text("同步完整课表后可选").font(.caption).foregroundStyle(.secondary) }
                    Toggle("外观模式", isOn: $includeAppearance)
                    Button("导出所选内容") {
                        do {
                            let current = try includeCourses ? snapshot() : nil
                            document = BackupDocument(data: try PortableBackup.encode(.init(
                                semester: current?.1, courses: current?.2, appearance: includeAppearance ? app.appearance.rawValue : nil)))
                            exporting = true
                        } catch { message = error.localizedDescription }
                    }.disabled(!includeCourses && !includeAppearance).frame(minHeight: 44)
                } header: {Text("选择备份内容")} footer: {
                    Text("文件只存入你选择的位置，不包含教务账号、密码、AI Key 或成绩。手动课程的地点、教师、备注会记录在明文 JSON 中。")
                }
                Section {
                    Button("读取备份文件") { importing = true }.frame(minHeight: 44)
                    if let backup {
                        if let courses = backup.courses {
                            Text("学期 \(backup.semester ?? "") · \(courses.count) 项手动课程")
                            if let preview {
                                Text("新增 \(preview.added.count) 项，跳过重复 \(preview.duplicates) 项。现有课程不删除。").font(.subheadline)
                                Button("恢复手动课程") { restoreCourses(backup) }
                                    .disabled(preview.added.isEmpty || expected != app.timetableEditingScope).frame(minHeight: 44)
                            } else { Text(previewError).foregroundStyle(.red).font(.subheadline) }
                        }
                        if let mode = backup.appearance, let appearance = AppearanceMode(rawValue: mode) {
                            Text("外观：\(appearance.title)")
                            Button("应用此外观") {
                                app.appearance = appearance
                                app.persistPreferences()
                                message = "外观已恢复。"
                            }.frame(minHeight: 44)
                        }
                        Button("取消预览", role: .cancel) { self.backup = nil; preview = nil; expected = nil }
                    }
                } header: {Text("从文件恢复")}
                if !message.isEmpty { Section {Text(message).font(.footnote).foregroundStyle(.secondary)} }
            }
            .navigationTitle("本地备份")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar { ToolbarItem(placement: .confirmationAction) { Button("关闭") { dismiss() } } }
            .fileExporter(isPresented: $exporting, document: document, contentType: .json, defaultFilename: "BetterHRBUST-local-backup") {
                switch $0 {
                case .success: message = "备份文件已保存。"
                case .failure(let error): message = error.localizedDescription
                }
            }
            .fileImporter(isPresented: $importing, allowedContentTypes: [.json]) { result in
                backup = nil; preview = nil; expected = nil; previewError = ""; message = ""
                do {
                    let url = try result.get()
                    let accessed = url.startAccessingSecurityScopedResource()
                    defer { if accessed { url.stopAccessingSecurityScopedResource() } }
                    let handle = try FileHandle(forReadingFrom: url)
                    defer {try? handle.close()}
                    let data = try handle.read(upToCount: PortableBackup.maxBytes+1) ?? Data()
                    let file = try PortableBackup.decode(data)
                    backup = file
                    if file.courses != nil {
                        do {
                            let current = try snapshot()
                            preview = try PortableBackup.plan(file,currentTerm: current.1,current: current.2)
                            expected = current.0
                        } catch {previewError = error.localizedDescription}
                    }
                } catch { message = "无法读取备份：" + error.localizedDescription }
            }
        }
    }
    private func restoreCourses(_ file: PortableBackup.File) {
        do {
            let current = try snapshot()
            guard current.0 == expected else {throw PortableBackup.Invalid.term}
            let plan = try PortableBackup.plan(file,currentTerm: current.1,current: current.2)
            if !plan.added.isEmpty {
                let new = plan.added.map(PortableBackup.makeEntry)
                guard app.updateTimetableOverrides(expected: current.0, {$0.customCourses.append(contentsOf: new)}) else {
                    message = app.lastError;return
                }
            }
            message = "已恢复 \(plan.added.count) 项，跳过重复 \(plan.duplicates) 项。"
            let updated = try snapshot()
            preview = try PortableBackup.plan(file,currentTerm: updated.1,current: updated.2)
            expected = updated.0
        } catch { message = error.localizedDescription }
    }
}

import Foundation

// No real network, keychain, user defaults, SwiftUI, or user data are accessed.
enum CharsetDecoder { static let gbk = String.Encoding.utf8 }
enum AcademicHttpClient {
    static func normalizeBaseUrlOrNull(_ value: String) -> String? { value.hasPrefix("https://") ? value : nil }
    static func isOfficialBase(_ value: String) -> Bool { value == "https://official.invalid" }
    static func isATrustBase(_ value: String) -> Bool { value == "https://atrust.invalid" }
}
enum KeychainStore {
    static func set(_ value: String, account: String) {}
    static func delete(_ account: String) {}
}
enum PreferenceStore {
    static func bool(_ key: String) -> Bool { false }
    static func set(_ value: Bool, key: String) {}
}

// __CACHE__

@MainActor final class FixtureHTTP {
    var account = "sample-a"
    var sid: String { account == "sample-a" ? "101" : "102" }
    var year = "46"
    var term = "2"
    var baseRows = 12
    var completeExamHistory = false
    var officialLocation: String?
    var holdNextBase = false
    var waiting: CheckedContinuation<Void, Never>?
    var holdNextScores = false
    var waitingScore: CheckedContinuation<Void, Never>?
    var holdNextEvaluation = false
    var waitingEvaluation: CheckedContinuation<Void, Never>?
    func releaseEvaluation() { waitingEvaluation?.resume(); waitingEvaluation = nil }
    func setBaseUrl(_ url: String) {}
    func releaseScores() { waitingScore?.resume(); waitingScore = nil }
    var calls: [String] = []
    func login(username: String, password: String, captcha: String) async throws -> String {
        account = username
        return "<html>ok</html>"
    }
    func logout() async {}
    func get(_ path: String, preferred: String.Encoding, sessionSensitive: Bool = true) async throws -> String {
        calls.append(path)
        if path == "showPersonalInfo.do" {
            return "<table class='form'><tr><th>用户名</th><td>\(account)</td><th>真实姓名</th><td>合成测试</td></tr></table>"
        }
        if path.contains("currcourse") {
            return "<eduaffair:CTRT studentid='\(sid)' year='\(year)'><select name='year'><option value='\(year)' selected>年</option></select><select name='term'><option value='\(term)' selected>学期</option></select>"
        }
        if path.contains("studentOwnScore.do") && holdNextScores {
            holdNextScores = false
            let owner = account
            await withCheckedContinuation { waitingScore = $0 }
            return "<table class='datalist'><tr><th>学年</th><th>学期</th><th>课程号</th><th>课程名</th><th>总评</th><th>学分</th><th>选课属性</th></tr><tr><td>2026</td><td>2</td><td>Late</td><td>\(owner) late grade</td><td>99</td><td>3</td><td>必修</td></tr></table>"
        }
        if path.contains("eva/index/resultlist") && holdNextEvaluation {
            holdNextEvaluation = false
            let owner = account
            await withCheckedContinuation { waitingEvaluation = $0 }
            return "<table><tr><td>\(owner) evaluation</td><td>甲</td><td>未评</td></tr></table>"
        }
        if path.contains("studentQueryAllExam.do") && completeExamHistory {
            return "<title>考试安排</title><span class='Summary'>共0条 1/1页</span>"
        }
        if path.contains("showTimetable.do") {
            let base = path.hasSuffix("BASE")
            let rows = base ? baseRows : 6
            var result = "<table id='timetable'>"
            for row in 1...rows {
                result += "<tr class='infolist_hr_common'><th>节次</th>"
                for day in 1...7 {
                    let content = row == 1 && day == 1 && officialLocation != nil
                        ? "&lt;&lt;算法&gt;&gt;;2<br>\(officialLocation!)<br>教师甲<br>1-16周<br>讲课学时" : "&nbsp;"
                    result += "<td id='\(day)-\(row)'>\(content)</td>"
                }
                result += "</tr>"
            }
            if base && holdNextBase {
                holdNextBase = false
                await withCheckedContinuation { waiting = $0 }
            }
            return result + "</table>"
        }
        return "<html></html>"
    }
    func releaseBase() { waiting?.resume(); waiting = nil }
}

struct FixtureGateway {
    struct Status { var connected = false }
    var status = Status()
    func hasWebProxyToken() -> Bool { true }
}

@MainActor final class FixtureAppState {
    let http = FixtureHTTP()
    let atrust = FixtureGateway()
    let isDemoMode = false
    var fixtureNow: Date
    let fixtureCalendar: SchoolCalendarFile
    init(now: Date, calendar: SchoolCalendarFile) { fixtureNow = now; fixtureCalendar = calendar }

    var username = "sample-a", studentId = "101", year = "46", term = "2", realName = ""
    var profile = PersonalInfo(), timetable = TimetableResult(), baseTimetable = TimetableResult()
    var activeTermScope: TimetableAcademicScope?
    var timetableArchive: TimetableOverrideArchive?
    var officialScheduleJournal: OfficialScheduleJournal?
    var timetableEpoch = 0
    var timetableSyncEpoch: Int?
    var gradeForecastIdentity: GradeForecastIdentity?
    var gradeForecastSource: GradeForecastSource?
    var gradeForecastGeneration = 0
    var academicCacheOwner: AcademicCacheOwner?
    var academicCourseTerm: String?
    var examHistoryGeneration = 0
    var examHistoryOwner = ""
    var examHistoryComplete = false
    var evaluations: [EvaluationTask] = []

    var overrides: TimetableOverridesPayload { timetableArchive?.current(verifiedTimetableScope()) ?? TimetableOverridesPayload() }
    var notices:[NoticeItem] = [], courses:[CurrentCourseItem] = [], scores:[ScoreItem] = [], exams:[ExamItem] = []
    var curriculum = CurriculumPlanResult()
    var isLoggedIn = true, isSyncing = false, sessionExpired = false, showSessionBanner = false, showGuide = false
    var rememberPassword = false, showAIAssistant = false, pendingOpenAI = false
    var captchaImage: Int? = 1
    var currentWeek = 1
    var selectedTab:AppTab = .dashboard, lastNonAITab:AppTab = .dashboard
    var secondaryStack:[SecondaryPage] = [], tabPaths:[AppTab:[SecondaryPage]] = [:]
    var academicInitializedForStudent = "", lastError = "", syncMessage = ""
    var lastSyncAt:Date?
    var connectionMode: ConnectionMode = .direct
    var customBaseUrl = "https://fixture.invalid"
    func resolvedBaseUrl() -> String { customBaseUrl }
    func loadAISessions() {}
    func loadJournalForTest(){restoreOfficialScheduleJournal()}
    func persistPreferences() {}
    func showSyncBanner(_ text:String,isError:Bool) {}
    // __METHODS__
}

@main struct TimetableScopeAppParity {
    @MainActor static func main() async throws {
        let root = URL(fileURLWithPath: CommandLine.arguments[1], isDirectory: true)
        CacheStore.folder = root
        try FileManager.default.createDirectory(at: root, withIntermediateDirectories:true)
        let calendar = try JSONDecoder().decode(SchoolCalendarFile.self,
            from:Data(contentsOf:URL(fileURLWithPath:CommandLine.arguments[2])))
        let formatter = ISO8601DateFormatter()
        func date(_ d:String)->Date { formatter.date(from:d+"T04:00:00Z")! }
        let app = FixtureAppState(now:date("2026-12-30"), calendar:calendar)
        let legacy = CustomCourseEntry(id:"old",courseName:"旧实验",location:"实验楼",teacher:"",day:2,
            sectionIndex:1,weeks:"第3周",category:"lab",note:"",startTime:"",endTime:"")
        CacheStore.save(PersonalInfo(studentNumber:"sample-a"),name:"profile.json")
        CacheStore.save(TimetableOverridesPayload(customCourses:[legacy]),name:"overrides.json")
        var assertions = 0
        func check(_ condition:Bool,_ message:String) {
            assertions += 1
            if !condition {print("failure: \(message)");exit(1)}
        }
        app.restoreCache()
        check(app.overrides.customCourses.isEmpty && app.pendingLegacyTimetableItems.isEmpty,"legacy not applied before verification")
        let loginA = await app.login(username:"sample-a",password:"fixture",captcha:"1234")
        check(loginA == nil && app.timetableEditingScope != nil,"real login and both parsed timetables")
        let a = app.timetableEditingScope!
        check(app.pendingLegacyTimetableItems.count == 1,"known legacy owner after verification")
        let legacyItem = app.pendingLegacyTimetableItems[0]
        check(app.restoreLegacyTimetableItem(legacyItem,expected:a),"actual archive persistence")
        check(app.overrides.customCourses == [legacy],"restored projection")
        check(CacheStore.load(TimetableOverridesPayload.self,name:"overrides.json")?.customCourses == [legacy],"old file retained")
        // Cold startup must reload both pair markers and the scoped archive.
        let reopened = FixtureAppState(now:app.fixtureNow,calendar:calendar)
        reopened.restoreCache()
        check(reopened.timetableEditingScope == a && reopened.overrides.customCourses == [legacy],"cold startup")
        app.http.baseRows = 11
        let loginB = await app.login(username:"sample-b",password:"fixture",captcha:"1234")
        check(loginB == nil && app.timetableEditingScope == nil,"new account partial base grid")
        check(app.overrides.customCourses.isEmpty && app.pendingLegacyTimetableItems.isEmpty,"B cannot see A data")
        check(!app.updateTimetableOverrides(expected:a){$0.customCourses.removeAll()},"old editor rejected")
        app.http.baseRows = 12
        let again = await app.login(username:"sample-a",password:"fixture",captcha:"1234")
        check(again == nil && app.overrides.customCourses == [legacy],"same account returns to prior archive")
        app.fixtureNow = date("2027-03-01")
        app.http.year = "47"; app.http.term = "1"; app.http.baseRows = 11
        await app.syncAll(manual:true)
        check(app.timetableEditingScope == nil && app.overrides.customCourses.isEmpty,"next term incomplete sync")
        app.http.baseRows = 12
        await app.syncAll(manual:true)
        let spring = app.timetableEditingScope!
        check(spring != a && app.overrides.customCourses.isEmpty,"new verified term")
        check(app.updateTimetableOverrides(expected:spring){$0.customCourses.append(legacy)},"new term same ID")
        check(!app.updateTimetableOverrides(expected:a){$0.customCourses.removeAll()},"stale delete cannot affect new term")
        app.http.holdNextBase = true
        let older = Task { @MainActor in await app.syncAll(manual:true) }
        while app.http.waiting == nil { await Task.yield() }
        await app.logout()
        let newer = await app.login(username:"sample-b",password:"fixture",captcha:"1234")
        check(newer == nil && app.timetableEditingScope?.account == "sample-b","new login can sync while old request suspended")
        app.http.releaseBase()
        await older.value
        check(app.timetableEditingScope?.account == "sample-b" && app.overrides.customCourses.isEmpty,"old async result ignored")
        // A fresh isolated fixture verifies the *actual* sync integration, not a second imitation of the algorithm.
        let changesRoot = root.appendingPathComponent("changes")
        try FileManager.default.createDirectory(at: changesRoot, withIntermediateDirectories: true)
        CacheStore.folder = changesRoot
        let changes = FixtureAppState(now: date("2026-12-30"), calendar: calendar)
        changes.restoreCache()
        changes.loadJournalForTest()
        changes.http.completeExamHistory = true
        changes.http.officialLocation = "A310"
        let baseline = await changes.login(username: "sample-a", password: "fixture", captcha: "1234")
        check(baseline == nil && changes.officialScheduleChanges.isEmpty && changes.visibleOfficialScheduleJournal?.read == true, "official first sync baseline")
        changes.http.officialLocation = "B407"; changes.http.baseRows = 11
        await changes.syncAll(manual: true)
        check(changes.officialScheduleChanges.isEmpty, "partial official sync must not advance")
        changes.http.baseRows = 12
        let owner = AcademicCacheOwner.make(realm:"official",account:"sample-a",studentId:"101")!
        let cacheFile = changesRoot.appendingPathComponent(owner.fileName)
        try FileManager.default.removeItem(at: cacheFile)
        try FileManager.default.createDirectory(at: cacheFile, withIntermediateDirectories:true)
        await changes.syncAll(manual: true)
        check(changes.officialScheduleChanges.isEmpty && changes.visibleOfficialScheduleJournal?.read == true, "failed atomic account write must not advance official journal")
        try FileManager.default.removeItem(at: cacheFile)
        await changes.syncAll(manual: true)
        let journal = changes.visibleOfficialScheduleJournal!
        check(changes.officialScheduleChanges.first?.before?.location == "A310" && changes.officialScheduleChanges.first?.after?.location == "B407", "actual original/new from verified grids")
        check(changes.setOfficialScheduleRead(scope: journal.scope, revision: journal.revision, read: true), "actual acknowledgement")
        check(changes.setOfficialScheduleRead(scope: journal.scope, revision: journal.revision, read: false), "actual undo")
        let persisted = FixtureAppState(now: changes.fixtureNow, calendar: calendar)
        persisted.restoreCache(); persisted.loadJournalForTest()
        check(persisted.officialScheduleChanges.count == 1 && persisted.visibleOfficialScheduleJournal?.read == false, "cold start retains unread")
        changes.http.officialLocation = "C408"
        await changes.syncAll(manual: true)
        check(!changes.setOfficialScheduleRead(scope: journal.scope, revision: journal.revision, read: true), "old screen cannot acknowledge unseen change")
        check(changes.officialScheduleChanges.first?.before?.location == "A310", "unread history retained")
        _ = await changes.login(username: "sample-b", password: "fixture", captcha: "1234")
        check(changes.officialScheduleChanges.isEmpty && changes.visibleOfficialScheduleJournal?.read == true, "B first sync no A changes")
        changes.clearAcademicAccountCache()
        check(changes.visibleOfficialScheduleJournal == nil && CacheStore.load(OfficialScheduleJournal.self,name:"official-schedule-journal-v1.json") == nil,
              "clearing cached academic data removes schedule history")
        CacheStore.folder = root
        let corrupt = root.appendingPathComponent("timetable-overrides-v1.json")
        try Data("invalid JSON".utf8).write(to:corrupt)
        let failed = FixtureAppState(now:app.fixtureNow,calendar:calendar)
        failed.username = "sample-b"; failed.studentId = "102"
        failed.restoreCache()
        check(failed.timetableEditingScope == nil,"corrupt archive disables mutation")
        check(!failed.updateTimetableOverrides(expected:nil){$0.customCourses.removeAll()},"corrupt archive rejected")
        check(try String(contentsOf:corrupt,encoding:.utf8) == "invalid JSON","corrupt archive preserved")
        print("actual AppState+CacheStore sync checks=\(assertions) failures=0")
    }
}

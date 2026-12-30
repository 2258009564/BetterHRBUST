import Foundation

/// Verified identity of the data source, independent of aTrust's transport token.
struct AcademicCacheOwner: Codable, Equatable {
    let realm: String
    let account: String
    let studentId: String

    static func make(realm: String, account: String, studentId: String) -> Self? {
        let account = account.trimmingCharacters(in: .whitespacesAndNewlines)
        let studentId = studentId.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !realm.isEmpty, !account.isEmpty, !studentId.isEmpty else { return nil }
        return Self(realm: realm, account: account, studentId: studentId)
    }
    var fileName: String {
        realm == "demo" ? "academic-demo-v1.json" : "academic-account-v1.json"
    }
}

/// All private academic sections and their owner are committed as one snapshot.
/// Legacy per-section files cannot prove provenance and are not imported silently.
struct AcademicAccountCache: Codable {
    let owner: AcademicCacheOwner
    var profile: PersonalInfo
    var timetable: TimetableResult
    var baseTimetable: TimetableResult
    var scores: [ScoreItem]
    var exams: [ExamItem]
    var examHistoryComplete: Bool
    var courses: [CurrentCourseItem]
    var curriculum: CurriculumPlanResult
    var notices: [NoticeItem]
    var year: String
    var term: String
    var courseTerm: String?
    var lastSyncAt: Date?

    func belongs(to expected: AcademicCacheOwner) -> Bool {
        owner == expected && profile.studentNumber.trimmingCharacters(in: .whitespacesAndNewlines) == expected.account
    }

    static func termKey(year: String, term: String) -> String? {
        guard let y = Int(year.trimmingCharacters(in: .whitespacesAndNewlines)), y > 0,
              ["1", "2"].contains(term.trimmingCharacters(in: .whitespacesAndNewlines)) else { return nil }
        return "\(y < 200 ? 1980 + y : y)-\(term.trimmingCharacters(in: .whitespacesAndNewlines))"
    }

    func activeCourses(calendar: SchoolCalendarFile?, today: String) -> [CurrentCourseItem] {
        guard let courseTerm else { return [] }
        if owner.realm == "official" || owner.realm == "demo" {
            if let current = calendar?.semesters.first(where: {$0.startDate <= today && today <= $0.periodEndDate}),
               let year = Int(current.label.prefix(4)) {
                let semester = current.label.contains("春") ? "1" : "2"
                guard courseTerm == "\(year)-\(semester)" else { return [] }
            }
        }
        return courses
    }
}

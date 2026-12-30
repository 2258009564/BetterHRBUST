import Foundation

struct OfficialScheduleRow: Codable, Equatable, Hashable {
    var courseName: String
    var courseSeq: String
    var teacher: String
    var hoursType: String
    var day: Int
    var sectionIndex: Int
    var weeks: String
    var location: String

    var valid: Bool { !courseName.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty && (1...7).contains(day) && (1...6).contains(sectionIndex) }
    var orderKey: String {
        [courseName, courseSeq, teacher, hoursType, String(day), String(sectionIndex), weeks, location].joined(separator: "\u{001F}")
    }
    var identity: [String] { [courseName, courseSeq, teacher, hoursType] }
    var slot: String { "\(day)-\(sectionIndex)" }
    var description: String {
        guard valid else { return "" }
        let dayName = ["周一","周二","周三","周四","周五","周六","周日"][day - 1]
        return "\(dayName)第\(sectionIndex)大节 · \(weeks.isEmpty ? "周次未注明" : weeks) · \(location.isEmpty ? "教室待定" : location)"
    }
}

struct OfficialScheduleJournal: Codable, Equatable {
    var version = 1
    var scope: String
    var reference: [OfficialScheduleRow]
    var latest: [OfficialScheduleRow]
    var read: Bool
    var valid: Bool { version == 1 && !scope.isEmpty && reference.allSatisfy(\.valid) && latest.allSatisfy(\.valid) }
    var revision: Data {
        var copy = self; copy.read = false
        let encoder = JSONEncoder(); encoder.outputFormatting = [.sortedKeys]
        return (try? encoder.encode(copy)) ?? Data()
    }
}

struct OfficialScheduleChange: Codable, Equatable {
    var label: String
    var before: OfficialScheduleRow?
    var after: OfficialScheduleRow?
    var notes: [String]? = nil
}

enum OfficialScheduleDiff {
    static func compact(_ s: String) -> String { s.split(whereSeparator: \.isWhitespace).joined(separator: " ") }
    static func rows(_ cells: [TimetableCell]) -> [OfficialScheduleRow]? {
        let result = cells.map {
            OfficialScheduleRow(courseName: compact($0.courseName), courseSeq: compact($0.courseSeq), teacher: compact($0.teacher),
                hoursType: compact($0.hoursType), day: $0.day, sectionIndex: $0.sectionIndex, weeks: compact($0.weeks), location: compact($0.location))
        }
        guard result.allSatisfy(\.valid),
              cells.allSatisfy({ !$0.isCustomCourse && !$0.isRescheduled && !$0.isMovedOut && !$0.isCancelled && !$0.isExam }) else { return nil }
        return result.sorted { $0.orderKey < $1.orderKey }
    }
    static func advance(_ old: OfficialScheduleJournal?, scope: String, cells: [TimetableCell]) -> OfficialScheduleJournal? {
        guard !scope.isEmpty, let latest = rows(cells) else { return old }
        guard let old, old.valid, old.scope == scope else {
            return OfficialScheduleJournal(scope: scope, reference: latest, latest: latest, read: true)
        }
        if old.latest == latest { return old }
        return OfficialScheduleJournal(scope: scope, reference: old.read ? old.latest : old.reference, latest: latest, read: false)
    }

    private static func paired(_ a: OfficialScheduleRow, _ b: OfficialScheduleRow) -> OfficialScheduleChange {
        var labels: [String] = []
        if a.day != b.day || a.sectionIndex != b.sectionIndex || a.weeks != b.weeks { labels.append("时间调整") }
        if a.location != b.location { labels.append("教室调整") }
        return OfficialScheduleChange(label: labels.joined(separator: "、"), before: a, after: b)
    }

    static func changes(_ before: [OfficialScheduleRow], _ after: [OfficialScheduleRow]) -> [OfficialScheduleChange] {
        var counts: [OfficialScheduleRow: Int] = [:]
        for row in before { counts[row, default: 0] += 1 }
        var fresh: [OfficialScheduleRow] = []
        for row in after {
            if counts[row, default: 0] > 0 { counts[row, default: 0] -= 1 }
            else { fresh.append(row) }
        }
        var prior: [OfficialScheduleRow] = []
        for row in before where counts[row, default: 0] > 0 {
            prior.append(row); counts[row, default: 0] -= 1
        }
        let aGroups = Dictionary(grouping: prior, by: \.identity)
        let bGroups = Dictionary(grouping: fresh, by: \.identity)
        var order: [[String]] = [], seen = Set<[String]>()
        for row in prior + fresh where seen.insert(row.identity).inserted { order.append(row.identity) }
        var result: [OfficialScheduleChange] = []
        for identity in order {
            var a = aGroups[identity] ?? [], b = bGroups[identity] ?? []
            if !identity[1].isEmpty || !identity[2].isEmpty {
                let aSlots = Dictionary(grouping: a.indices, by: { a[$0].slot })
                let bSlots = Dictionary(grouping: b.indices, by: { b[$0].slot })
                var usedA = Set<Int>(), usedB = Set<Int>()
                for i in a.indices where aSlots[a[i].slot]?.count == 1 {
                    if let targets = bSlots[a[i].slot], targets.count == 1, let j = targets.first {
                        result.append(paired(a[i], b[j])); usedA.insert(i); usedB.insert(j)
                    }
                }
                a = a.enumerated().filter { !usedA.contains($0.offset) }.map(\.element)
                b = b.enumerated().filter { !usedB.contains($0.offset) }.map(\.element)
                if a.count == 1 && b.count == 1 {
                    result.append(paired(a[0], b[0])); continue
                }
            }
            result += a.map { OfficialScheduleChange(label: "移出课表", before: $0, after: nil) }
            result += b.map { OfficialScheduleChange(label: "新增排课", before: nil, after: $0) }
        }
        return result
    }

    static func changes(_ journal: OfficialScheduleJournal, overrides: TimetableOverridesPayload) -> [OfficialScheduleChange] {
        changes(journal.reference, journal.latest).map { change in
            guard let row = change.before else { return change }
            // iOS' existing override record stores original course name and slot, not its teacher/sequence.
            // Only a unique matching original row is enough to associate the personal modification.
            let unique = journal.reference.filter { $0.courseName == row.courseName && $0.day == row.day && $0.sectionIndex == row.sectionIndex }
            guard unique.count == 1 else { return change }
            var notes: [String] = []
            for move in overrides.reschedules where compact(move.courseName) == row.courseName &&
                move.fromDay == row.day && move.fromSection == row.sectionIndex &&
                TimetableLogic.isCourseActiveInWeek(row.weeks, targetWeek: move.week) {
                guard (1...7).contains(move.toDay), (1...6).contains(move.toSection) else { continue }
                let target = TimetableLogic.dayNames[move.toDay - 1] + "第\(move.toSection)大节"
                let prefix = move.effectiveTargetWeek == move.week ? "" : "第\(move.effectiveTargetWeek)周 "
                let room = move.newLocation?.isEmpty == false ? " · " + (move.newLocation ?? "") : ""
                notes.append("第\(move.week)周已调到" + prefix + target + room)
            }
            for cancelled in overrides.cancelledCourses where compact(cancelled.courseName) == row.courseName &&
                cancelled.originDay == row.day && cancelled.originSection == row.sectionIndex &&
                TimetableLogic.isCourseActiveInWeek(row.weeks, targetWeek: cancelled.week) {
                notes.append("第\(cancelled.week)周已标记为停课")
            }
            var result = change; result.notes = notes.isEmpty ? nil : notes; return result
        }
    }
}

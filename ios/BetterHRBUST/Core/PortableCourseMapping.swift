import Foundation

extension PortableBackup {
    static func courseRows(_ entries: [CustomCourseEntry], teachingWeeks: Int) throws -> [Course] {
        var result: [Course] = []
        for entry in entries {
            let weeks = entry.weeks.trimmingCharacters(in: .whitespacesAndNewlines)
            let upper: Int
            if weeks.isEmpty { upper = min(max(teachingWeeks,1),26) }
            else {
                guard weeks.range(of: #"[0-9]+"#, options: .regularExpression) != nil else { throw Invalid.course }
                upper = 26
            }
            let start, end: String
            if entry.startTime.isEmpty && entry.endTime.isEmpty {
                guard let slot = TimetableLogic.combineSlots.first(where: {$0.period == entry.sectionIndex}) else { throw Invalid.course }
                start = slot.start; end = slot.end
            } else {
                start = entry.startTime; end = entry.endTime
            }
            let before = result.count
            for week in 1...upper where TimetableLogic.isCourseActiveInWeek(weeks, targetWeek: week) {
                let row = Course(name: entry.courseName, category: entry.category, week: week, day: entry.day,
                                 start: start, end: end, location: entry.location, teacher: entry.teacher, note: entry.note)
                guard row.valid else { throw Invalid.course }
                result.append(row)
            }
            guard result.count > before else { throw Invalid.course }
        }
        return result
    }
    static func makeEntry(_ course: Course) -> CustomCourseEntry {
        CustomCourseEntry(id: UUID().uuidString, courseName: course.name, location: course.location,
                          teacher: course.teacher, day: course.day, sectionIndex: TimetableLogic.nearestCombineSection(for: course.start),
                          weeks: "第\(course.week)周", category: course.category, note: course.note,
                          startTime: course.start, endTime: course.end, slotType: "combine", span: 1)
    }
}

import Foundation

private struct Fixture: Decodable {
    let cases: [Case]
    struct Case: Decodable {
        let name: String
        let before, after: [OfficialScheduleRow]
        let expected: [OfficialScheduleChange]
    }
}

@main struct OfficialScheduleParity {
    static func main() throws {
        let fixture = try JSONDecoder().decode(Fixture.self, from: Data(contentsOf:URL(fileURLWithPath:CommandLine.arguments[1])))
        var checks = 0
        func check(_ v:Bool,_ name:String){checks += 1; if !v {print("FAIL \(name)");exit(1)}}
        func cell(_ row:OfficialScheduleRow)->TimetableCell {
            TimetableCell(id:"grid-id",courseId:"not-course-identity",day:row.day,sectionIndex:row.sectionIndex,sectionLabel:"",
                courseName:row.courseName,courseSeq:row.courseSeq,location:row.location,teacher:row.teacher,weeks:row.weeks,hoursType:row.hoursType)
        }
        for item in fixture.cases {
            var journal = OfficialScheduleDiff.advance(nil,scope:"A",cells:item.before.map(cell))!
            check(journal.read && OfficialScheduleDiff.changes(journal.reference,journal.latest).isEmpty, "\(item.name) first sync")
            journal = OfficialScheduleDiff.advance(journal,scope:"A",cells:item.after.map(cell))!
            check(OfficialScheduleDiff.changes(journal.reference,journal.latest) == item.expected, item.name)
        }
        let base = cell(fixture.cases.first!.before.first!)
        var journal = OfficialScheduleDiff.advance(nil,scope:"A",cells:[base])!
        var second=base;second.day=2
        journal=OfficialScheduleDiff.advance(journal,scope:"A",cells:[second])!
        var third=second;third.day=3;third.location="B101"
        journal=OfficialScheduleDiff.advance(journal,scope:"A",cells:[third])!
        check(!journal.read && journal.reference.first?.day==1 && journal.latest.first?.day==3,"unread accumulation")
        let revision=journal.revision
        journal.read=true
        check(journal.revision==revision,"read toggle revision unchanged")
        check(OfficialScheduleDiff.advance(journal,scope:"A",cells:[third])==journal,"same sync no new change")
        var next=third;next.day=4
        let advanced=OfficialScheduleDiff.advance(journal,scope:"A",cells:[next])!
        check(advanced.reference.first?.day==3 && advanced.revision != revision,"read baseline advances")
        check(OfficialScheduleDiff.advance(journal,scope:"B",cells:[next])?.read==true,"account switch baseline")
        var bad=next;bad.day=8
        check(OfficialScheduleDiff.advance(journal,scope:"A",cells:[bad])==journal,"invalid row ignored")
        let first=OfficialScheduleDiff.advance(nil,scope:"A",cells:[base])!
        let latest=OfficialScheduleDiff.advance(first,scope:"A",cells:[third])!
        let move=TimetableRescheduleEntry(id:"local",cellId:"grid-id",courseName:base.courseName,fromDay:base.day,fromSection:base.sectionIndex,
            toDay:3,toSection:2,week:3,targetWeek:4,newLocation:"实验楼")
        let cancelled=CancelledCourseEntry(id:"stopped",cellId:"grid-id",courseName:base.courseName,week:3,originDay:base.day,originSection:base.sectionIndex)
        let overrides=TimetableOverridesPayload(reschedules:[move],cancelledCourses:[cancelled])
        check(OfficialScheduleDiff.changes(latest,overrides:overrides).first?.notes?.count==2,"local notes")
        var same=base;same.courseSeq="9"
        let ambiguous=OfficialScheduleDiff.advance(OfficialScheduleDiff.advance(nil,scope:"A",cells:[base,same]),scope:"A",cells:[third,same])!
        check(OfficialScheduleDiff.changes(ambiguous,overrides:overrides).allSatisfy { $0.notes==nil },"same name and slot ambiguous, no guessed local match")
        print("official timetable shared cases=\(fixture.cases.count) checks=\(checks) failures=0")
    }
}

import Foundation
enum FixtureConnection {case direct,custom}
enum CharsetDecoder { static let gbk=String.Encoding.utf8 }
enum MockData { static let classrooms:[ClassroomRoom]=[];static let classroomOptions=ClassroomQueryOptions() }
@MainActor final class FixtureHTTP {
    let html:String
    var holdNext=false
    var pending:CheckedContinuation<Void,Never>?
    var fail=false
    var wrongBuilding=false
    init(_ html:String){self.html=html}
    func get(_ path:String,preferred:String.Encoding) async throws -> String{
        "<form><select name='aid'><option value='1'>西区</option></select><select name='buildingid'><option value='584'>西区一号楼</option></select></form>"
    }
    func post(_ path:String,fields:[String:String],preferred:String.Encoding,gbk:Bool) async throws ->String {
        if fail{throw AcademicError.message("synthetic network error")}
        let day=Int(fields["week"] ?? "1") ?? 1
        var prepared=html.replacingOccurrences(of:"周一(11-02)",with:"\(TimetableLogic.dayNames[day-1])(11-0\(day+1))")
        if wrongBuilding {prepared=prepared.replacingOccurrences(of:"西区一号楼",with:"其他楼")}
        if holdNext{holdNext=false;await withCheckedContinuation{pending=$0}}
        return prepared
    }
    func release(){pending?.resume();pending=nil}
}
@MainActor final class FixtureApp {
    let fixtureNow:Date
    let http:FixtureHTTP
    var timetable=TimetableResult()
    var baseTimetable=TimetableResult()
    var isSyncing=false
    var sessionExpired=false
    var isLoggedIn=true
    var isDemoMode=false
    var connectionMode:FixtureConnection = .direct
    var username="sample-a"
    var studentId="101"
    var profile=PersonalInfo()
    var overrides=TimetableOverridesPayload()
    var exams:[ExamItem]=[]
    var classroomRooms:[ClassroomRoom]=[]
    var classroomOptions=ClassroomQueryOptions()
    var classroomStudySchedule:ClassroomsDayResponse?
    var classroomQueryErrorMessage=""
    var classroomStudyRequest:StudyClassroomQueryKey?
    var classroomQueryGeneration=0
    var timetableEpoch=0
    var lastError=""
    func resolvedBaseUrl()->String{"https://fixture.invalid"}
    init(html:String,now:Date){fixtureNow=now;http=FixtureHTTP(html);profile.studentNumber=username}
    // __METHODS__
}
@main struct Runner {
    @MainActor static func main() async throws {
        let html=try String(contentsOfFile:CommandLine.arguments[1],encoding:.utf8)
        let date=ISO8601DateFormatter().date(from:"2026-11-02T00:00:00Z")!
        let app=FixtureApp(html:html,now:date)
        let scope=TimetableAcademicScope(realm:"official",account:"sample-a",studentId:"101",year:"46",term:"2",startDate:"2026-08-31",throughDate:"2027-02-24")
        let cell=TimetableCell(id:"a",courseId:"a",day:1,sectionIndex:1,sectionLabel:"",courseName:"算法",courseSeq:"1",location:"A310",teacher:"教师",weeks:"1-19周",hoursType:"讲课")
        app.timetable=TimetableResult(cells:[cell],completeGrid:true,verifiedScope:scope,syncPairID:"pair")
        app.baseTimetable=app.timetable
        var checks=0
        func check(_ condition:Bool,_ label:String){checks+=1;if !condition{FileHandle.standardError.write(Data("failure: \(label)\n".utf8));exit(1)}}
        check(app.studyPersonalSnapshot==nil,"unverified full sync marker")
        app.timetable.studyPairConfirmed=true;app.baseTimetable.studyPairConfirmed=true
        check(app.studyPersonalSnapshot?.baseCells==[cell],"actual complete source")
        await app.queryClassrooms(area:"1",building:"584",week:"10",day:"1")
        check(app.studyClassroomResponse(area:"1",building:"584",week:"10",day:"1")?.rooms.count==6,"actual query and parser")
        let verified=app.classroomCoverageResponse(area:"1",building:"584",week:"10",day:"1")!.roomsForDay(week:10,day:1,building:"西区一号楼")
        check(verified.count==6 && verified.allSatisfy{$0.occupancyVerified == true},"complete classroom coverage")
        check(verified.contains{AcademicParsers.freeSlots(rooms:[$0],day:1).contains{$0.span==12}},"known empty grid is truly free")
        let wrong=app.classroomCoverageResponse(area:"1",building:"584",week:"10",day:"1")!.roomsForDay(week:11,day:1)
        check(wrong.allSatisfy{$0.occupancyVerified == false} && AcademicParsers.freeSlots(rooms:wrong,day:1).isEmpty,"wrong week is unknown")
        let head=(1...12).map{"<td>第\($0)节</td>"}.joined()
        let body=String(repeating:"<td>&nbsp;</td>",count:8)
        let partialHTML="<table id='title'><tr><td><div>2026秋示例楼 第10周 周一(11-02) 教室占用维护</div></td></tr></table><table class='infolist_tab'><tr><td>示例A</td><td>40</td><td>40</td><td>20</td><td>排椅</td><td>普通教室</td><td><table><tr>\(head)</tr><tr>\(body)</tr></table></td></tr></table>"
        let partial=AcademicParsers.parseClassroomDayResponse(partialHTML,fallbackDay:1).roomsForDay(week:10,day:1)
        check(partial.count==1 && partial[0].occupancyVerified == false && AcademicParsers.freeSlots(rooms:partial,day:1).isEmpty,"truncated grid cannot be free")
        app.http.wrongBuilding=true
        await app.queryClassrooms(area:"1",building:"584",week:"10",day:"1")
        check(app.classroomCoverageResponse(area:"1",building:"584",week:"10",day:"1")==nil && app.classroomQueryError(area:"1",building:"584",week:"10",day:"1").contains("其他教学楼"),"wrong building rejected before storing ordinary response")
        app.http.wrongBuilding=false
        await app.queryClassrooms(area:"1",building:"584",week:"10",day:"1")
        check(app.classroomCoverageResponse(area:"1",building:"584",week:"10",day:"1") != nil && app.classroomQueryError(area:"1",building:"584",week:"10",day:"1").isEmpty,"correct building recovers and error clears")
        app.sessionExpired=true
        check(app.studyClassroomResponse(area:"1",building:"584",week:"10",day:"1")==nil,"expired session hides old room receipt")
        check(app.classroomCoverageResponse(area:"1",building:"584",week:"10",day:"1")==nil,"expired session hides ordinary matrix")
        app.sessionExpired=false
        check(app.studyClassroomResponse(area:"2",building:"584",week:"10",day:"1")==nil,"different campus")
        check(app.studyClassroomResponse(area:"1",building:"584",week:"10",day:"2")==nil,"different day")
        app.http.holdNext=true
        let old=Task{await app.queryClassrooms(area:"1",building:"584",week:"10",day:"1")}
        while app.http.pending==nil{await Task.yield()}
        await app.queryClassrooms(area:"1",building:"584",week:"10",day:"2")
        app.http.release()
        await old.value
        check(app.studyClassroomResponse(area:"1",building:"584",week:"10",day:"2")?.day==2,"later response retained")
        check(app.studyClassroomResponse(area:"1",building:"584",week:"10",day:"1")==nil,"old response suppressed")
        app.http.holdNext=true
        let oldAccount=Task{await app.queryClassrooms(area:"1",building:"584",week:"10",day:"1")}
        while app.http.pending==nil{await Task.yield()}
        app.username="sample-b";app.studentId="102";app.timetableEpoch+=1
        app.http.release();await oldAccount.value
        check(app.studyClassroomResponse(area:"1",building:"584",week:"10",day:"1")==nil,"account change clears receipt")
        check(app.studyPersonalSnapshot==nil,"account change hides personal input")
        app.username="sample-a";app.studentId="101";app.profile.studentNumber="sample-a"
        app.connectionMode = .custom
        await app.queryClassrooms(area:"1",building:"584",week:"10",day:"1")
        check(app.studyClassroomResponse(area:"1",building:"584",week:"10",day:"1")==nil,"custom realm not official")
        check(app.classroomCoverageResponse(area:"1",building:"584",week:"10",day:"1") != nil,"ordinary classroom query still works in custom realm")
        app.connectionMode = .direct
        app.http.fail=true
        await app.queryClassrooms(area:"1",building:"584",week:"10",day:"1")
        check(app.studyClassroomResponse(area:"1",building:"584",week:"10",day:"1")==nil,"failed refresh no retained receipt")
        check(app.classroomCoverageResponse(area:"1",building:"584",week:"10",day:"1")==nil,"failed refresh no retained ordinary matrix")
        print("actual Swift study source and query checks=\(checks) failures=0")
    }
}

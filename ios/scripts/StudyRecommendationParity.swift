import Foundation
@main struct Runner {
    struct Fixture: Codable { let cases:[Case] }
    struct Case: Codable { let name:String;let roomWindows:[StudyInterval];let busy:[StudyInterval];let options:StudyOptions;let expected:[StudyWindow] }
    static func main() throws {
        let args=CommandLine.arguments
        let fixture=try JSONDecoder().decode(Fixture.self,from:Data(contentsOf:URL(fileURLWithPath:args[1])))
        let calendar=try JSONDecoder().decode(SchoolCalendarFile.self,from:Data(contentsOf:URL(fileURLWithPath:args[2])))
        let html=try String(contentsOfFile:args[3],encoding:.utf8)
        var checks=0
        func check(_ value:Bool,_ label:String){
            checks+=1
            if !value { FileHandle.standardError.write(Data("failure: \(label)\n".utf8));exit(1) }
        }
        for item in fixture.cases{
            check(StudyRecommendations.windows(room:item.roomWindows,busy:item.busy,options:item.options)==item.expected,item.name)
        }
        let parsed=AcademicParsers.parseClassroomDayResponse(html,fallbackDay:1)
        check(parsed.dayVerified&&parsed.week==10&&parsed.day==1&&parsed.date=="11-02","actual school heading")
        check(parsed.rooms.count==6&&parsed.rooms.allSatisfy{$0.occupancyVerified==true},"actual school nested 12-cell grids")
        check(parsed.rooms.contains{StudyRecommendations.studyable($0)},"ordinary study classroom")
        check(!AcademicParsers.parseClassroomDayResponse(html.replacingOccurrences(of:"周一(11-02)",with:""),fallbackDay:1).dayVerified,"fallback is never verified")
        let synth="<table id='title'><tr><td><div>2026秋西区一号楼第10周 周一(11-02)</div></td></tr></table><table class='infolist_tab'><tr><td>sample</td><td>40</td><td>40</td><td>40</td><td>desk</td><td>多媒体教室</td><td><table><tr><td>header</td></tr><tr>"+String(repeating:"<td>&nbsp;</td>",count:11)+"</tr></table></td></tr></table>"
        check(AcademicParsers.parseClassroomDayResponse(synth).rooms.first?.occupancyVerified==false,"partial grid excluded")
        let date="2026-11-02"
        check(StudyRecommendations.matches(parsed,week:10,day:1,date:date,semester:"2026 秋",building:"西区一号楼"),"exact day/term/building")
        var bad=parsed;bad.dayVerified=false
        check(!StudyRecommendations.matches(bad,week:10,day:1,date:date,semester:"2026 秋",building:"西区一号楼"),"guessed day rejected")
        let scope=TimetableAcademicScope(realm:"official",account:"sample-a",studentId:"101",year:"46",term:"2",startDate:"2026-08-31",throughDate:"2027-02-24")
        let combine=TimetableCell(id:"original",courseId:"irrelevant",day:1,sectionIndex:1,sectionLabel:"",courseName:"算法",courseSeq:"1",location:"西区A310",teacher:"教师甲",weeks:"1-19周",hoursType:"讲课")
        var base=combine;base.id="actual-base"
        let move=TimetableRescheduleEntry(id:"m",cellId:"original",courseName:"算法",fromDay:1,fromSection:1,toDay:1,toSection:3,week:10,newLocation:"南区B407")
        let custom=CustomCourseEntry(id:"c",courseName:"独立实验",location:"C408",teacher:"",day:1,sectionIndex:4,weeks:"10周",category:"lab",note:"",startTime:"16:00",endTime:"16:40")
        let exam=ExamItem(courseId:"e",courseName:"考试",time:"2026-11-02 18:10-19:00",location:"A310",property:"")
        let unknown=ExamItem(courseId:"e2",courseName:"待定考试",time:"2026-11-02",location:"",property:"")
        let personal=StudyPersonalSnapshot(scope:scope,combineCells:[combine],baseCells:[base],overrides:TimetableOverridesPayload(reschedules:[move],customCourses:[custom]),exams:[exam,unknown])
        let (busy,uncertain)=StudyRecommendations.personalBusy(personal,week:10,day:1,date:date)
        check(uncertain,"dated unknown exam")
        check(Dictionary(uniqueKeysWithValues:busy.map{($0.name,$0.interval)})==["算法":.init(start:810,end:910),"独立实验":.init(start:960,end:1000),"考试":.init(start:1090,end:1140)],"explicit real busy spans")
        check(StudyRecommendations.campusMismatch("西区","南区B407") && !StudyRecommendations.campusMismatch("西区","A310"),"campus marker only")
        let simple=StudyPersonalSnapshot(scope:scope,combineCells:[combine],baseCells:[base],overrides:TimetableOverridesPayload(),exams:[])
        let now=ISO8601DateFormatter().date(from:"2026-11-01T23:00:00Z")!
        let result=StudyRecommendations.recommend(source:simple,schedule:parsed,week:10,day:1,building:"西区一号楼",calendar:calendar,now:now,options:.init())
        check(result.ready && !result.recommendations.isEmpty && result.date==date,"actual parsed rooms plus personal free time")
        check(!StudyRecommendations.recommend(source:simple,schedule:bad,week:10,day:1,building:"西区一号楼",calendar:calendar,now:now,options:.init()).ready,"unverified room suppressed")
        let blocked=StudyRecommendations.recommend(source:personal,schedule:parsed,week:10,day:1,building:"西区一号楼",calendar:calendar,now:now,options:.init())
        check(!blocked.ready&&blocked.message.contains("待核实"),"uncertain exam suppresses recommendation")
        let old=try JSONDecoder().decode(TimetableResult.self,from:Data("{\"cells\":[],\"unarranged\":[]}".utf8))
        check(old.studyPairConfirmed==nil,"legacy pair not promoted")
        print("shared study samples=\(fixture.cases.count) actual Swift parser and personal checks=\(checks) failures=0")
    }
}

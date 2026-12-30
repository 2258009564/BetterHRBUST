import Foundation

struct StudyInterval: Codable, Equatable {
    let start: Int
    let end: Int
    var valid: Bool { start >= 0 && end <= 1440 && start < end }
}
struct StudyWindow: Codable, Equatable {
    let start: Int
    let end: Int
    let duration: Int
}
struct StudyOptions: Codable, Equatable {
    var buffer = 15
    var minMinutes = 45
    var notBefore = 0
}
struct StudyBusy: Equatable {
    var interval: StudyInterval
    var name: String
    var location: String
    var exam = false
}
struct StudyRecommendation: Equatable, Identifiable {
    var id: String { room.name }
    let room: ClassroomRoom
    let window: StudyWindow
    let previous: StudyBusy?
    let next: StudyBusy?
}
struct StudyPersonalSnapshot: Equatable {
    let scope: TimetableAcademicScope
    let combineCells: [TimetableCell]
    let baseCells: [TimetableCell]
    let overrides: TimetableOverridesPayload
    let exams: [ExamItem]
}
struct StudyRoomResult: Equatable {
    var date = ""
    var ready = false
    var message = ""
    var recommendations: [StudyRecommendation] = []
}

enum StudyRecommendations {
    static func clock(_ minutes: Int) -> String { String(format: "%02d:%02d",minutes/60,minutes%60) }
    static func windows(room: [StudyInterval], busy: [StudyInterval], options: StudyOptions) -> [StudyWindow] {
        let sorted=busy.filter(\.valid).sorted { $0.start < $1.start }
        let buffer=min(120,max(0,options.buffer))
        let minimum=max(1,options.minMinutes)
        var result:[StudyWindow]=[]
        for w in room where w.valid {
            var cursor=max(w.start,options.notBefore)
            for b in sorted {
                let start=b.start-buffer,end=b.end+buffer
                if end<=cursor { continue }
                if start>=w.end { break }
                if start-cursor>=minimum { result.append(.init(start:cursor,end:start,duration:start-cursor)) }
                cursor=max(cursor,end)
                if cursor>=w.end { break }
            }
            if w.end-cursor>=minimum { result.append(.init(start:cursor,end:w.end,duration:w.end-cursor)) }
        }
        return result.sorted { $0.start != $1.start ? $0.start < $1.start : $0.duration > $1.duration }
    }
    private static func minute(_ text:String)->Int? {
        let parts=text.trimmingCharacters(in:.whitespacesAndNewlines).split(separator:":")
        guard parts.count==2,let h=Int(parts[0]),let m=Int(parts[1]),(0..<24).contains(h),(0..<60).contains(m) else{return nil}
        return h*60+m
    }
    private static func interval(_ a:String,_ b:String)->StudyInterval?{
        guard let start=minute(a),let end=minute(b) else{return nil}
        let r=StudyInterval(start:start,end:end);return r.valid ? r:nil
    }
    private static func slot(_ period:Int,base:Bool=true)->StudyInterval?{
        guard let value=(base ? TimetableLogic.baseSlots:TimetableLogic.combineSlots).first(where:{$0.period==period})else{return nil}
        return interval(value.start,value.end)
    }
    static func studyable(_ room:ClassroomRoom)->Bool {
        room.occupancyVerified==true && (room.scheduleCapacity ?? 0)>0 &&
        (room.roomType.contains("教室")||room.roomType.contains("自习室")) &&
        !["实验","机房","专用","研究","设计"].contains(where:{room.roomType.contains($0)})
    }
    static func roomWindows(_ room:ClassroomRoom,day:Int)->[StudyInterval]{
        guard studyable(room),(1...7).contains(day)else{return []}
        let occupied=Set(room.occupancy.filter{$0.day==day}.flatMap{ Array($0.start ..< ($0.start+max(1,$0.span))) })
        var result:[StudyInterval]=[],previous=0
        for p in 1...12 where !occupied.contains(p){
            guard let i=slot(p)else{continue}
            if let last=result.last,p==previous+1,i.start-last.end<=20{
                result[result.count-1]=StudyInterval(start:last.start,end:i.end)
            }else{result.append(i)}
            previous=p
        }
        return result
    }
    private static func sameClass(_ base:TimetableCell,_ combine:TimetableCell)->Bool {
        base.day==combine.day && (base.sectionIndex+1)/2==combine.sectionIndex &&
        base.courseName==combine.courseName &&
        (!combine.courseSeq.isEmpty || !combine.teacher.isEmpty || !combine.location.isEmpty) &&
        (combine.courseSeq.isEmpty || combine.courseSeq==base.courseSeq) &&
        (combine.teacher.isEmpty || combine.teacher==base.teacher) &&
        (combine.location.isEmpty || combine.location==base.location)
    }
    static func personalBusy(_ source:StudyPersonalSnapshot,week:Int,day:Int,date:String)->([StudyBusy],Bool){
        let moves=source.overrides.reschedules
        let cancelled=source.overrides.cancelledCourses
        func origin(_ id:String,_ name:String,_ d:Int?,_ s:Int?)->TimetableCell? {
            let found=source.combineCells.filter{ $0.id==id && $0.courseName==name && (d==nil||$0.day==d!) && (s==nil||$0.sectionIndex==s!) }
            return found.count==1 ? found[0]:nil
        }
        let removed=moves.filter{$0.week==week}.compactMap{origin($0.cellId,$0.courseName,$0.fromDay,$0.fromSection)} +
           cancelled.filter{$0.week==week}.compactMap{origin($0.cellId,$0.courseName,$0.originDay,$0.originSection)}
        var busy:[StudyBusy]=[],uncertain=false
        func append(_ r:StudyInterval?,_ name:String,_ location:String,_ exam:Bool=false){
            if let r,r.valid{busy.append(StudyBusy(interval:r,name:name,location:location,exam:exam))}
            else {uncertain=true}
        }
        for c in source.baseCells where c.day==day && TimetableLogic.isCourseActiveInWeek(c.weeks,targetWeek:week){
            if removed.contains(where:{sameClass(c,$0)}){continue}
            append(slot(c.sectionIndex),c.courseName,c.location)
        }
        for move in moves where move.effectiveTargetWeek==week&&move.toDay==day{
            let original=origin(move.cellId,move.courseName,move.fromDay,move.fromSection)
            append(slot(move.toSection,base:false),move.courseName,move.newLocation ?? original?.location ?? "")
        }
        for c in source.overrides.customCourses where c.day==day&&TimetableLogic.isCourseActiveInWeek(c.weeks,targetWeek:week){
            let r:StudyInterval?
            if !c.startTime.isEmpty || !c.endTime.isEmpty {r=interval(c.startTime,c.endTime)}
            else if c.slotType=="base"{
                if let a=slot(c.sectionIndex),let b=slot(c.sectionIndex+max(1,c.span ?? 1)-1){r=StudyInterval(start:a.start,end:b.end)}
                else{r=nil}
            }else{r=slot(c.sectionIndex,base:false)}
            append(r,c.courseName,c.location)
        }
        for e in source.exams{
            guard let groups=e.time.captureGroups(#"(\d{4})[-/.年](\d{1,2})[-/.月](\d{1,2})"#),groups.count>=3,
                  let y=Int(groups[0]),let m=Int(groups[1]),let d=Int(groups[2]),
                  String(format:"%04d-%02d-%02d",y,m,d)==date else{continue}
            let times=e.time.captureGroups(#"(\d{1,2})[:：](\d{2})\s*(?:[-–—~～]+|至|to)\s*(\d{1,2})[:：](\d{2})"#)
            let r:StudyInterval?
            if let times,times.count>=4{r=interval(times[0]+":"+times[1],times[2]+":"+times[3])}
            else{r=nil}
            append(r,e.courseName,e.location,true)
        }
        return (busy,uncertain)
    }
    private static func compact(_ text:String)->String{text.components(separatedBy:.whitespacesAndNewlines).joined()}
    private static func season(_ text:String)->String{
        guard let g=compact(text).captureGroups(#"^(\d{4})(?:-\d{4})?(?:学年)?(春|秋)"#),g.count>=2 else{return ""}
        return g[0]+g[1]
    }
    static func matches(_ schedule: ClassroomsDayResponse?,week:Int,day:Int,date:String,semester:String,building:String)->Bool{
        guard let s=schedule,s.dayVerified,s.week==week,s.day==day,
              compact(s.buildingName)==compact(building),!season(s.semester).isEmpty,season(s.semester)==season(semester) else{return false}
        let actual=s.date.split(separator:"-").compactMap{Int($0)}
        return actual.count==2 && actual==date.split(separator:"-").dropFirst().compactMap{Int($0)}
    }
    static func campusMismatch(_ campus:String,_ location:String)->Bool{
        let campuses=["西区","南区","东区","北区"]
        guard let a=campuses.first(where:{campus.contains($0)})else{return false}
        return campuses.contains(where:{$0 != a && location.contains($0)})
    }
    static func recommend(source:StudyPersonalSnapshot?,schedule:ClassroomsDayResponse?,week:Int,day:Int,building:String,
                          calendar:SchoolCalendarFile?,now:Date,options:StudyOptions)->StudyRoomResult{
        guard let source,source.scope.realm=="official" else{return .init(message:"先同步完整的个人课表与考试安排")}
        let today=TimetableAcademicScope.campusDate(now)
        guard let semester=calendar?.semesters.first(where:{$0.startDate<=today&&today<=$0.periodEndDate}),
            season(semester.label)==season("\(Int(source.scope.year).map{$0<200 ? $0+1980:$0} ?? 0)"+(source.scope.term=="1" ? "春":"秋")),
            (1...semester.teachingWeeks).contains(week),(1...7).contains(day)else{return .init(message:"请选择当前学期的教学日")}
        let format=DateFormatter();format.locale=Locale(identifier:"en_US_POSIX");format.dateFormat="yyyy-MM-dd";format.timeZone=TimeZone(secondsFromGMT:8*3600)
        var cal=Calendar(identifier:.gregorian);cal.timeZone=format.timeZone
        guard let start=format.date(from:semester.startDate),let target=cal.date(byAdding:.day,value:(week-1)*7+day-1,to:start)else{return .init(message:"所选教学日无法确认")}
        let date=format.string(from:target)
        if date<today{return .init(date:date,message:"所选日期已经结束，请选择今天或未来")}
        guard matches(schedule,week:week,day:day,date:date,semester:semester.label,building:building),let schedule else{return .init(date:date,message:"占用表尚未核对所选楼栋、教学周与日期，请重新查询")}
        guard schedule.rooms.contains(where:{$0.occupancyVerified==true})else{return .init(date:date,message:"教务未返回完整的教室占用格")}
        let (busy,uncertain)=personalBusy(source,week:week,day:day,date:date)
        if uncertain{return .init(date:date,message:"当天存在时间待核实的课程或考试")}
        var opts=options
        if date==today{opts.notBefore=max(opts.notBefore,cal.component(.hour,from:now)*60+cal.component(.minute,from:now))}
        let ranked=schedule.rooms.compactMap{room -> StudyRecommendation? in
            guard let w=windows(room:roomWindows(room,day:day),busy:busy.map(\.interval),options:opts).first else{return nil}
            return .init(room:room,window:w,previous:busy.filter{$0.interval.end<=w.start}.max{$0.interval.end<$1.interval.end},
                next:busy.filter{$0.interval.start>=w.end}.min{$0.interval.start<$1.interval.start})
        }.sorted{
            if $0.window.start != $1.window.start{return $0.window.start<$1.window.start}
            if $0.window.duration != $1.window.duration{return $0.window.duration>$1.window.duration}
            return $0.room.name<$1.room.name
        }
        return .init(date:date,ready:true,message:ranked.isEmpty ? "本楼当天没有满足\(opts.minMinutes)分钟的已核验空档":"",recommendations:Array(ranked.prefix(3)))
    }
}

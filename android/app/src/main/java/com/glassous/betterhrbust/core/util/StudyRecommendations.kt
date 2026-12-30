package com.glassous.betterhrbust.core.util

import com.glassous.betterhrbust.core.model.*
import com.glassous.betterhrbust.core.parser.AcademicParsers
import com.glassous.betterhrbust.feature.timetable.BaseSlots
import com.glassous.betterhrbust.feature.timetable.CombineSlots
import java.time.LocalDate
import java.time.ZonedDateTime
import java.time.ZoneId
import kotlinx.serialization.Serializable

@Serializable data class StudyInterval(val start:Int,val end:Int) { val valid get()=start>=0&&end<=1440&&start<end }
@Serializable data class StudyWindow(val start:Int,val end:Int,val duration:Int)
@Serializable data class StudyOptions(val buffer:Int=15,val minMinutes:Int=45,val notBefore:Int=0)
data class StudyBusy(val interval:StudyInterval,val name:String="",val location:String="",val exam:Boolean=false)
data class StudyRecommendation(val room:ClassroomRoom,val window:StudyWindow,val previous:StudyBusy?,val next:StudyBusy?)
data class StudyPersonalSnapshot(val scope:LegacyTimetableScope,val baseCells:List<TimetableCell>,val overrides:TimetableOverridesPayload,val exams:List<ExamItem>)
data class StudyResult(val date:String="",val ready:Boolean=false,val message:String="",val recommendations:List<StudyRecommendation> = emptyList())
object StudyRecommendations {
    val schoolZone:ZoneId=ZoneId.of("Asia/Shanghai")
    fun clock(m:Int)="%02d:%02d".format(m/60,m%60)
    fun windows(room:List<StudyInterval>,busy:List<StudyInterval>,options:StudyOptions):List<StudyWindow>{
        val sorted=busy.filter{it.valid}.sortedBy{it.start}
        val buffer=options.buffer.coerceIn(0,120)
        val minimum=options.minMinutes.coerceAtLeast(1)
        val result=mutableListOf<StudyWindow>()
        for(w in room.filter{it.valid}){
            var cursor=maxOf(w.start,options.notBefore)
            for(b in sorted){
                val start=b.start-buffer;val end=b.end+buffer
                if(end<=cursor)continue
                if(start>=w.end)break
                if(start-cursor>=minimum) result+=StudyWindow(cursor,start,start-cursor)
                cursor=maxOf(cursor,end)
                if(cursor>=w.end)break
            }
            if(w.end-cursor>=minimum)result+=StudyWindow(cursor,w.end,w.end-cursor)
        }
        return result.sortedWith(compareBy<StudyWindow>{it.start}.thenByDescending{it.duration})
    }
    private fun minute(value:String)=TimetableOverrides.parseTimeToMinutes(value)
    private fun slot(period:Int,base:Boolean=true):StudyInterval? {
        val s=(if(base)BaseSlots else CombineSlots).getOrNull(period-1)?:return null
        return interval(s.start,s.end)
    }
    private fun interval(a:String,b:String):StudyInterval? {
        val start=minute(a)?:return null;val end=minute(b)?:return null
        return StudyInterval(start,end).takeIf{it.valid}
    }
    fun studyable(room:ClassroomRoom)=room.occupancyVerified&&room.scheduleCapacity>0&&
        ("教室" in room.roomType||"自习室" in room.roomType)&&listOf("实验","机房","专用","研究","设计").none{it in room.roomType}
    fun roomWindows(room:ClassroomRoom,day:Int):List<StudyInterval>{
        if(!studyable(room)||day !in 1..7)return emptyList()
        val occupied=room.occupancy.filter{it.day==day}.flatMap{(it.start until it.start+it.span.coerceAtLeast(1)).toList()}.toSet()
        val intervals=mutableListOf<StudyInterval>(); var previous=0
        for(p in 1..12){
            if(p in occupied)continue
            val i=slot(p)?:continue
            val last=intervals.lastOrNull()
            if(last!=null&&p==previous+1&&i.start-last.end<=20)intervals[intervals.lastIndex]=last.copy(end=i.end)
            else intervals+=i
            previous=p
        }
        return intervals
    }
    // The source editor stores large-grid ids. A small-grid id is not a course identity.
    private fun matchesBase(cell:TimetableCell,s:RescheduleSourceMatch):Boolean{
        val periods=s.originBaseSections.ifEmpty{listOf(s.originCombineSection*2-1,s.originCombineSection*2)}
        return cell.day==s.originDay&&cell.sectionIndex in periods&&cell.courseName==s.courseName&&
            (s.courseSeq.isNotBlank()||s.originTeacher.isNotBlank()||s.originLocation.isNotBlank())&&
            (s.courseSeq.isBlank()||s.courseSeq==cell.courseSeq)&&
            (s.originTeacher.isBlank()||s.originTeacher==cell.teacher)&&
            (s.originLocation.isBlank()||s.originLocation==cell.location)
    }
    fun personalBusy(source:StudyPersonalSnapshot,week:Int,day:Int,date:LocalDate):Pair<List<StudyBusy>,Boolean>{
        val overrides=TimetableOverrides.scopeToSemester(source.overrides,source.scope.semesterId)
        val cancelled=overrides.cancelledCourses.filter{it.week==week}
        val moved=overrides.reschedules.filter{it.week==week}
        val result=mutableListOf<StudyBusy>();var uncertain=false
        fun append(i:StudyInterval?,name:String,location:String,exam:Boolean=false){
            if(i==null)uncertain=true else result+=StudyBusy(i,name,location,exam)
        }
        for(c in source.baseCells){
            if(c.day!=day||!AcademicParsers.isCourseActiveInWeek(c.weeks,week))continue
            if(cancelled.any{matchesBase(c,it.sourceMatch)}||moved.any{matchesBase(c,it.sourceMatch)})continue
            append(slot(c.sectionIndex),c.courseName,c.location)
        }
        for(r in overrides.reschedules.filter{TimetableOverrides.effectiveTargetWeek(it)==week&&it.targetDay==day}){
            append(if(r.targetSectionMode=="base")slot(r.targetBaseSection) else slot(r.targetCombineSection,false),r.sourceMatch.courseName,r.location)
        }
        for(c in overrides.customCourses.filter{it.week==week&&it.day==day}){
            val i=when {
                c.timeMode=="custom"->interval(c.startTime,c.endTime)
                c.slotType=="base"->{
                    val a=slot(c.slotPeriod);val b=slot(c.slotPeriod+c.slotSpan.coerceAtLeast(1)-1)
                    if(a==null||b==null)null else StudyInterval(a.start,b.end)
                }
                else->slot(c.slotPeriod,false)
            }
            append(i,c.courseName,c.location)
        }
        for(e in source.exams){
            val p=AcademicParsers.parseExamDateTime(e.time)?:continue
            if(p.date!=date)continue
            val a=p.start;val b=p.end
            val i=if(a==null||b==null)null else StudyInterval(a.hour*60+a.minute,b.hour*60+b.minute).takeIf{it.valid}
            append(i,e.courseName,e.location,true)
        }
        return result to uncertain
    }
    private fun season(s:String)=Regex("""^(\d{4})(?:-\d{4})?(?:学年)?(春|秋)""").find(s.replace(Regex("\\s+"),""))?.groupValues?.let{it[1]+it[2]}.orEmpty()
    fun matches(schedule:ClassroomDaySchedule?,week:Int,day:Int,date:LocalDate,semester:String,building:String):Boolean {
        val returned=schedule?.date?.split("-")?.map{it.toIntOrNull()}?:return false
        return schedule.dayVerified&&schedule.week==week&&schedule.day==day&&returned==listOf(date.monthValue,date.dayOfMonth)&&
            schedule.buildingName.replace(Regex("\\s+"),"")==building.replace(Regex("\\s+"),"")&&season(schedule.semester).isNotEmpty()&&season(schedule.semester)==season(semester)
    }
    fun campusMismatch(campus:String,location:String):Boolean{
        val campuses=listOf("西区","南区","东区","北区")
        val home=campuses.firstOrNull{it in campus}?:return false
        return campuses.any{it!=home&&it in location}
    }
    fun recommend(source:StudyPersonalSnapshot?,schedule:ClassroomDaySchedule?,week:Int,day:Int,building:String,
                  now:ZonedDateTime,options:StudyOptions):StudyResult{
        val local=now.withZoneSameInstant(schoolZone);val today=local.toLocalDate()
        if(source==null)return StudyResult(message="先同步完整的个人课表与考试安排")
        val semester=SchoolCalendar.semesterOn(today)?:return StudyResult(message="请选择校历已收录的教学日")
        if(SchoolCalendar.semesterIdOf(semester.label)!=source.scope.semesterId||week !in 1..semester.weeks||day !in 1..7)return StudyResult(message="请选择当前学期的教学日")
        val date=semester.start.plusDays(((week-1)*7+day-1).toLong())
        if(date<today)return StudyResult(date.toString(),message="所选日期已经结束，请选择今天或未来")
        if(!matches(schedule,week,day,date,semester.label,building))return StudyResult(date.toString(),message="占用表尚未核对所选楼栋、教学周与日期，请重新查询")
        val rooms=schedule!!.rooms
        if(rooms.none{it.occupancyVerified})return StudyResult(date.toString(),message="教务未返回完整的教室占用格")
        val (busy,uncertain)=personalBusy(source,week,day,date)
        if(uncertain)return StudyResult(date.toString(),message="当天存在时间待核实的课程或考试")
        val params=if(date==today)options.copy(notBefore=maxOf(options.notBefore,local.hour*60+local.minute))else options
        val ranked=rooms.mapNotNull{r->
            val w=windows(roomWindows(r,day),busy.map{it.interval},params).firstOrNull()?:return@mapNotNull null
            StudyRecommendation(r,w,busy.filter{it.interval.end<=w.start}.maxByOrNull{it.interval.end},
                busy.filter{it.interval.start>=w.end}.minByOrNull{it.interval.start})
        }.sortedWith(compareBy<StudyRecommendation>{it.window.start}.thenByDescending{it.window.duration}.thenBy{it.room.name}).take(3)
        return StudyResult(date.toString(),true,if(ranked.isEmpty())"本楼当天没有满足${options.minMinutes}分钟的已核验空档" else "",ranked)
    }
}

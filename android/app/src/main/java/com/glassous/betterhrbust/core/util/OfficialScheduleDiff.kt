package com.glassous.betterhrbust.core.util

import com.glassous.betterhrbust.core.model.*
import com.glassous.betterhrbust.core.parser.AcademicParsers
import com.glassous.betterhrbust.feature.timetable.DayNames
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json

/** Identical curriculum semantics to Web/Go/iOS. Login generation gates writes but is not part of the term archive key. */
val LegacyTimetableScope.officialScheduleKey: String
    get() = Json.encodeToString(listOf(account, studentId, semesterId))

object OfficialScheduleDiff {
    private fun text(s: String) = s.trim().replace(Regex("[\\s\\p{Z}]+"), " ")
    private fun row(cell: TimetableCell) = OfficialScheduleRow(text(cell.courseName), text(cell.courseSeq),
        text(cell.teacher), text(cell.hoursType), cell.day, cell.sectionIndex, text(cell.weeks), text(cell.location))
    private val OfficialScheduleRow.identity get() = listOf(courseName, courseSeq, teacher, hoursType)
    private val OfficialScheduleRow.slot get() = day to sectionIndex
    private val OfficialScheduleRow.orderKey get() =
        listOf(courseName, courseSeq, teacher, hoursType, day.toString(), sectionIndex.toString(), weeks, location).joinToString("\u001f")

    fun rows(cells: List<TimetableCell>): List<OfficialScheduleRow>? {
        if (cells.any { it.isCustomCourse || it.isRescheduled || it.isCancelled || it.isMovedOut || it.isExam }) return null
        val rows = cells.map(::row)
        return rows.takeIf { it.all(OfficialScheduleRow::valid) }?.sortedBy { it.orderKey }
    }
    fun advance(old: OfficialScheduleJournal?, scope: String, cells: List<TimetableCell>): OfficialScheduleJournal? {
        if (scope.isBlank()) return old
        val latest = rows(cells) ?: return old
        if (old == null || !old.valid() || old.scope != scope)
            return OfficialScheduleJournal(scope=scope, reference=latest, latest=latest, read=true)
        if (old.latest == latest) return old
        return old.copy(reference=if (old.read) old.latest else old.reference, latest=latest, read=false)
    }
    fun revision(journal: OfficialScheduleJournal): String = Json.encodeToString(journal.copy(read=false))
    fun visible(journal: OfficialScheduleJournal?, scope: LegacyTimetableScope?): OfficialScheduleJournal? =
        journal?.takeIf { scope != null && it.valid() && it.scope == scope.officialScheduleKey }

    private fun pair(a: OfficialScheduleRow,b: OfficialScheduleRow): OfficialScheduleChange {
        val label = buildList {
            if (a.day != b.day || a.sectionIndex != b.sectionIndex || a.weeks != b.weeks) add("时间调整")
            if (a.location != b.location) add("教室调整")
        }.joinToString("、")
        return OfficialScheduleChange(label,a,b)
    }

    fun changes(before: List<OfficialScheduleRow>, after: List<OfficialScheduleRow>): List<OfficialScheduleChange> {
        val counts=before.groupingBy { it }.eachCount().toMutableMap()
        val fresh=mutableListOf<OfficialScheduleRow>()
        for (row in after) {
            val count=counts[row]?:0
            if(count>0) counts[row]=count-1 else fresh+=row
        }
        val prior=mutableListOf<OfficialScheduleRow>()
        for(row in before) {
            val count=counts[row]?:0
            if(count>0){prior+=row;counts[row]=count-1}
        }
        val oldGroups=prior.groupBy{it.identity}
        val newGroups=fresh.groupBy{it.identity}
        val order=(prior+fresh).map{it.identity}.distinct()
        return buildList {
            for(identity in order) {
                var a=oldGroups[identity].orEmpty()
                var b=newGroups[identity].orEmpty()
                if(identity[1].isNotEmpty()||identity[2].isNotEmpty()) {
                    val aSlots=a.indices.groupBy { a[it].slot }
                    val bSlots=b.indices.groupBy { b[it].slot }
                    val usedA=mutableSetOf<Int>();val usedB=mutableSetOf<Int>()
                    for(i in a.indices) {
                        val target=bSlots[a[i].slot]
                        if(aSlots[a[i].slot]?.size==1&&target?.size==1) {
                            val j=target.single()
                            add(pair(a[i],b[j]));usedA+=i;usedB+=j
                        }
                    }
                    a=a.filterIndexed{i,_->i !in usedA}
                    b=b.filterIndexed{i,_->i !in usedB}
                    if(a.size==1&&b.size==1){add(pair(a.single(),b.single()));continue}
                }
                a.forEach{add(OfficialScheduleChange("移出课表",before=it))}
                b.forEach{add(OfficialScheduleChange("新增排课",after=it))}
            }
        }
    }

    fun describe(row: OfficialScheduleRow): String =
        if (!row.valid()) "" else "${DayNames[row.day-1]}第${row.sectionIndex}大节 · ${row.weeks.ifBlank{"周次未注明"}} · ${row.location.ifBlank{"教室待定"}}"

    fun changes(journal: OfficialScheduleJournal, overrides: TimetableOverridesPayload): List<OfficialScheduleChange> =
        changes(journal.reference,journal.latest).map{change->
            val row=change.before?:return@map change
            fun match(s:RescheduleSourceMatch,week:Int):Boolean {
                val seq=text(s.courseSeq);val teacher=text(s.originTeacher);val room=text(s.originLocation)
                return text(s.courseName)==row.courseName&&(seq.isNotEmpty()||teacher.isNotEmpty())&&
                    (seq.isEmpty()||seq==row.courseSeq)&&(teacher.isEmpty()||teacher==row.teacher)&&
                    s.originDay==row.day&&s.originCombineSection==row.sectionIndex&&
                    (room.isEmpty()||room==row.location)&&AcademicParsers.isCourseActiveInWeek(row.weeks,week)
            }
            val notes=buildList{
                for(move in overrides.reschedules) {
                    if(!match(move.sourceMatch,move.week)||move.targetDay !in 1..7)continue
                    val targetWeek=move.targetWeek.takeIf{it>0}?:move.week
                    val prefix=if(targetWeek==move.week)"" else "第${targetWeek}周 "
                    val section=if(move.targetSectionMode=="base")"${move.targetBaseSection}小节" else "${move.targetCombineSection}大节"
                    val room=if(move.location.isBlank())"" else " · ${move.location}"
                    add("第${move.week}周已调到" + prefix + DayNames[move.targetDay-1]+"第"+section+room)
                }
                for(cancel in overrides.cancelledCourses)if(match(cancel.sourceMatch,cancel.week))add("第${cancel.week}周已标记为停课")
            }
            change.copy(notes=notes.takeIf{it.isNotEmpty()})
        }
}

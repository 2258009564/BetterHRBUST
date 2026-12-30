package com.glassous.betterhrbust.core.util

import com.glassous.betterhrbust.core.model.*
import com.glassous.betterhrbust.core.parser.AcademicParsers
import java.io.File
import java.time.LocalDate
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import org.junit.Assert.*
import org.junit.Test

class OfficialScheduleDiffTest {
    @Serializable private data class Fixture(val cases: List<Case>)
    @Serializable private data class Case(val name:String,val before:List<OfficialScheduleRow>,
        val after:List<OfficialScheduleRow>,val expected:List<OfficialScheduleChange>)
    private val json = Json { ignoreUnknownKeys=true }
    private fun cell(r:OfficialScheduleRow)=TimetableCell(id="grid-id",courseId="not-course-id",day=r.day,sectionIndex=r.sectionIndex,
        sectionLabel="",courseName=r.courseName,courseSeq=r.courseSeq,location=r.location,teacher=r.teacher,weeks=r.weeks,hoursType=r.hoursType)
    private fun base()=TimetableCell(id="grid",courseId="position",day=1,sectionIndex=1,sectionLabel="",courseName="算法",
        courseSeq="2",location="A310",teacher="教师甲",weeks="1-16周(单)",hoursType="讲课")
    private fun rootFile(path:String)=listOf(File(path),File("../../$path"),File("../$path")).first{it.isFile}
    @Test fun sharedOfficialChanges() {
        val fixture=json.decodeFromString<Fixture>(rootFile("shared/testdata/official-schedule-changes.json").readText())
        for(item in fixture.cases){
            val initial=OfficialScheduleDiff.advance(null,"A",item.before.map(::cell))!!
            assertTrue(initial.read)
            assertTrue(OfficialScheduleDiff.changes(initial.reference,initial.latest).isEmpty())
            val next=OfficialScheduleDiff.advance(initial,"A",item.after.map(::cell))!!
            assertEquals(item.name,item.expected,OfficialScheduleDiff.changes(next.reference,next.latest))
        }
    }
    @Test fun unreadAccumulatorAndStaleAcknowledgement() {
        val first=base(); val second=first.copy(day=2)
        var journal=OfficialScheduleDiff.advance(null,"A",listOf(first))!!
        journal=OfficialScheduleDiff.advance(journal,"A",listOf(second))!!
        journal=OfficialScheduleDiff.advance(journal,"A",listOf(second.copy(day=3)))!!
        assertEquals(1,journal.reference.first().day)
        assertEquals(3,journal.latest.first().day)
        val rev=OfficialScheduleDiff.revision(journal)
        val read=journal.copy(read=true)
        assertEquals(rev,OfficialScheduleDiff.revision(read))
        assertEquals(read,OfficialScheduleDiff.advance(read,"A",listOf(second.copy(day=3))))
        val next=OfficialScheduleDiff.advance(read,"A",listOf(second.copy(day=4)))!!
        assertNotEquals(rev,OfficialScheduleDiff.revision(next))
        assertEquals(3,next.reference.first().day)
        assertTrue(OfficialScheduleDiff.advance(read,"B",listOf(first))!!.read)
        assertEquals(read,OfficialScheduleDiff.advance(read,"A",listOf(first.copy(day=8))))
        assertEquals(read,OfficialScheduleDiff.advance(read,"A",listOf(first.copy(isCustomCourse=true))))
    }
    @Test fun localNotesUseExactSourceAndActiveWeek() {
        val first=base()
        val journal=OfficialScheduleDiff.advance(OfficialScheduleDiff.advance(null,"A",listOf(first)),"A",listOf(first.copy(location="B407")))!!
        val source=RescheduleSourceMatch(courseName="算法",courseSeq="2",originTeacher="教师甲",
            originDay=1,originCombineSection=1,originLocation="A310")
        val move=TimetableRescheduleEntry("m",week=3,targetWeek=4,sourceMatch=source,targetDay=2,targetCombineSection=3,location="B205")
        val overrides=TimetableOverridesPayload(reschedules=listOf(move,move.copy(week=2),move.copy(sourceMatch=source.copy(courseSeq="9"))),
            cancelledCourses=listOf(CancelledCourseEntry(id="c",week=3,sourceMatch=source)))
        val notes=OfficialScheduleDiff.changes(journal,overrides).first().notes!!
        assertEquals(2,notes.size)
        assertTrue(notes.first().contains("第4周"))
        assertTrue(notes.first().contains("B205"))
        assertEquals(3,overrides.reschedules.size)
    }
    @Test fun firstActualPairRequiresBothCompleteGrids() {
        val actual=rootFile("android/app/src/test/resources/fixtures/0032-timetable.student.html").readText()
        assertTrue(AcademicParsers.parseTimetable(actual).completeGrid)
        assertFalse(AcademicParsers.parseTimetable(actual,expectedRows=12).completeGrid)
        fun empty(rows:Int)=buildString {
            append("<table id='timetable'>")
            for(i in 1..rows){
                append("<tr class='infolist_hr_common'><th>节次</th>")
                for(d in 1..7)append("<td id='$d-$i'>&nbsp;</td>")
                append("</tr>")
            }
            append("</table>")
        }
        assertTrue(AcademicParsers.parseTimetable(empty(12),expectedRows=12).completeGrid)
        assertFalse(AcademicParsers.parseTimetable(empty(11),expectedRows=12).completeGrid)
    }
    @Test fun currentTermOnlyWearSummaryScope() {
        val now=LocalDate.parse("2026-12-30")
        val a=LegacyTimetableScope.capture("A","A","1",10,"46","2","direct","2026-12-30",now)!!
        val b=a.copy(account="B",studentId="2")
        val journal=OfficialScheduleDiff.advance(null,a.officialScheduleKey,listOf(base()))!!
        assertNotNull(OfficialScheduleDiff.visible(journal,a.copy(loginAt=11)))
        assertNull(OfficialScheduleDiff.visible(journal,b))
        assertNull(OfficialScheduleDiff.visible(journal,a.copy(semesterId="2027-1")))
        assertNull(OfficialScheduleDiff.visible(journal,null))
    }
}

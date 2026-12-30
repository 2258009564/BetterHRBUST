package com.glassous.betterhrbust.core.util

import org.junit.Assert.*
import org.junit.Test
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import com.glassous.betterhrbust.core.model.*
import com.glassous.betterhrbust.core.parser.AcademicParsers
import java.io.File
import java.time.LocalDate
import java.time.ZonedDateTime
import java.time.ZoneId
class StudyRecommendationsTest {
    @Serializable private data class Fixture(val cases:List<Case>)
    @Serializable private data class Case(val name:String,val roomWindows:List<StudyInterval>,val busy:List<StudyInterval>,val options:StudyOptions,val expected:List<StudyWindow>)
    private fun locate(path:String)=listOf(File(path),File("../../$path"),File("../$path")).first{it.isFile}
    private val scope=LegacyTimetableScope("sample-a","101",10,"2026-2")
    private fun cell()=TimetableCell(id="base-1",courseId="base",day=1,sectionIndex=1,sectionLabel="",courseName="算法",
        courseSeq="1",location="西区A310",teacher="教师甲",weeks="1-19周",hoursType="讲课")
    @Test fun sharedVectors(){
        val fixture=Json { ignoreUnknownKeys=true }.decodeFromString(Fixture.serializer(),locate("shared/testdata/study-windows.json").readText())
        for(c in fixture.cases)assertEquals(c.name,c.expected,StudyRecommendations.windows(c.roomWindows,c.busy,c.options))
    }
    @Test fun actualRoomParserAndDates(){
        val html=locate("android/app/src/test/resources/fixtures/0043-classroom.week.html").readText()
        val schedule=AcademicParsers.parseClassroomDaySchedule(html,1)
        assertTrue(schedule.dayVerified)
        assertTrue(schedule.rooms.all{it.occupancyVerified})
        assertTrue(schedule.rooms.any{StudyRecommendations.studyable(it)})
        assertFalse(AcademicParsers.parseClassroomDaySchedule(html.replace("周一(11-02)",""),1).dayVerified)
        val date=LocalDate.parse("2026-11-02")
        assertTrue(StudyRecommendations.matches(schedule,10,1,date,"2026 秋","西区一号楼"))
        assertFalse(StudyRecommendations.matches(schedule.copy(dayVerified=false),10,1,date,"2026 秋","西区一号楼"))
        val source=StudyPersonalSnapshot(scope,listOf(cell()),TimetableOverridesPayload(),emptyList())
        val now=ZonedDateTime.of(2026,11,1,23,0,0,0,ZoneId.of("UTC"))
        val result=StudyRecommendations.recommend(source,schedule,10,1,"西区一号楼",now,StudyOptions())
        assertTrue(result.ready)
        assertTrue(result.recommendations.isNotEmpty())
        assertEquals("2026-11-02",result.date)
        assertFalse(StudyRecommendations.recommend(source,schedule.copy(buildingName="南区"),10,1,"西区一号楼",now,StudyOptions()).ready)
        assertFalse(StudyRecommendations.recommend(source,schedule.copy(dayVerified=false),10,1,"西区一号楼",now,StudyOptions()).ready)
    }
    @Test fun personalBusyUsesBaseSlotsAndPhysicalLocalEdits(){
        val sourceMatch=RescheduleSourceMatch(courseName="算法",courseSeq="1",originDay=1,originBaseSections=listOf(1,2),originTeacher="教师甲",originLocation="西区A310")
        val move=TimetableRescheduleEntry("move",week=10,targetWeek=10,sourceMatch=sourceMatch,targetDay=1,targetSectionMode="combine",targetCombineSection=3,targetBaseSection=5,location="南区B407",semesterId="2026-2")
        val custom=CustomCourseEntry("custom",courseName="独立实验",week=10,day=1,timeMode="custom",startTime="16:00",endTime="16:40",semesterId="2026-2")
        val exams=listOf(ExamItem("e","考试","2026-11-02 18:10-19:00","A",""),ExamItem("u","待定","2026-11-02","",""))
        val source=StudyPersonalSnapshot(scope,listOf(cell()),TimetableOverridesPayload(reschedules=listOf(move),customCourses=listOf(custom)),exams)
        val (busy,uncertain)=StudyRecommendations.personalBusy(source,10,1,LocalDate.parse("2026-11-02"))
        assertTrue(uncertain)
        assertEquals(mapOf("算法" to StudyInterval(810,910),"独立实验" to StudyInterval(960,1000),"考试" to StudyInterval(1090,1140)),busy.associate{it.name to it.interval})
        assertTrue(StudyRecommendations.campusMismatch("西区","南区B407"))
        val next=source.copy(overrides=TimetableOverridesPayload(reschedules=listOf(move.copy(semesterId="2027-1"))))
        assertTrue(StudyRecommendations.personalBusy(next,10,1,LocalDate.parse("2026-11-02")).first.any{it.name=="算法"&&it.interval==StudyInterval(490,535)})
    }
    @Test fun watchPreviewExpiresAndRevalidatesSource(){
        val source=StudyPersonalSnapshot(scope,listOf(cell()),TimetableOverridesPayload(),emptyList())
        val now=ZonedDateTime.of(2026,11,2,8,0,0,0,StudyRecommendations.schoolZone).toInstant().toEpochMilli()
        val room=ClassroomRoom(id="1",name="西1-301",roomType="多媒体教室",scheduleCapacity=40,occupancyVerified=true)
        val rec=StudyRecommendation(room,StudyWindow(545,710,165),null,null)
        val result=StudyResult("2026-11-02",true,recommendations=listOf(rec))
        assertTrue(StudyWatchPreviewRegistry.publish(result,source,now,now))
        val table=TimetableResult(cells=listOf(cell()),completeGrid=true,verifiedBaseCells=source.baseCells,studyPairConfirmed=true)
        assertNotNull(StudyWatchPreviewRegistry.visible(scope,table,source.overrides,emptyList(),now+100))
        assertNull(StudyWatchPreviewRegistry.visible(scope.copy(account="sample-b"),table,source.overrides,emptyList(),now+100))
        assertNull(StudyWatchPreviewRegistry.visible(scope,table.copy(studyPairConfirmed=false),source.overrides,emptyList(),now+100))
        assertNull(StudyWatchPreviewRegistry.visible(scope,table.copy(verifiedBaseCells=emptyList()),source.overrides,emptyList(),now+100))
        assertNull(StudyWatchPreviewRegistry.visible(scope,table,source.overrides,emptyList(),now+600_000L))
        StudyWatchPreviewRegistry.publish(null,null,0L,now)
    }
}

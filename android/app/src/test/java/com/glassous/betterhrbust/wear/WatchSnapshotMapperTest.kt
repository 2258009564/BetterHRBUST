package com.glassous.betterhrbust.wear

import com.glassous.betterhrbust.core.datastore.AppPreferences
import com.glassous.betterhrbust.core.model.ExamItem
import com.glassous.betterhrbust.wear.contract.WatchSnapshot
import com.glassous.betterhrbust.widget.WidgetCourse
import com.glassous.betterhrbust.widget.WidgetSnapshot
import org.junit.Assert.assertTrue
import org.junit.Assert.assertFalse
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Test
import java.time.LocalDate
import java.time.LocalTime
import java.time.ZoneId

class WatchSnapshotMapperTest {
    @Test
    fun `maps courses timestamps and sorted exams`() {
        val date = LocalDate.of(2026, 12, 29)
        val zone = ZoneId.of("Asia/Shanghai")
        val snapshot = WidgetSnapshot(
            prefs = AppPreferences(),
            date = date,
            time = LocalTime.of(8, 0),
            week = 16,
            today = listOf(
                WidgetCourse("高等数学", "东1-201", "08:10–09:50", ongoing = false, tag = "调课")
            ),
            tomorrow = listOf(
                WidgetCourse("数据结构", "主楼305", "10:10–11:50", ongoing = false)
            ),
            tomorrowUnknown = false,
            dayAfterTomorrow = emptyList(),
            dayAfterTomorrowUnknown = false,
            semesterCoursesFinished = false,
            hasUpcomingExams = true,
            isWinterHoliday = false,
            message = "",
            upcomingExams = listOf(
                ExamItem("c2", "编译原理", "2027-01-10 09:00", "东2-301", "必修", countdownDays = 12, isUpcoming = true),
                ExamItem("c1", "操作系统", "2027-01-03 14:00", "主楼201", "必修", countdownDays = 5, isUpcoming = true),
                ExamItem("c0", "已考科目", "2026-12-20 09:00", "主楼101", "必修", countdownDays = -9, isUpcoming = false)
            )
        )

        val mapped = WatchSnapshotMapper.fromWidgetSnapshot(snapshot, nowEpochMs = 12345L, zoneId = zone)
        assertEquals(16, mapped.teachingWeek)
        assertEquals("2026-12-29", mapped.dateIso)
        assertEquals(WatchSnapshot.HOLIDAY_NONE, mapped.holidayState)
        assertEquals(1, mapped.today.size)
        assertNotNull(mapped.today.first().startEpochMs)
        assertNotNull(mapped.today.first().endEpochMs)
        assertEquals(2, mapped.upcomingExams.size)
        assertEquals("操作系统", mapped.upcomingExams.first().courseName)
    }

    @Test
    fun `maps winter holiday state`() {
        val snapshot = WidgetSnapshot(
            prefs = AppPreferences(),
            date = LocalDate.of(2027, 1, 20),
            time = LocalTime.of(10, 0),
            week = null,
            today = emptyList(),
            tomorrow = emptyList(),
            tomorrowUnknown = false,
            dayAfterTomorrow = emptyList(),
            dayAfterTomorrowUnknown = false,
            semesterCoursesFinished = true,
            hasUpcomingExams = false,
            isWinterHoliday = true,
            message = ""
        )
        val mapped = WatchSnapshotMapper.fromWidgetSnapshot(snapshot)
        assertEquals(WatchSnapshot.HOLIDAY_WINTER, mapped.holidayState)
    }

    @Test
    fun `maps official schedule changes without requiring watch-side edits`() {
        val snapshot = WidgetSnapshot(
            prefs = AppPreferences(), date = LocalDate.of(2026, 12, 30), time = LocalTime.NOON,
            week = 17, today = emptyList(), tomorrow = emptyList(), tomorrowUnknown = false,
            dayAfterTomorrow = emptyList(), dayAfterTomorrowUnknown = false, semesterCoursesFinished = false,
            hasUpcomingExams = false, isWinterHoliday = false, message = "",
            scheduleChangeCount = 2, scheduleChangesUnread = true, scheduleChangePreview = "算法 · 教室调整")
        val mapped = WatchSnapshotMapper.fromWidgetSnapshot(snapshot)
        assertEquals(2, mapped.scheduleChangeCount)
        assertTrue(mapped.scheduleChangesUnread)
        assertEquals("算法 · 教室调整", mapped.scheduleChangePreview)
        assertFalse(WatchSnapshotMapper.fromWidgetSnapshot(snapshot.copy(scheduleChangesUnread = false)).scheduleChangesUnread)
    }
    @Test
    fun `maps only a live phone study recommendation`() {
        val snapshot = WidgetSnapshot(
            prefs = AppPreferences(), date = LocalDate.of(2026, 12, 30), time = LocalTime.NOON,
            week = 17,today=emptyList(),tomorrow=emptyList(),tomorrowUnknown=false,
            dayAfterTomorrow=emptyList(),dayAfterTomorrowUnknown=false,semesterCoursesFinished=false,
            hasUpcomingExams=false,isWinterHoliday=false,message="",
            studyRoom="西1-301",studyTime="09:10–09:55",studyQueriedAt=1000L,studyExpiresAt=601000L)
        val active=WatchSnapshotMapper.fromWidgetSnapshot(snapshot,nowEpochMs=2000L)
        assertEquals("西1-301",active.studyRoom)
        assertTrue(active.hasCurrentStudyRecommendation(2000L))
        val expired=WatchSnapshotMapper.fromWidgetSnapshot(snapshot,nowEpochMs=601000L)
        assertEquals("",expired.studyRoom)
        assertFalse(expired.hasCurrentStudyRecommendation(601000L))
    }
}

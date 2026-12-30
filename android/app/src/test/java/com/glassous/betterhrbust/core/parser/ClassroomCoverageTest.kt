package com.glassous.betterhrbust.core.parser

import org.junit.Assert.*
import org.junit.Test

class ClassroomCoverageTest {
    private fun room(name: String, sections: Int = 12, busy: Int = 0): String {
        val header = (1..12).joinToString("") { "<td>第${it}节</td>" }
        val body = (1..sections).joinToString("") { if(it <= busy) "<td><font color='#FF0000'>●</font></td>" else "<td>&nbsp;</td>" }
        return "<tr><td>$name</td><td>40</td><td>40</td><td>20</td><td>排椅</td><td>普通教室</td><td><table><tr>$header</tr><tr>$body</tr></table></td></tr>"
    }
    private fun schedule(day:Int, vararg rooms:String) = AcademicParsers.parseClassroomDaySchedule(
        "<table id='title'><tr><td><div>2026秋示例楼 第10周 ${listOf("周一","周二","周三","周四","周五","周六","周日")[day-1]}(11-${(day+1).toString().padStart(2,'0')}) 教室占用维护</div></td></tr></table><table class='infolist_tab'>${rooms.joinToString("")}</table>",day)
    @Test fun missingRoomAndTruncatedGridAreUnknown() {
        val schedules = mapOf(1 to schedule(1,room("示例A",busy=2),room("示例B",sections=8)),2 to schedule(2,room("示例B")),3 to schedule(3,room("示例A",busy=12)))
        val week = ClassroomCoverage.summarize(schedules,10).associateBy { it.room.name }
        assertEquals(10,week.getValue("示例A").freeSpan)
        assertEquals(setOf(1,3),week.getValue("示例A").knownDays)
        assertEquals(12,week.getValue("示例B").freeSpan)
        assertFalse(week.getValue("示例B").allFree)
        val monday = ClassroomCoverage.summarize(schedules,10,1).associateBy { it.room.name }
        assertEquals(0,monday.getValue("示例B").freeSpan)
        assertEquals(listOf(1),monday.getValue("示例B").unknownDays)
        assertFalse(monday.getValue("示例B").allFree)
        assertTrue(ClassroomCoverage.summarize(schedules,10,2).single().allFree)
    }
    @Test fun completeWeekFreeAndWrongWeekNotTrusted() {
        val schedules = (1..7).associateWith { schedule(it,room("示例C")) }
        val complete=ClassroomCoverage.summarize(schedules,10).single()
        assertEquals(84,complete.freeSpan)
        assertTrue(complete.allFree)
        val wrong = ClassroomCoverage.summarize(schedules,11).single()
        assertEquals(0,wrong.freeSpan)
        assertEquals((1..7).toList(),wrong.unknownDays)
    }
    @Test fun explicitlyDifferentBuildingCannotSupplySelectedRoomAvailability() {
        val response = schedule(1,room("其他楼教室")).copy(buildingName="其他楼")
        assertTrue(ClassroomCoverage.responseError(response,10,1,"示例楼")!!.contains("其他教学楼"))
        val wrong = ClassroomCoverage.summarize(mapOf(1 to response),10,1,"示例楼").single()
        assertEquals(0,wrong.freeSpan)
        assertFalse(wrong.allFree)
        assertNull(ClassroomCoverage.responseError(schedule(1,room("示例教室")),10,1,"示 例 楼"))
    }

}

package com.glassous.betterhrbust.core.parser

import com.glassous.betterhrbust.core.model.ClassroomDaySchedule
import com.glassous.betterhrbust.core.model.ClassroomRoom

/** A room's schedule is only known on dates with its own complete 12-cell response. */
data class ClassroomCoverageSummary(
    val room: ClassroomRoom,
    val knownDays: Set<Int>,
    val unknownDays: List<Int>,
    val ranges: List<ClassroomFreeRange>,
    val labels: List<String>,
    val occupiedCount: Int,
    val freeSpan: Int,
    val longestSlot: Int
) {
    val allFree: Boolean get() = knownDays.isNotEmpty() && unknownDays.isEmpty() && occupiedCount == 0
}

object ClassroomCoverage {
    fun responseError(schedule: ClassroomDaySchedule, week: Int, day: Int, buildingName: String = ""): String? {
        if (!schedule.dayVerified && schedule.rooms.isEmpty()) return "教务未返回教室占用表，请重新查询"
        if (!schedule.dayVerified) return null
        fun compact(value: String) = value.filterNot(Char::isWhitespace)
        if (buildingName.isNotBlank() && compact(schedule.buildingName) != compact(buildingName))
            return "教务返回了其他教学楼（${schedule.buildingName.ifBlank { "未知" }}），请重新查询 $buildingName"
        if (schedule.week != week || schedule.day != day) return "教务返回的周次或日期不符，请重新查询"
        return null
    }

    fun summarize(schedules: Map<Int, ClassroomDaySchedule>, week: Int, dayFilter: Int? = null, buildingName: String = ""): List<ClassroomCoverageSummary> {
        val days = dayFilter?.let { listOf(it) } ?: (1..7).toList()
        data class Entry(val room: ClassroomRoom, val known: Set<Int>)
        val merged = LinkedHashMap<String, Entry>()
        for (day in days) {
            val schedule = schedules[day] ?: continue
            val headingMatches = schedule.dayVerified && responseError(schedule,week,day,buildingName) == null
            for (room in schedule.rooms) {
                val key = room.id.ifBlank { room.name }
                val entry = merged[key] ?: Entry(room.copy(occupancy = emptyList()), emptySet())
                if (headingMatches && room.occupancyVerified) {
                    merged[key] = Entry(entry.room.copy(occupancy = entry.room.occupancy + room.occupancy.filter { it.day == day }), entry.known + day)
                } else {
                    merged[key] = entry
                }
            }
        }
        return merged.values.map { (room, known) ->
            val ranges = known.sorted().flatMap { ClassroomScheduleLogic.dayRanges(room.occupancy,it,minSpan = 1) }
            ClassroomCoverageSummary(room, known, days.filterNot { it in known }, ranges,
                ranges.map(ClassroomScheduleLogic::formatRange),ClassroomScheduleLogic.occupiedSections(room.occupancy),
                ranges.sumOf { it.span }, ranges.maxOfOrNull { it.span } ?: 0)
        }.sortedWith(compareByDescending<ClassroomCoverageSummary> { it.freeSpan }.thenBy { it.occupiedCount }.thenBy { it.room.name })
    }
}

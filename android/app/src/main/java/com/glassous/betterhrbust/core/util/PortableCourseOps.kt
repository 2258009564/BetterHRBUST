package com.glassous.betterhrbust.core.util

import com.glassous.betterhrbust.core.model.CustomCourseEntry
import com.glassous.betterhrbust.core.model.TimetableOverridesPayload

/** Pure adapter used by the Room transaction. Never copies a source account or stored IDs. */
object PortableCourseOps {
    fun export(payload: TimetableOverridesPayload, semester: String): List<PortableBackup.Course> =
        payload.customCourses.filter { it.semesterId == semester }.map(::course)

    fun course(entry: CustomCourseEntry): PortableBackup.Course {
        val schedule = TimetableOverrides.resolveCustomCourseSchedule(entry)
        return PortableBackup.Course(entry.courseName, entry.category, entry.week, entry.day,
            schedule.startTime, schedule.endTime, entry.location, entry.teacher, entry.note).also {
            require(it.valid()) { "存在无效手动课程，请先检查课程时段" }
        }
    }

    fun merge(
        file: PortableBackup.File, semester: String, current: TimetableOverridesPayload,
        now: Long, createID: () -> String = { java.util.UUID.randomUUID().toString() }
    ): Pair<TimetableOverridesPayload, PortableBackup.Plan> {
        val plan=PortableBackup.plan(file,semester,export(current,semester))
        val entries=plan.added.map { c ->
            CustomCourseEntry(
                id = createID(), category = c.category, courseName = c.name,
                location = c.location, teacher = c.teacher, week = c.week, day = c.day,
                timeMode = "custom", slotType = "combine", slotPeriod = 1, slotSpan = 1,
                startTime = c.start, endTime = c.end, note = c.note, semesterId = semester,
                createdAt = now, updatedAt = now
            )
        }
        return current.copy(customCourses=current.customCourses+entries) to plan
    }
}

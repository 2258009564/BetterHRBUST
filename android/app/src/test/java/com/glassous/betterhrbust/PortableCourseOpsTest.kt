package com.glassous.betterhrbust

import com.glassous.betterhrbust.core.model.CustomCourseEntry
import com.glassous.betterhrbust.core.model.TimetableOverridesPayload
import com.glassous.betterhrbust.core.util.PortableBackup
import com.glassous.betterhrbust.core.util.PortableCourseOps
import org.junit.Assert.*
import org.junit.Test

class PortableCourseOpsTest {
    @Test fun exactSlotsAndImportMergeAreScopedAndIdempotent() {
        val a=CustomCourseEntry("a",courseName="已有",semesterId="2026-2",week=3,day=1,slotType="base",slotPeriod=2,slotSpan=2)
        val b=a.copy(semesterId="2027-1",courseName="其他学期")
        val legacy=a.copy(semesterId="",courseName="旧记录")
        val payload=TimetableOverridesPayload(customCourses=listOf(a,b,legacy))
        val original=PortableCourseOps.export(payload,"2026-2").single()
        assertEquals("09:05",original.start);assertEquals("10:55",original.end)
        val extra=original.copy(name="新增🙂",start="12:00",end="13:00",note=" 保留首尾空格\n")
        val file=PortableBackup.File(semester="2026-2",courses=listOf(original,extra,extra))
        val (next,plan)=PortableCourseOps.merge(file,"2026-2",payload,100){"new"}
        assertEquals(PortableBackup.Plan(listOf(extra),2),plan)
        assertEquals(listOf(a,b,legacy),next.customCourses.take(3))
        assertEquals("2026-2",next.customCourses.last().semesterId)
        assertEquals(listOf(original,extra),PortableCourseOps.export(next,"2026-2"))
        assertEquals(emptyList<PortableBackup.Course>(),PortableCourseOps.merge(file,"2026-2",next,100).second.added)
        assertTrue(runCatching {PortableCourseOps.merge(file,"2027-1",payload,100)}.isFailure)
    }
}

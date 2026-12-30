package com.glassous.betterhrbust.feature.program

import com.glassous.betterhrbust.core.model.*
import com.glassous.betterhrbust.core.util.*
import org.junit.Assert.assertEquals
import org.junit.Test

class ProgramPresentationGapIntegrationTest {
    @Test fun creditCompleteIsNotGroupCompleteAndCourseStatusIsStillAvailable() {
        val a = PlanCourseDetail("A", "同名课", 3.0, 48, "限选")
        val b = PlanCourseDetail("B", "同名课", 1.0, 16, "限选")
        val plan = CurriculumPlanResult(listOf(CurriculumGroup("G","专业选修","限选",3.0,2,courses=listOf(a,b))))
        val score = ScoreItem("2026","1","A","同名课","1","专业选修","85",3.0,48,"限选","","正常考试","60",true,false)
        val row = programPresentation(plan,ScoreResult(listOf(score)), "信息与计算科学").groups.single()
        assertEquals("按已出成绩还差 1 门", row.verifiedGap?.label())
        assertEquals(listOf("B"), searchPlanCourses(plan.groups, " b ").single().courses.map { it.code })
        assertEquals(listOf("A", "B"), plan.groups.single().courses.map { it.code })
        assertEquals(2, row.group.requiredCourses)
        assertEquals(4, row.requiredCourses) // Retained for legacy progress clients.
        assertEquals("countPolicy", programPresentation(plan, ScoreResult(listOf(score)), "软件工程").groups.single().verifiedGap?.state)
        assertEquals(PlanCourseStatus.PASSED, row.courseStatuses[a])
        assertEquals(PlanCourseStatus.UNRECORDED, row.courseStatuses[b])
    }
}

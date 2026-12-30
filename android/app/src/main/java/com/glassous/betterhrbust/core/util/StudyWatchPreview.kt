package com.glassous.betterhrbust.core.util

import com.glassous.betterhrbust.core.model.*
import java.time.Instant
import java.time.LocalDate

/**
 * A phone query's one-room summary, valid for at most ten minutes. It is not a fresh Watch query
 * and never outlives the underlying personal schedule/owner/date.
 */
data class StudyWatchPreview(val source:StudyPersonalSnapshot,val room:String,val time:String,val queriedAt:Long,val expiresAt:Long)
object StudyWatchPreviewRegistry {
    @Volatile private var current:StudyWatchPreview?=null
    @Synchronized fun publish(result:StudyResult?,source:StudyPersonalSnapshot?,queriedAt:Long,now:Long=System.currentTimeMillis()):Boolean {
        val date=Instant.ofEpochMilli(now).atZone(StudyRecommendations.schoolZone).toLocalDate()
        val first=result?.recommendations?.firstOrNull()
        val next=if(source!=null&&result?.ready==true&&result.date==date.toString()&&first!=null&&queriedAt>0L&&queriedAt<=now){
            val end=date.atStartOfDay(StudyRecommendations.schoolZone).plusMinutes(first.window.end.toLong()).toInstant().toEpochMilli()
            val expires=minOf(queriedAt+600_000L,end)
            if(expires>now)StudyWatchPreview(source,first.room.name,
                StudyRecommendations.clock(first.window.start)+"–"+StudyRecommendations.clock(first.window.end),queriedAt,expires) else null
        }else null
        if(current==next)return false
        current=next;return true
    }
    private fun examKeys(exams:List<ExamItem>)=exams.map{listOf(it.courseId,it.courseName,it.time,it.location,it.property)}.sortedBy{it.joinToString("\u0000")}
    fun visible(scope:LegacyTimetableScope?,table:TimetableResult?,overrides:TimetableOverridesPayload,exams:List<ExamItem>,now:Long):StudyWatchPreview?{
        val p=current?:return null
        return p.takeIf{now>=it.queriedAt&&now<it.expiresAt&&scope==it.source.scope&&table?.studyPairConfirmed==true&&
            table.verifiedBaseCells==it.source.baseCells&&overrides==it.source.overrides&&examKeys(exams)==examKeys(it.source.exams)}
    }
}

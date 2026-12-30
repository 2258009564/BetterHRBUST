package com.glassous.betterhrbust.wear

import com.glassous.betterhrbust.wear.contract.WatchSnapshot
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import org.junit.Assert.*
import org.junit.Test

class OfficialScheduleWatchContractTest {
    @Test fun oldSnapshotDecodesWithoutPhantomChanges() {
        val snapshot=Json { ignoreUnknownKeys=true }.decodeFromString<WatchSnapshot>("""{"schemaVersion":1,"message":"旧手机快照"}""")
        assertEquals(0,snapshot.scheduleChangeCount)
        assertFalse(snapshot.scheduleChangesUnread)
        assertEquals("",snapshot.scheduleChangePreview)
        assertFalse(snapshot.hasCurrentStudyRecommendation(1_000L))
    }
    @Test fun readOnlySummaryRoundTripsAndCanBeCleared() {
        val snapshot=WatchSnapshot(scheduleChangeCount=2,scheduleChangesUnread=true,scheduleChangePreview="算法 · 教室调整")
        val json=Json { encodeDefaults=true }
        val round=json.decodeFromString<WatchSnapshot>(json.encodeToString(snapshot))
        assertEquals(snapshot,round)
        assertEquals(0,round.copy(scheduleChangeCount=0,scheduleChangesUnread=false,scheduleChangePreview="").scheduleChangeCount)
    }
    @Test fun studySummaryOnlyLivesUntilVerifiedExpiry() {
        val snapshot=WatchSnapshot(studyRoom="西1-301",studyTime="09:10–09:55",studyQueriedAt=1_000L,studyExpiresAt=601_000L)
        val json=Json{encodeDefaults=true}
        val round=json.decodeFromString<WatchSnapshot>(json.encodeToString(snapshot))
        assertEquals(snapshot,round)
        assertFalse(round.hasCurrentStudyRecommendation(999L))
        assertTrue(round.hasCurrentStudyRecommendation(1_000L))
        assertFalse(round.hasCurrentStudyRecommendation(601_000L))
        assertFalse(round.copy(studyExpiresAt=601_001L).hasCurrentStudyRecommendation(1_000L))
    }
}

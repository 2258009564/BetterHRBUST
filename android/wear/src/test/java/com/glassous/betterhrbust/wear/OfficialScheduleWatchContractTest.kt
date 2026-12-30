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
    }
    @Test fun readOnlySummaryRoundTripsAndCanBeCleared() {
        val snapshot=WatchSnapshot(scheduleChangeCount=2,scheduleChangesUnread=true,scheduleChangePreview="算法 · 教室调整")
        val json=Json { encodeDefaults=true }
        val round=json.decodeFromString<WatchSnapshot>(json.encodeToString(snapshot))
        assertEquals(snapshot,round)
        assertEquals(0,round.copy(scheduleChangeCount=0,scheduleChangesUnread=false,scheduleChangePreview="").scheduleChangeCount)
    }
}

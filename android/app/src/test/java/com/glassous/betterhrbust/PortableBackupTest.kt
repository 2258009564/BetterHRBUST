package com.glassous.betterhrbust

import com.glassous.betterhrbust.core.util.PortableBackup
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import java.io.File
import org.junit.Assert.*
import org.junit.Test

class PortableBackupTest {
    @Serializable data class Vector(val name:String,val raw:String,val ok:Boolean)
    @Serializable data class Fixture(val cases:List<Vector>,val existing:List<PortableBackup.Course>,val add:List<PortableBackup.Course>,val currentTerm:String,val duplicates:Int)
    @Test fun sharedVectors() {
        val path=listOf(File("../../shared/testdata/portable-backup.json"),File("shared/testdata/portable-backup.json")).first { it.isFile }
        val fixture=Json.decodeFromString<Fixture>(path.readText())
        for(c in fixture.cases) {
            val result=runCatching { PortableBackup.decode(c.raw.toByteArray(Charsets.UTF_8)) }
            assertEquals(c.name,c.ok,result.isSuccess)
            if(c.ok){
                val f=result.getOrThrow()
                assertEquals(c.name,f,PortableBackup.decode(PortableBackup.encode(f)))
                if(c.name=="complete"){
                    assertEquals(PortableBackup.Plan(fixture.add,fixture.duplicates),PortableBackup.plan(f,fixture.currentTerm,fixture.existing))
                    assertTrue(runCatching { PortableBackup.plan(f,"2027-1",emptyList()) }.isFailure)
                    assertTrue(PortableBackup.plan(f,fixture.currentTerm,fixture.existing+fixture.add).added.isEmpty())
                }
            }
        }
        assertTrue(runCatching {PortableBackup.decode(ByteArray(PortableBackup.MAX_BYTES+1))}.isFailure)
    }
}

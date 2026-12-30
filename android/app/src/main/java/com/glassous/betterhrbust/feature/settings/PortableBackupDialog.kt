package com.glassous.betterhrbust.feature.settings

import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import com.glassous.betterhrbust.core.datastore.UserPreferencesManager
import com.glassous.betterhrbust.core.util.PortableBackup
import com.glassous.betterhrbust.data.repository.AcademicRepository
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

@Composable
internal fun PortableBackupDialog(repository: AcademicRepository, prefs: UserPreferencesManager, onDismiss: () -> Unit) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var includeCourses by remember { mutableStateOf(false) }
    var includeAppearance by remember { mutableStateOf(false) }
    var available by remember { mutableStateOf(false) }
    var unavailableReason by remember { mutableStateOf("正在确认当前学期") }
    var message by remember { mutableStateOf("") }
    var busy by remember { mutableStateOf(false) }
    var pendingExport by remember { mutableStateOf<ByteArray?>(null) }
    var file by remember { mutableStateOf<PortableBackup.File?>(null) }
    var preview by remember { mutableStateOf<PortableBackup.Plan?>(null) }
    var previewScope by remember { mutableStateOf<AcademicRepository.BackupScope?>(null) }
    var previewError by remember { mutableStateOf("") }

    LaunchedEffect(Unit) {
        val result=runCatching { repository.portableCourseSnapshot() }
        available=result.isSuccess
        unavailableReason=result.exceptionOrNull()?.message ?: ""
    }
    val save = rememberLauncherForActivityResult(ActivityResultContracts.CreateDocument("application/json")) { uri ->
        val data = pendingExport
        pendingExport = null
        if (uri != null && data != null) {
            scope.launch {
                busy = true
                try {
                    withContext(Dispatchers.IO) { context.contentResolver.openOutputStream(uri)?.use { it.write(data) } ?: error("无法写入文件") }
                    message = "备份文件已保存。"
                } catch (e: Exception) { message = e.message ?: "保存失败" } finally { busy = false }
            }
        }
    }
    val open = rememberLauncherForActivityResult(ActivityResultContracts.OpenDocument()) { uri ->
        if (uri != null) {
            scope.launch {
                busy = true; file = null; preview = null; previewScope = null
                try {
                    val bytes = withContext(Dispatchers.IO) {
                        context.contentResolver.openInputStream(uri)?.use {
                            val output = java.io.ByteArrayOutputStream()
                            val buffer = ByteArray(8192)
                            while (true) {
                                val n = it.read(buffer)
                                if (n < 0) break
                                require(output.size() + n <= PortableBackup.MAX_BYTES) { "备份文件太大" }
                                output.write(buffer, 0, n)
                            }
                            output.toByteArray()
                        } ?: error("无法打开文件")
                    }
                    val parsed = PortableBackup.decode(bytes)
                    file = parsed; message = ""; previewError = ""
                    if (parsed.courses != null) {
                        try {
                            val current = repository.portableCourseSnapshot()
                            preview = PortableBackup.plan(parsed, current.scope.semester, current.courses)
                            previewScope = current.scope
                        } catch (e: Exception) { previewError = e.message ?: "当前学期未确认" }
                    }
                } catch (e: Exception) { message = e.message ?: "文件格式有误" } finally { busy = false }
            }
        }
    }
    AlertDialog(
        onDismissRequest = { if (!busy) onDismiss() },
        title = { Text("本地备份") },
        text = {
            Column(Modifier.verticalScroll(rememberScrollState()), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Text("迁移手动课程、实验和外观。备份不会包含账号、密码、AI Key 或成绩。", style = MaterialTheme.typography.bodyMedium)
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Checkbox(includeCourses, { includeCourses = it }, enabled = available && !busy)
                    Column { Text("本学期手动课程"); if (!available) Text(unavailableReason, style = MaterialTheme.typography.bodySmall) }
                }
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Checkbox(includeAppearance, { includeAppearance = it }, enabled = !busy)
                    Text("外观模式")
                }
                if (includeCourses) Text("明文 JSON 会包含你填写的地点、教师和备注。", style = MaterialTheme.typography.bodySmall)
                Button(
                    enabled = !busy && (includeAppearance || includeCourses),
                    modifier = Modifier.fillMaxWidth().heightIn(min = 48.dp),
                    onClick = {
                        scope.launch {
                            busy = true
                            try {
                                val current = if (includeCourses) repository.portableCourseSnapshot() else null
                                val appearance = if (includeAppearance) when (prefs.preferencesFlow.first().darkTheme) {
                                    true -> "dark"; false -> "light"; null -> "system"
                                } else null
                                pendingExport = PortableBackup.encode(PortableBackup.File(
                                    semester = current?.scope?.semester, courses = current?.courses, appearance = appearance
                                ))
                                save.launch("BetterHRBUST-local-backup.json")
                            } catch (e: Exception) { message = e.message ?: "导出失败" } finally { busy = false }
                        }
                    }
                ) { Text("导出所选内容") }
                OutlinedButton({open.launch(arrayOf("application/json", "text/plain"))}, Modifier.fillMaxWidth().heightIn(min = 48.dp), enabled = !busy) { Text("读取备份文件") }
                if(message.isNotBlank()) Text(message, style = MaterialTheme.typography.bodySmall)
                file?.let { imported ->
                    HorizontalDivider()
                    Text("恢复预览", style = MaterialTheme.typography.titleMedium)
                    imported.courses?.let { courses ->
                        Text("学期 "+imported.semester+" · "+courses.size+" 项手动课程")
                        val p = preview
                        if (p == null) Text(previewError, color = MaterialTheme.colorScheme.error)
                        else {
                            Text("新增 "+p.added.size+" 项，跳过重复 "+p.duplicates+" 项。现有课程不删除。")
                            Button(
                                enabled = !busy && p.added.isNotEmpty(),
                                modifier = Modifier.fillMaxWidth().heightIn(min = 48.dp),
                                onClick = {
                                    scope.launch {
                                        busy = true
                                        try {
                                            val applied = repository.importPortableCourses(imported, previewScope ?: error("请重新打开备份"))
                                            message = "已恢复 "+applied.added.size+" 项，跳过重复 "+applied.duplicates+" 项。"
                                            val current = repository.portableCourseSnapshot()
                                            preview = PortableBackup.plan(imported, current.scope.semester, current.courses)
                                            previewScope = current.scope
                                        } catch (e: Exception) { message = e.message ?: "恢复失败" } finally { busy = false }
                                    }
                                }
                            ) { Text("恢复手动课程") }
                        }
                    }
                    imported.appearance?.let { appearance ->
                        Text("外观："+when(appearance){ "dark" -> "深色"; "light" -> "浅色"; else -> "跟随系统" })
                        OutlinedButton(
                            enabled = !busy,
                            modifier = Modifier.fillMaxWidth().heightIn(min = 48.dp),
                            onClick = {
                                scope.launch {
                                    busy = true
                                    try { prefs.setDarkTheme(appearance); message = "外观已恢复。" }
                                    catch(e:Exception){message=e.message ?: "恢复失败"} finally {busy=false}
                                }
                            }
                        ) { Text("应用此外观") }
                    }
                }
            }
        },
        confirmButton = { TextButton(onDismiss, enabled = !busy) { Text("关闭") } }
    )
}

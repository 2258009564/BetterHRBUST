package com.glassous.betterhrbust.feature.timetable

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.DateRange
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.glassous.betterhrbust.core.model.OfficialScheduleChange
import com.glassous.betterhrbust.core.model.OfficialScheduleJournal
import com.glassous.betterhrbust.core.util.OfficialScheduleDiff
import com.glassous.glescompose.sheet.FloatingBottomSheet
import com.glassous.glescompose.sheet.rememberFloatingBottomSheetState

@Composable
internal fun OfficialScheduleChangesEntry(journal: OfficialScheduleJournal, count: Int, onClick: () -> Unit,
                                          modifier: Modifier = Modifier) {
    Surface(
        modifier = modifier.fillMaxWidth().clickable(onClick = onClick),
        shape = RoundedCornerShape(18.dp),
        color = MaterialTheme.colorScheme.surfaceContainerLow
    ) {
        Row(Modifier.padding(horizontal = 14.dp, vertical = 11.dp), verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            Icon(Icons.Default.DateRange, null, tint = MaterialTheme.colorScheme.primary, modifier = Modifier.size(22.dp))
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
                Text("教务课表变更 · $count 项", style = MaterialTheme.typography.titleSmall)
                Text("查看原安排与新安排", style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            Surface(shape = RoundedCornerShape(24.dp),
                color = if (journal.read) MaterialTheme.colorScheme.surfaceContainerHigh else MaterialTheme.colorScheme.primaryContainer) {
                Text(if (journal.read) "已读" else "未读", Modifier.padding(horizontal = 10.dp, vertical = 5.dp),
                    style = MaterialTheme.typography.labelMedium,
                    color = if (journal.read) MaterialTheme.colorScheme.onSurfaceVariant else MaterialTheme.colorScheme.onPrimaryContainer)
            }
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun OfficialScheduleChangesSheet(
    journal: OfficialScheduleJournal?, changes: List<OfficialScheduleChange>, busy: Boolean,
    onDismiss: () -> Unit, onRead: (OfficialScheduleJournal) -> Unit
) {
    FloatingBottomSheet(
        onDismissRequest = onDismiss,
        sheetState = rememberFloatingBottomSheetState(skipPartiallyExpanded = true),
        containerColor = MaterialTheme.colorScheme.surfaceContainerLow
    ) {
        Column(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 18.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                Text("教务课表变更", style = MaterialTheme.typography.titleLarge, modifier = Modifier.weight(1f))
                TextButton(onClick = onDismiss) { Text("关闭") }
            }
            Text("本学期已排大节课 · 对照教务变化与本地调整", style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant)
            if (changes.isEmpty() || journal == null) {
                Text("本学期暂无教务课表变化。")
            } else {
                LazyColumn(Modifier.fillMaxWidth().heightIn(max = 400.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                    items(changes) { change ->
                        Column(Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                            val row = change.after ?: change.before
                            if (row != null) {
                                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.Top) {
                                    Text(row.courseName, style = MaterialTheme.typography.titleSmall, modifier = Modifier.weight(1f))
                                    Text(change.label, style = MaterialTheme.typography.labelMedium,
                                        color = if (change.label == "移出课表") MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.primary)
                                }
                                val identity = listOfNotNull(row.teacher.takeIf { it.isNotBlank() }, row.courseSeq.takeIf { it.isNotBlank() }?.let { "课序 $it" })
                                if (identity.isNotEmpty()) Text(identity.joinToString(" · "), style = MaterialTheme.typography.bodySmall,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant)
                                if (change.before != null) OfficialArrangement("原安排", OfficialScheduleDiff.describe(change.before))
                                if (change.after != null) OfficialArrangement("新安排", OfficialScheduleDiff.describe(change.after))
                                change.notes.orEmpty().forEach {
                                    Text("本地安排：$it", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.tertiary)
                                }
                            }
                            HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
                        }
                    }
                }
                FilledTonalButton(onClick = { onRead(journal) }, enabled = !busy, modifier = Modifier.fillMaxWidth()) {
                    Text(if (journal.read) "撤销已读" else "标为已读")
                }
            }
        }
    }
}

@Composable
private fun OfficialArrangement(label: String, description: String) {
    Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.Top) {
        Text(label, Modifier.width(52.dp), style = MaterialTheme.typography.labelMedium,
            fontWeight = FontWeight.Medium, color = MaterialTheme.colorScheme.onSurfaceVariant)
        Text(description, Modifier.weight(1f), style = MaterialTheme.typography.bodyMedium)
    }
}

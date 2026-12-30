package com.glassous.betterhrbust.feature.classrooms

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ExpandMore
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.glassous.betterhrbust.core.model.ClassroomDaySchedule
import com.glassous.betterhrbust.core.util.StudyOptions
import com.glassous.betterhrbust.core.util.StudyPersonalSnapshot
import com.glassous.betterhrbust.core.util.StudyRecommendations
import com.glassous.betterhrbust.core.util.StudyResult
import java.time.ZonedDateTime
import kotlinx.coroutines.delay

@OptIn(ExperimentalLayoutApi::class)
@Composable
internal fun StudyRecommendationPanel(source: StudyPersonalSnapshot?,schedule:ClassroomDaySchedule?,week:Int,day:Int,
                     campus:String,building:String,loading:Boolean,syncing:Boolean,queriedAt:Long,onRefresh:()->Unit,onResult:(StudyResult?,StudyPersonalSnapshot?)->Unit){
    var expanded by remember { mutableStateOf(false) }
    var minimum by remember { mutableIntStateOf(45) }
    var buffer by remember { mutableIntStateOf(15) }
    var now by remember { mutableStateOf(ZonedDateTime.now(StudyRecommendations.schoolZone)) }
    LaunchedEffect(expanded){
        if(expanded)while(true){now=ZonedDateTime.now(StudyRecommendations.schoolZone);delay(30_000)}
    }
    val result=remember(expanded,source,schedule,week,day,building,now,minimum,buffer,loading,syncing){
        if(!expanded||loading||syncing)null else StudyRecommendations.recommend(source,schedule,week,day,building,now,StudyOptions(buffer,minimum))
    }
    LaunchedEffect(result,source,queriedAt){onResult(result,source)}
    Surface(shape=RoundedCornerShape(20.dp),color=MaterialTheme.colorScheme.surfaceContainerLow){
        Column(Modifier.fillMaxWidth().padding(horizontal=14.dp,vertical=10.dp),verticalArrangement=Arrangement.spacedBy(8.dp)){
            Row(Modifier.fillMaxWidth().clickable{expanded=!expanded}.heightIn(min=44.dp),verticalAlignment=Alignment.CenterVertically){
                Column(Modifier.weight(1f)){
                    Text("按我的课表找自习室",style=MaterialTheme.typography.titleMedium)
                    Text("课表空档 × 教室实际占用",style=MaterialTheme.typography.bodySmall,color=MaterialTheme.colorScheme.onSurfaceVariant)
                }
                Icon(Icons.Default.ExpandMore,if(expanded)"收起推荐" else "展开推荐")
            }
            if(expanded){
                Text(listOf(campus,building,"第${week}周").filter{it.isNotBlank()}.joinToString(" · "),style=MaterialTheme.typography.labelMedium,color=MaterialTheme.colorScheme.onSurfaceVariant)
                if(loading||syncing)Text("正在核对数据…")
                else if(source==null){
                    Text("先同步完整个人课表与考试安排，再按当天实际空档推荐。",style=MaterialTheme.typography.bodyMedium)
                    OutlinedButton(onClick=onRefresh,enabled=!syncing){Text("刷新个人课表")}
                }else{
                    Text("最低自习时长",style=MaterialTheme.typography.labelMedium)
                    FlowRow(horizontalArrangement=Arrangement.spacedBy(6.dp)){listOf(30,45,60,90).forEach{m->FilterChip(selected=m==minimum,onClick={minimum=m},label={Text("${m}分钟")})}}
                    Text("前后各预留",style=MaterialTheme.typography.labelMedium)
                    FlowRow(horizontalArrangement=Arrangement.spacedBy(6.dp)){listOf(0,10,15,25).forEach{m->FilterChip(selected=m==buffer,onClick={buffer=m},label={Text("${m}分钟")})}}
                    result?.let { found ->
                        if(found.date.isNotBlank())Text(found.date+" · 按实际可开始时间排序",style=MaterialTheme.typography.bodySmall,color=MaterialTheme.colorScheme.onSurfaceVariant)
                        if(found.message.isNotBlank())Text(found.message,style=MaterialTheme.typography.bodyMedium)
                        found.recommendations.forEach{rec->
                            HorizontalDivider(color=MaterialTheme.colorScheme.outlineVariant)
                            Row(Modifier.fillMaxWidth(),horizontalArrangement=Arrangement.spacedBy(8.dp),verticalAlignment=Alignment.CenterVertically){
                                Text(rec.room.name,Modifier.weight(1f),style=MaterialTheme.typography.titleSmall,fontWeight=FontWeight.Medium)
                                Text("${rec.window.duration} 分钟",color=MaterialTheme.colorScheme.primary,style=MaterialTheme.typography.labelLarge)
                            }
                            Text("${StudyRecommendations.clock(rec.window.start)}–${StudyRecommendations.clock(rec.window.end)}",style=MaterialTheme.typography.bodyLarge)
                            listOf(rec.previous to true,rec.next to false).forEach{ (anchor,previous)->
                                if(anchor!=null&&anchor.location.isNotBlank()){
                                    val time=StudyRecommendations.clock(if(previous)anchor.interval.end else anchor.interval.start)
                                    val warning=if(StudyRecommendations.campusMismatch(campus,anchor.location))" · 跨校区，请留出交通时间" else ""
                                    Text((if(previous)"上一课结束 " else "下一课开始 ")+time+" · "+anchor.location+warning,
                                        style=MaterialTheme.typography.bodySmall,color=MaterialTheme.colorScheme.onSurfaceVariant)
                                }
                            }
                        }
                        if(found.recommendations.isNotEmpty())Text("到达后确认教室开放；预留时间并非实际步行时间。",
                            style=MaterialTheme.typography.bodySmall,color=MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                }
            }
        }
    }
}

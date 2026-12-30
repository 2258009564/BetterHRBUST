<template>
  <details class="study">
    <summary><span>按我的课表找自习室</span><span class="summary-right">{{ ready ? (recommendations.length ? '推荐 '+recommendations.length+' 间' : '查看推荐') : '查看条件' }}<Icon name="chevron-down" customClass="w-4 h-4"/></span></summary>
    <p class="study-meta">{{ campus }} · {{ building || '请先选择教学楼' }} · 第 {{ week }} 周 {{ dateLabel }}</p>
    <p v-if="loading || data.syncing.value">正在核对数据…</p>
    <template v-else-if="!personalVerified">
      <p>先同步完整的个人课表，再根据上课和考试时间找空档。</p>
      <UiButton type="button" size="sm" variant="outline" :loading="data.syncing.value" @click="refresh">刷新个人课表</UiButton>
    </template>
    <p v-else-if="!roomVerified">{{loading ? '正在获取教学楼占用表…' : '本次占用表未能核对所选教学楼和日期，请重新查询。'}}</p>
    <p v-else-if="!completeRooms">教务没有返回可核验的教室占用格，暂时无法推荐。</p>
    <p v-else-if="pastDay">该日已结束，请选择今天或未来教学日。</p>
    <p v-else-if="uncertainCourse">当天有课程时间待核实，请先确认课程安排。</p>
    <p v-else-if="uncertainExam">当天有考试时间待定，请先核实考试时间。</p>
    <template v-else>
      <div class="controls">
        <label>最低自习时长<select v-model.number="minimum" aria-label="最低自习时长"><option v-for="n in [30,45,60,90]" :key="n" :value="n">{{n}} 分钟</option></select></label>
        <label>前后各预留<select v-model.number="buffer" aria-label="前后各预留"><option v-for="n in [0,10,15,25]" :key="n" :value="n">{{n}} 分钟</option></select></label>
      </div>
      <p class="study-meta">依据教务排课，按最早可开始排序。预留时间由你设置；到达后确认教室开放。</p>
      <ul v-if="recommendations.length">
        <li v-for="r in recommendations" :key="r.roomId">
          <div class="study-row"><strong>{{r.roomName}}</strong><span>{{ r.duration }} 分钟</span></div>
          <p>{{studyTimeLabel(r.start,r.end)}}</p>
          <div v-if="r.previous?.location || r.next?.location" class="study-meta">
            <span v-if="r.previous?.location">上一课 {{studyClockLabel(r.previous.end)}} 结束 · {{r.previous.location}}{{ studyCampusMismatch(campus,r.previous.location) ? ' · 跨校区' : '' }}</span><span v-if="r.next?.location">下一课 {{studyClockLabel(r.next.start)}} 开始 · {{r.next.location}}{{ studyCampusMismatch(campus,r.next.location) ? ' · 跨校区' : '' }}</span>
          </div>
        </li>
      </ul>
      <p v-else>本楼当天没有满足 {{minimum}} 分钟的已确认空档，可以尝试其他教学楼或缩短自习时长。</p>
    </template>
  </details>
</template>
<script setup>
import { computed,ref,onMounted,onBeforeUnmount } from 'vue';
import Icon from '@/components/icons/Icon.vue';
import UiButton from '@/components/ui/UiButton.vue';
import {useAcademicData} from '@/composables/useAcademicData.js';
import {useToast} from '@/composables/useToast.js';
import {semesterOn,teachingWeekOn} from '@/utils/schoolCalendar.js';
import {campusClock,dateForStudyDay,matchesStudySchedule,personalStudyBusy,rankStudyRooms,studyTimeLabel,studyClockLabel,studyCampusMismatch} from '@/utils/studyRecommendations.js';
const props=defineProps({schedule:Object,week:Number,day:Number,campus:String,building:String,loading:Boolean});
const data=useAcademicData();const {showToast}=useToast();
const minimum=ref(45),buffer=ref(15),now=ref(new Date());
let timer;const tick=()=>{now.value=new Date();data.refreshOfficialScheduleClock();};onMounted(()=>{tick();timer=setInterval(tick,60000);document.addEventListener('visibilitychange',tick);});
onBeforeUnmount(()=>{clearInterval(timer);document.removeEventListener('visibilitychange',tick);});
const clock=computed(()=>campusClock(now.value));
const schoolSemester=computed(()=>{const [y,m,d]=clock.value.date.split('-').map(Number);return semesterOn(new Date(y,m-1,d));});
const dateLabel=computed(()=>dateForStudyDay(schoolSemester.value,props.week,props.day));
const personalVerified=computed(()=>!!data.verifiedStudySchedule.value);
const roomVerified=computed(()=>matchesStudySchedule(props.schedule,{week:props.week,day:props.day,date:dateLabel.value,semester:schoolSemester.value?.label,building:props.building}));
const completeRooms=computed(()=>!!props.schedule?.rooms?.some(r=>r.occupancyVerified===true));
const pastDay=computed(()=>!!dateLabel.value&&dateLabel.value<clock.value.date);
const personal=computed(()=>personalVerified.value?personalStudyBusy({rawBase:data.timetableBase.value.cells,reschedules:data.timetableReschedules.value,
  customCourses:data.timetableCustomCourses.value,cancelledCourses:data.timetableCancelledCourses.value,exams:data.exams.value,weekForDate:teachingWeekOn},props.week,props.day):{busy:[],unknownExam:false});
const uncertainExam=computed(()=>personal.value.unknownExam);
const uncertainCourse=computed(()=>personal.value.uncertainCourse);
const ready=computed(()=>personalVerified.value&&roomVerified.value&&completeRooms.value&&!pastDay.value&&!uncertainExam.value&&!uncertainCourse.value&&!props.loading&&!data.syncing.value);
const recommendations=computed(()=>ready.value?rankStudyRooms(props.schedule.rooms,props.day,personal.value.busy,{
  buffer:buffer.value,minMinutes:minimum.value,notBefore:dateLabel.value===clock.value.date?clock.value.minutes:0}):[]);
async function refresh(){await data.refreshAll();if(!personalVerified.value)showToast({title:'尚未取得完整课表，请稍后重试',type:'warning'});}
</script>
<style scoped>
.study { padding:.25rem 1rem .7rem; border-radius:var(--md-sys-shape-corner-large); background:var(--md-sys-color-surface-container-low); color:var(--md-sys-color-on-surface); }
summary { display:flex; min-height:44px; gap:.6rem; justify-content:space-between; align-items:center; font-weight:600; list-style:none; cursor:pointer; }
summary::-webkit-details-marker{display:none;}
.summary-right { display:flex; align-items:center; gap:.4rem; font-size:.75rem; color:var(--md-sys-color-primary); flex:none; font-weight:500;}
details[open] .summary-right svg{transform:rotate(180deg);}
p { font-size:.875rem; }
.study-meta { font-size:.75rem; color:var(--md-sys-color-on-surface-variant); }
.controls { display:flex; flex-wrap:wrap; gap:.5rem 1rem; padding:.6rem 0; }
label { font-size:.75rem; display:flex; align-items:center; gap:.4rem; }
select { min-height:40px; padding:.4rem; border-radius:.5rem; background:var(--md-sys-color-surface-container-highest); }
li { padding:.65rem 0; border-top:1px solid var(--md-sys-color-outline-variant); overflow-wrap:anywhere; }
.study-row { display:flex; justify-content:space-between; align-items:center; gap:.75rem; }
.study-row span { flex:none; font-size:.8125rem; color:var(--md-sys-color-primary); }
.study-meta span { display:inline-block; margin-right:.7rem; }
</style>

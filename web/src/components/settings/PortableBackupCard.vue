<template>
  <UiCard title="本地备份" body-class="space-y-4">
    <p class="text-sm text-[var(--md-sys-color-on-surface-variant)]">换设备时可以带走手动课程、实验和外观。文件仅保存在本机，不包含教务账号、密码、AI Key 或成绩。</p>
    <div class="grid gap-3 sm:grid-cols-2">
      <label class="min-h-12 flex items-center gap-3 rounded-xl border p-3 border-[var(--md-sys-color-outline-variant)]">
        <input v-model="includeCourses" type="checkbox" class="size-5 accent-[var(--md-sys-color-primary)]" :disabled="!scope">
        <span class="min-w-0">本学期手动课程 <span class="block text-xs text-[var(--md-sys-color-on-surface-variant)]">{{ scope ? semesterLabel : '同步完整课表后可选' }}</span></span>
      </label>
      <label class="min-h-12 flex items-center gap-3 rounded-xl border p-3 border-[var(--md-sys-color-outline-variant)]">
        <input v-model="includeAppearance" type="checkbox" class="size-5 accent-[var(--md-sys-color-primary)]">
        <span>外观模式 <span class="block text-xs text-[var(--md-sys-color-on-surface-variant)]">{{ appearanceName(themeMode) }}</span></span>
      </label>
    </div>
    <p v-if="includeCourses" class="text-xs text-[var(--md-sys-color-on-surface-variant)]">课程文件为明文 JSON，也会包含你填写的地点、教师与备注。</p>
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
      <UiButton variant="primary" :disabled="!(includeAppearance || (includeCourses && scope))" @click="exportFile">导出所选内容</UiButton>
      <UiButton variant="outline" @click="picker?.click()">读取备份文件</UiButton>
      <input ref="picker" type="file" accept=".json,application/json" hidden @change="readFile">
    </div>
    <div v-if="message" role="status" class="text-sm text-[var(--md-sys-color-on-surface-variant)] break-words">{{ message }}</div>
    <div v-if="file" class="rounded-xl p-4 bg-[var(--md-sys-color-surface-container-high)] space-y-3">
      <div class="flex items-start justify-between gap-2">
        <h4 class="font-semibold">恢复预览</h4>
        <button class="text-sm underline min-h-10" type="button" @click="closePreview">取消</button>
      </div>
      <div v-if="file.courses">
        <p class="text-sm">学期：{{ file.semester }} · 共 {{ file.courses.length }} 项手动课程</p>
        <p v-if="preview" class="text-sm mt-1">新增 {{ preview.added.length }} 项，跳过重复 {{ preview.duplicates }} 项。现有课程不删除。</p>
        <p v-else class="text-sm mt-1 text-[var(--md-sys-color-error)]">{{ previewError }}</p>
        <UiButton v-if="preview" variant="primary" :disabled="!preview.added.length || scope!==preview.scope" class="mt-2" @click="restoreCourses">恢复手动课程</UiButton>
      </div>
      <div v-if="file.appearance" class="pt-3 border-t border-[var(--md-sys-color-outline-variant)]">
        <p class="text-sm">外观：{{ appearanceName(file.appearance) }}</p>
        <UiButton variant="outline" class="mt-2" @click="restoreAppearance">应用此外观</UiButton>
      </div>
    </div>
  </UiCard>
</template>
<script setup>
import {computed,ref,shallowRef} from 'vue';
import UiCard from '@/components/ui/UiCard.vue';
import UiButton from '@/components/ui/UiButton.vue';
import {useAcademicData} from '@/composables/useAcademicData.js';
import {useTheme} from '@/composables/useTheme.js';
import {decodeBackup,encodeBackup,MAX_BYTES,portableTerm} from '@/utils/portableBackup.js';
const {localOverlayScope:scope,portableCourseSnapshot,previewPortableCourses,importPortableCourses}=useAcademicData();
const {themeMode,setTheme}=useTheme();
const semesterLabel=computed(()=>portableTerm(scope.value));
const includeCourses=ref(false),includeAppearance=ref(false),picker=ref(null),message=ref('');
const file=shallowRef(null),preview=shallowRef(null),previewError=ref('');
const appearanceName=value=>({system:'跟随系统',light:'浅色',dark:'深色'}[value]||'');
function closePreview(){file.value=null;preview.value=null;previewError.value=''}
function exportFile(){
  message.value='';
  try{
    const data={};
    if(includeCourses.value){
      const current=portableCourseSnapshot();
      data.semester=current.semester;data.courses=current.courses;
    }
    if(includeAppearance.value)data.appearance=themeMode.value;
    const url=URL.createObjectURL(new Blob([encodeBackup(data)],{type:'application/json'}));
    const link=document.createElement('a');
    link.href=url;link.download='BetterHRBUST-local-backup.json';link.click();
    setTimeout(()=>URL.revokeObjectURL(url),10000);
    message.value='备份文件已准备下载。';
  }catch(e){message.value=e.message||'未能导出备份'}
}
async function readFile(event){
  const selected=event.target.files?.[0];
  event.target.value='';
  if(!selected)return;
  message.value='';closePreview();
  try{
    if(selected.size>MAX_BYTES)throw Error('备份文件太大');
    file.value=decodeBackup(new TextDecoder('utf-8',{fatal:true}).decode(await selected.arrayBuffer()));
    if(file.value.courses){
      try{preview.value=previewPortableCourses(file.value)}catch(e){previewError.value=e.message}
    }
  }catch(e){closePreview();message.value='无法读取备份：'+(e.message||'文件格式有误')}
}
function restoreCourses(){
  try{
    const result=importPortableCourses(file.value,preview.value.scope);
    message.value='已恢复 '+result.added.length+' 项手动课程，跳过重复 '+result.duplicates+' 项。';
    preview.value=previewPortableCourses(file.value);
  }catch(e){message.value='未能恢复：'+e.message}
}
function restoreAppearance(){
  try{setTheme(file.value.appearance,{verified:true});message.value='外观已恢复。'}catch(e){message.value='未能保存外观：'+e.message}
}
</script>

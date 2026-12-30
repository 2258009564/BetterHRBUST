// The portable file is deliberately independent of local cache keys, account IDs and sessions.
export const FORMAT = 'BetterHRBUST-portable-backup';
export const MAX_BYTES = 512 * 1024;
const MAX_COURSES = 512;
const encoder = new TextEncoder();
const text = (v, limit, multiline = false) => typeof v === 'string' &&
  encoder.encode(v).length <= limit && !/[\uFFFD\uD800-\uDFFF]/u.test(v) &&
  !(multiline ? /[\x00-\x08\x0B\x0C\x0E-\x1F\x7F]/ : /[\x00-\x1F\x7F]/).test(v);
const clock = v => typeof v === 'string' && v.length === 5 && /^(?:[01][0-9]|2[0-3]):[0-5][0-9]$/.test(v);
const term = v => typeof v === 'string' && v.length === 6 && /^[0-9]{4}-[12]$/.test(v);
const fields = ['name','category','week','day','start','end','location','teacher','note'];
const known = (value, allowed) => value && typeof value === 'object' && !Array.isArray(value) &&
  Object.keys(value).every(key => allowed.includes(key));
const validCourse = c => known(c, fields) && Object.keys(c).length === fields.length &&
  text(c.name,256) && !!c.name.trim() && ['custom','lab'].includes(c.category) &&
  Number.isInteger(c.week) && c.week >= 1 && c.week <= 26 &&
  Number.isInteger(c.day) && c.day >= 1 && c.day <= 7 &&
  clock(c.start) && clock(c.end) && c.start < c.end &&
  text(c.location,512) && text(c.teacher,512) && text(c.note,4096,true);
export function validateBackup(value) {
  if (!known(value,['format','version','semester','courses','appearance']) ||
      value.format !== FORMAT || value.version !== 1) throw Error('文件类型或版本不支持');
  const courses = Object.hasOwn(value,'courses'), semester = Object.hasOwn(value,'semester');
  const appearance = Object.hasOwn(value,'appearance');
  if(courses !== semester || (!courses && !appearance)) throw Error('缺少备份内容');
  if (courses && (!term(value.semester) || !Array.isArray(value.courses) || value.courses.length > MAX_COURSES ||
      !value.courses.every(validCourse))) throw Error('学期或课程记录无效');
  if (appearance && !['system','light','dark'].includes(value.appearance)) throw Error('外观模式不支持');
  return value;
}
export function encodeBackup(data) {
  const raw = JSON.stringify(validateBackup({format:FORMAT,version:1,...data}),null,2);
  if(encoder.encode(raw).length > MAX_BYTES) throw Error('备份文件太大');
  return raw;
}
// JSON.parse keeps only the last duplicate key; detect duplicates before using parsed data.
function rejectRepeatedKeys(raw) {
  const stack = [];
  for(let i=0;i<raw.length;i++) {
    const token=raw[i];
    if(token==='{' || token==='['){
      if(stack.length>=8) throw Error('备份结构过深');
      stack.push(token==='{' ? new Set() : null);
    }else if(token==='}' || token===']'){
      stack.pop();
    }else if(token==='"'){
      const start=i++;
      for(;i<raw.length;i++){
        if(raw[i]==='\\'){i++;continue;}
        if(raw[i]==='"')break;
      }
      let next=i+1;
      while(next<raw.length && /\s/.test(raw[next]))next++;
      if(raw[next]!==':')continue;
      const key=JSON.parse(raw.slice(start,i+1)), keys=stack.at(-1);
      if(!keys || keys.has(key))throw Error('备份存在重复字段');
      keys.add(key);
    }
  }
}
export function decodeBackup(raw) {
  if(typeof raw !== 'string' || encoder.encode(raw).length > MAX_BYTES) throw Error('备份文件太大或编码有误');
  const parsed=JSON.parse(raw); rejectRepeatedKeys(raw); return validateBackup(parsed);
}
export function planCourseImport(backup, currentTerm, current) {
  validateBackup(backup);
  if (!Object.hasOwn(backup,'courses')) return {added:[],duplicates:0};
  if(!currentTerm || currentTerm !== backup.semester) throw Error('备份学期与当前已确认学期不同');
  const key = c => JSON.stringify(fields.map(k=>c[k]));
  const seen = new Set(current.map(key));
  const added=[]; let duplicates=0;
  for(const course of backup.courses) {
    const k=key(course);
    if(seen.has(k)){duplicates++;continue;}
    seen.add(k); added.push(course);
  }
  return {added,duplicates};
}

// Internal scope includes account identifiers; derive only its academic term for the file.
export function portableTerm(scope) {
  try {
    const parts = JSON.parse(scope);
    if (!Array.isArray(parts) || parts.length !== 4 || !parts.every(v=>typeof v==='string' && v.trim())) return '';
    if(!/^[0-9]+$/.test(parts[2])) return '';
    let year=Number(parts[2]);
    if(year>=1 && year<=199) year+=1980;
    const result=String(year)+'-'+parts[3];
    return term(result) ? result : '';
  }catch{return '';}
}

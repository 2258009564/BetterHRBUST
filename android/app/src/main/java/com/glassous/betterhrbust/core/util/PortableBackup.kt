package com.glassous.betterhrbust.core.util

import kotlinx.serialization.Serializable
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonNull
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonArray
import kotlinx.serialization.json.jsonPrimitive

/** An explicit allowlist, independent of account storage and its internal keys. */
object PortableBackup {
    const val FORMAT = "BetterHRBUST-portable-backup"
    const val MAX_BYTES = 512 * 1024
    private const val MAX_COURSES = 512

    @Serializable
    data class Course(
        val name: String, val category: String, val week: Int, val day: Int,
        val start: String, val end: String, val location: String, val teacher: String, val note: String
    ) {
        fun valid(): Boolean = text(name, 256) && name.isNotBlank() &&
            category in setOf("custom", "lab") && week in 1..26 && day in 1..7 &&
            clock.matches(start) && clock.matches(end) && start < end &&
            text(location, 512) && text(teacher, 512) && text(note, 4096, true)
    }

    @Serializable
    data class File(val format: String = FORMAT, val version: Int = 1,
        val semester: String? = null, val courses: List<Course>? = null, val appearance: String? = null)

    data class Plan(val added: List<Course>, val duplicates: Int)
    private val term = Regex("^[0-9]{4}-[12]$")
    private val clock = Regex("^(?:[01][0-9]|2[0-3]):[0-5][0-9]$")
    private val json = Json { prettyPrint = true; explicitNulls = false; encodeDefaults = true }
    private fun text(value: String, limit: Int, multiline: Boolean = false): Boolean {
        if (value.toByteArray(Charsets.UTF_8).size > limit) return false
        var i=0
        while(i < value.length){
            val c=value[i++]
            if(c.isHighSurrogate()){
                if(i>=value.length || !value[i++].isLowSurrogate()) return false
            }else if(c.isLowSurrogate() || c=='\uFFFD' || c=='\u007f' ||
                (c.code<32 && !(multiline && c in listOf('\r','\n','\t')))) return false
        }
        return true
    }
    fun validate(f: File): File {
        require(f.format == FORMAT && f.version == 1) { "文件类型或版本不支持" }
        require((f.semester == null) == (f.courses == null) && (f.courses != null || f.appearance != null)) { "缺少备份内容" }
        if(f.courses != null){
            require(term.matches(f.semester.orEmpty()) && f.courses.size <= MAX_COURSES &&
                f.courses.all(Course::valid)) { "学期或课程记录无效" }
        }
        require(f.appearance == null || f.appearance in setOf("system","light","dark")) { "外观模式不支持" }
        return f
    }
    fun encode(file: File): ByteArray = json.encodeToString(validate(file)).toByteArray(Charsets.UTF_8).also {
        require(it.size <= MAX_BYTES) { "备份文件太大" }
    }
    private fun rejectRepeatedKeys(raw: String) {
        val stack=mutableListOf<MutableSet<String>?>()
        var i=0
        while(i<raw.length){
            when(raw[i]){
                '{','[' -> {
                    require(stack.size<8){ "备份结构过深" }
                    stack.add(if(raw[i]=='{') mutableSetOf() else null)
                }
                '}',']' -> stack.removeLast()
                '"' -> {
                    val start=i++
                    while(i<raw.length && raw[i]!='"'){
                        if(raw[i]=='\\')i++
                        i++
                    }
                    var next=i+1
                    while(next<raw.length && raw[next].isWhitespace())next++
                    if(next<raw.length && raw[next]==':'){
                        val key=json.decodeFromString<String>(raw.substring(start,i+1))
                        require(stack.lastOrNull()?.add(key)==true) { "备份存在重复字段" }
                    }
                }
            }
            i++
        }
    }
    fun decode(raw: ByteArray): File {
        require(raw.size <= MAX_BYTES) { "备份文件太大" }
        val content = Charsets.UTF_8.newDecoder().decode(java.nio.ByteBuffer.wrap(raw)).toString()
        val root = json.parseToJsonElement(content).jsonObject
        rejectRepeatedKeys(content)
        require("format" in root && "version" in root && root.values.none { it == JsonNull }) { "备份字段缺少值" }
        require(!root.getValue("version").jsonPrimitive.isString && root.getValue("version").jsonPrimitive.content == "1")
        listOf("format","semester","appearance").forEach { key ->
            root[key]?.let { require(it.jsonPrimitive.isString) }
        }
        root["courses"]?.jsonArray?.forEach {
            val values=it.jsonObject
            require(values.values.none { v -> v == JsonNull }) { "课程字段缺少值" }
            listOf("name","category","start","end","location","teacher","note").forEach { key ->
                require(values.getValue(key).jsonPrimitive.isString)
            }
            listOf("week","day").forEach { key ->
                val v=values.getValue(key).jsonPrimitive
                require(!v.isString && Regex("^[0-9]+$").matches(v.content))
            }
        }
        return validate(json.decodeFromString<File>(content))
    }
    fun plan(file:File, currentTerm:String, current:List<Course>): Plan {
        validate(file)
        val courses=file.courses ?: return Plan(emptyList(),0)
        require(currentTerm.isNotBlank() && currentTerm==file.semester) { "备份学期与当前已确认学期不同" }
        val seen=current.toHashSet()
        val added=courses.filter(seen::add)
        return Plan(added,courses.size-added.size)
    }
}

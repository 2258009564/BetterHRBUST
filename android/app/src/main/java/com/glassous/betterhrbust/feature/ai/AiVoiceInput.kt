package com.glassous.betterhrbust.feature.ai

import android.Manifest
import android.app.Activity
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.os.Bundle
import android.speech.RecognitionListener
import android.speech.RecognizerIntent
import android.speech.SpeechRecognizer
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.ui.platform.LocalContext
import androidx.core.content.ContextCompat

/**
 * Android 原生语音输入控制器：
 * - 优先使用系统 [SpeechRecognizer] 实现边说边出字（实时 partial results）；
 * - 若设备无后台语音识别服务（如部分精简 ROM 或模拟器），自动降级拉起系统 [RecognizerIntent.ACTION_RECOGNIZE_SPEECH] 语音弹窗；
 * - 若两者均不可用，给出温和提示，绝不崩溃。
 */
@Stable
class VoiceInputController(
    val isListening: Boolean,
    val partialText: String,
    val toggleListening: () -> Unit,
    val stopListening: () -> Unit
)

@Composable
fun rememberVoiceInputController(
    onFinalText: (String) -> Unit,
    onError: (String) -> Unit
): VoiceInputController {
    val context = LocalContext.current
    val latestOnFinal by rememberUpdatedState(onFinalText)
    val latestOnError by rememberUpdatedState(onError)

    var isListening by remember { mutableStateOf(false) }
    var partialText by remember { mutableStateOf("") }
    var recognizer by remember { mutableStateOf<SpeechRecognizer?>(null) }

    fun destroyRecognizer() {
        val current = recognizer
        recognizer = null
        if (current != null) {
            runCatching { current.cancel() }
            runCatching { current.destroy() }
        }
        isListening = false
        partialText = ""
    }

    val speechActivityLauncher = rememberLauncherForActivityResult(
        contract = ActivityResultContracts.StartActivityForResult()
    ) { result ->
        isListening = false
        partialText = ""
        if (result.resultCode == Activity.RESULT_OK) {
            val spoken = result.data
                ?.getStringArrayListExtra(RecognizerIntent.EXTRA_RESULTS)
                ?.firstOrNull()
                ?.trim()
                .orEmpty()
            if (spoken.isNotEmpty()) {
                latestOnFinal(spoken)
            }
        }
    }

    fun buildSpeechIntent(ctx: Context): Intent = Intent(RecognizerIntent.ACTION_RECOGNIZE_SPEECH).apply {
        putExtra(RecognizerIntent.EXTRA_LANGUAGE_MODEL, RecognizerIntent.LANGUAGE_MODEL_FREE_FORM)
        putExtra(RecognizerIntent.EXTRA_LANGUAGE, "zh-CN")
        putExtra(RecognizerIntent.EXTRA_LANGUAGE_PREFERENCE, "zh-CN")
        putExtra(RecognizerIntent.EXTRA_PARTIAL_RESULTS, true)
        putExtra(RecognizerIntent.EXTRA_PROMPT, "请说出你的问题或调课/加课需求")
        putExtra(RecognizerIntent.EXTRA_CALLING_PACKAGE, ctx.packageName)
    }

    fun launchFallbackSpeechActivity() {
        val intent = buildSpeechIntent(context)
        val resolved = intent.resolveActivity(context.packageManager)
        if (resolved == null) {
            latestOnError("当前设备未安装系统语音识别服务，可使用输入法自带语音或键盘输入")
            return
        }
        runCatching {
            speechActivityLauncher.launch(intent)
        }.onFailure {
            latestOnError("拉起系统语音输入失败，可使用输入法语音输入")
        }
    }

    fun startDirectListening() {
        if (!SpeechRecognizer.isRecognitionAvailable(context)) {
            launchFallbackSpeechActivity()
            return
        }
        destroyRecognizer()
        val sr = runCatching { SpeechRecognizer.createSpeechRecognizer(context) }.getOrNull()
        if (sr == null) {
            launchFallbackSpeechActivity()
            return
        }
        recognizer = sr
        isListening = true
        partialText = ""

        sr.setRecognitionListener(object : RecognitionListener {
            override fun onReadyForSpeech(params: Bundle?) {
                isListening = true
            }

            override fun onBeginningOfSpeech() {}
            override fun onRmsChanged(rmsdB: Float) {}
            override fun onBufferReceived(buffer: ByteArray?) {}

            override fun onEndOfSpeech() {
                isListening = false
            }

            override fun onError(error: Int) {
                val spokenFallback = partialText.trim()
                destroyRecognizer()
                if (spokenFallback.isNotEmpty()) {
                    latestOnFinal(spokenFallback)
                    return
                }
                when (error) {
                    SpeechRecognizer.ERROR_NO_MATCH,
                    SpeechRecognizer.ERROR_SPEECH_TIMEOUT ->
                        latestOnError("没有听清语音内容，请再试一次")
                    SpeechRecognizer.ERROR_INSUFFICIENT_PERMISSIONS ->
                        latestOnError("请先授予麦克风权限以使用语音输入")
                    SpeechRecognizer.ERROR_AUDIO ->
                        latestOnError("麦克风采集失败，请检查设备录音权限")
                    SpeechRecognizer.ERROR_RECOGNIZER_BUSY ->
                        latestOnError("语音服务正忙，请稍后重试")
                    else -> launchFallbackSpeechActivity()
                }
            }

            override fun onResults(results: Bundle?) {
                val spoken = results
                    ?.getStringArrayList(SpeechRecognizer.RESULTS_RECOGNITION)
                    ?.firstOrNull()
                    ?.trim()
                    .orEmpty()
                    .ifBlank { partialText.trim() }
                destroyRecognizer()
                if (spoken.isNotEmpty()) {
                    latestOnFinal(spoken)
                }
            }

            override fun onPartialResults(partialResults: Bundle?) {
                val partial = partialResults
                    ?.getStringArrayList(SpeechRecognizer.RESULTS_RECOGNITION)
                    ?.firstOrNull()
                    ?.trim()
                    .orEmpty()
                if (partial.isNotEmpty()) {
                    partialText = partial
                }
            }

            override fun onEvent(eventType: Int, params: Bundle?) {}
        })

        runCatching {
            sr.startListening(buildSpeechIntent(context))
        }.onFailure {
            destroyRecognizer()
            launchFallbackSpeechActivity()
        }
    }

    val permissionLauncher = rememberLauncherForActivityResult(
        contract = ActivityResultContracts.RequestPermission()
    ) { granted ->
        if (granted) {
            startDirectListening()
        } else {
            latestOnError("未授予麦克风权限，无法开启语音输入")
        }
    }

    DisposableEffect(Unit) {
        onDispose { destroyRecognizer() }
    }

    val toggle = remember(context) {
        {
            if (isListening) {
                val captured = partialText.trim()
                runCatching { recognizer?.stopListening() }
                if (captured.isNotEmpty()) {
                    destroyRecognizer()
                    latestOnFinal(captured)
                } else {
                    destroyRecognizer()
                }
            } else {
                val granted = ContextCompat.checkSelfPermission(
                    context,
                    Manifest.permission.RECORD_AUDIO
                ) == PackageManager.PERMISSION_GRANTED
                if (granted) {
                    startDirectListening()
                } else {
                    permissionLauncher.launch(Manifest.permission.RECORD_AUDIO)
                }
            }
        }
    }

    val stop = remember {
        { destroyRecognizer() }
    }

    return VoiceInputController(
        isListening = isListening,
        partialText = partialText,
        toggleListening = toggle,
        stopListening = stop
    )
}

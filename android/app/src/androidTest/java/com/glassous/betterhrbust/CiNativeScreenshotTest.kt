package com.glassous.betterhrbust

import android.content.Intent
import android.graphics.Bitmap
import android.os.Build
import android.os.SystemClock
import android.view.accessibility.AccessibilityNodeInfo
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import com.glassous.betterhrbust.navigation.TopLevelDestination
import java.io.File
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

/**
 * CI-only screenshots of the actual app, not of reconstructed Compose layouts.
 * The shell runner blocks device egress and clears the isolated preview package.
 * Reuse the existing landing fixture, including dates relative to capture time.
 */
@RunWith(AndroidJUnit4::class)
class CiNativeScreenshotTest {
    private val instrumentation = InstrumentationRegistry.getInstrumentation()
    private val ui = instrumentation.uiAutomation
    private val context = instrumentation.targetContext
    private val app = context.applicationContext as BetterHrbustApp
    private val studentId = "native-preview-only"

    @Test
    fun captureCoreScreens() {
        // Fail rather than assume/skip: no ordinary Debug, release or existing account.
        assertTrue("Use -PlocalWidgetPreview=true", BuildConfig.DEBUG && BuildConfig.IS_WIDGET_PREVIEW)
        assertTrue(context.packageName.endsWith(".debug.widgetpreview"))
        assertTrue("The preview build must not carry any OAuth private key", BuildConfig.OAUTH_PRIVATE_KEY.isEmpty())
        val old = runBlocking { app.preferencesManager.preferencesFlow.first() }
        assertTrue("Use a freshly cleared preview installation", old.username.isBlank() && old.studentId.isBlank())
        val mode = InstrumentationRegistry.getArguments().getString("theme")
        require(mode == "light" || mode == "dark")
        val output = File(requireNotNull(context.getExternalFilesDir(null)), "ci-native-previews")
        // Only remove this fixture's own prior screenshots, never arbitrary app data.
        assertTrue(!output.exists() || output.deleteRecursively())
        assertTrue(output.mkdirs())

        try {
            val fixture = NativePreviewTest()
            if (mode == "dark") fixture.seedLandingDark() else fixture.seedLandingLight()
            val seeded = runBlocking { app.preferencesManager.preferencesFlow.first() }
            assertEquals(studentId, seeded.studentId)
            assertEquals(mode == "dark", seeded.darkTheme)
            assertTrue("Sync gate must be satisfied by the fixture", seeded.lastFullSyncDate.isNotBlank())

            capturePage(
                output, "01-dashboard.png", destination(TopLevelDestination.DASHBOARD),
                listOf("早上好", "上午好", "中午好", "下午好", "晚上好", "总 GPA", "假期快乐", "今日课程已全部结束")
            )
            capturePage(
                output, "02-timetable.png", destination(TopLevelDestination.TIMETABLE),
                listOf("数据结构", "高等数学", "计算机网络", "操作系统", "软件工程")
            )
            capturePage(
                output, "03-scores.png", destination(TopLevelDestination.ACADEMIC)
                    .putExtra(PREVIEW_SUB_TAB, 0),
                listOf("学业概览")
            )
            capturePage(
                output, "04-exams.png", destination(TopLevelDestination.ACADEMIC)
                    .putExtra(PREVIEW_SUB_TAB, 1),
                listOf("近期考试"), listOf("数据结构", "计算机网络", "操作系统", "软件工程")
            )
            capturePage(
                output, "05-mine.png", destination(TopLevelDestination.MINE),
                listOf("林同学")
            )
            capturePage(
                output, "06-ai-history.png", destination(TopLevelDestination.DASHBOARD)
                    .putExtra(PREVIEW_OPEN_AI, true),
                listOf("我目前的必修课 GPA", "根据本地缓存统计")
            )
            // The existing preview route automatically loads seeded local history.
            // Clear only that synthetic session to also capture the real welcome page.
            runBlocking { app.database.aiChatSessionDao().clearForStudent(studentId) }
            capturePage(
                output, "07-ai-welcome.png", destination(TopLevelDestination.DASHBOARD)
                    .putExtra(PREVIEW_OPEN_AI, true),
                listOf("学业进度", "配置 DeepSeek API Key")
            )
        } catch (failure: Throwable) {
            if (!File(output, "failed.png").exists()) runCatching { screenshot(File(output, "failed.png")) }
            throw failure
        }
        // The disposable emulator's package is cleared by the runner before each case.
    }

    private fun destination(tab: TopLevelDestination): Intent = Intent(context, MainActivity::class.java)
        .putExtra(MainActivity.EXTRA_OPEN_TAB, tab.ordinal)

    private fun capturePage(
        output: File,
        filename: String,
        intent: Intent,
        vararg expectedTextGroups: List<String>
    ) {
        ActivityScenario.launch<MainActivity>(intent).use {
            val deadline = SystemClock.elapsedRealtime() + 30_000
            var stableSince = 0L
            var lastLabels = emptyList<String>()
            while (SystemClock.elapsedRealtime() < deadline) {
                if (Build.VERSION.SDK_INT >= 34) ui.clearCache()
                val root = ui.rootInActiveWindow
                val samePackage = root?.packageName?.toString() == context.packageName
                val labels = if (samePackage) visibleLabels(root) else emptyList()
                lastLabels = labels
                // Each group is an OR of page-specific markers. Do not accept the
                // home/nav labels alone: they are present on neighboring pages too.
                val ready = samePackage && expectedTextGroups.all { alternatives ->
                    alternatives.any { marker -> labels.any { it.contains(marker) } }
                }
                if (ready) {
                    if (stableSince == 0L) stableSince = SystemClock.elapsedRealtime()
                    if (SystemClock.elapsedRealtime() - stableSince >= 800) {
                        screenshot(File(output, filename))
                        return
                    }
                } else {
                    stableSince = 0L
                }
                Thread.sleep(200)
            }
            screenshot(File(output, "failed.png"))
            error("$filename: expected $expectedTextGroups in active preview page; labels=$lastLabels")
        }
    }

    private fun visibleLabels(root: AccessibilityNodeInfo?): List<String> {
        val labels = ArrayList<String>()
        fun visit(node: AccessibilityNodeInfo?) {
            if (node == null) return
            if (node.isVisibleToUser) {
                node.text?.toString()?.let(labels::add)
                node.contentDescription?.toString()?.let(labels::add)
            }
            repeat(node.childCount) { visit(node.getChild(it)) }
        }
        visit(root)
        return labels
    }

    private fun screenshot(file: File) {
        val bitmap = requireNotNull(ui.takeScreenshot()) { "Android did not return a screen bitmap" }
        try {
            assertTrue(bitmap.width > 0 && bitmap.height > 0)
            file.outputStream().use {
                assertTrue("Could not encode ${file.name}", bitmap.compress(Bitmap.CompressFormat.PNG, 100, it))
            }
            assertTrue(file.length() > 0)
        } finally {
            bitmap.recycle()
        }
    }

    private companion object {
        const val PREVIEW_SUB_TAB = "com.glassous.betterhrbust.extra.PREVIEW_SUB_TAB"
        const val PREVIEW_OPEN_AI = "com.glassous.betterhrbust.extra.PREVIEW_OPEN_AI"
    }
}

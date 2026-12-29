# Android 原生截图验证

目的：在没有本地 Android 设备的环境中编译和运行 BetterHRBUST 的实际 Android 客户端，保存可审阅的原生页面截图，而不是重新画一份 Web/Python/设计模拟图。

## 触发与使用

- 普通涉及 `android/` 或共享校历的 PR：验证 wrapper、安装依赖、运行 JVM 单元测试，构建 Debug 预览安装包及其 instrumentation APK。**不自动启动模拟器**。
- 工作流已经存在于默认分支时，可打开 Actions → Android debug / native screenshots → Run workflow，选择待测分支；`render_screenshots` 默认开启，`check_first_run_guide` 可额外执行首登与真实系统权限页。
- 第一次在自己的公开 fork 验证时，无需修改默认分支。可从准备测试的最新上游提交创建一个专用分支 `ci/android-native-preview-<用途>`，把本 workflow 和全部配套文件作为**同一提交**推送到这个 fork 上。只在这类分支的 push 事件中自动渲染。若使用逐文件提交 API，先写测试和脚本，最后写 workflow，避免提前触发不完整构建。不要从旧 fork 默认分支把已过时的发布工作流一起带进来。正常工作分支、`main` 推送均不启动本工作流。删除分支也不会启动渲染。
- fork 的 Actions 若尚未启用，需要仓库拥有者在 Actions 页面启用。改变工作流文件须有正常的 GitHub 授权；如报权限错误，不要绕过。
- 仅公开仓库、GitHub 标准 `ubuntu-24.04` runner 执行。官方文档确认公开仓库的标准 runner 计算免费；产物保留时间很短，仍请注意账户的存储用量、仓库自定义策略和并发限制。不会选择付费大型 runner、购买额外资源、上传 Release 或触发部署。

## 获得产物

进入该提交的 Actions run，确认构建及 `render` 步骤成功，下载：

- `android-debug-preview-<commit SHA>`：预览调试 APK 和对应测试 APK，包名分别为 `com.glassous.betterhrbust.debug.widgetpreview` / `.test`。与正式版及普通 debug 分离，**不能作为正式发布包**。
- `android-native-screenshots-<commit SHA>`：实际截图与采集日志。两个视口 × 浅深双主题 × 7 个页面，共 28 张核心 PNG：
  - `phone/light` / `phone/dark`：1080×2400 px，420 dpi，字号比例 1.0（约 411dp 宽）。
  - `narrow-large-text/light` / `narrow-large-text/dark`：720×1600 px，360 dpi，字号比例 1.5（320dp 宽）。
  - 概览、周课表、成绩、考试、我的、AI 本地历史对话、AI 欢迎页。
  - 手动启用导览测试时，另外包含实际首登同步 / 页面导航 / 系统闹钟权限等 `first-run-guide/` 截图。
- `android-native-render-FAILED-<commit SHA>`：失败时的部分截图及日志。不能把这个 ZIP 当成通过验证的完整结果。

成功产物保留 3 天，失败诊断保留 1 天。请在保留期内下载截图。现有 `landing/scripts/capture-android.mjs` 不受影响；CI 不覆盖宣传页素材、不提交截图、不写发布分支。

## 安全与证据

- 使用现有 `localWidgetPreview=true` 和 `NativePreviewTest` 的虚构教务数据；不读取手机、真实学号、密码或 AI Key，不在构建中引用发布签名 secrets。
- 选用 API 36 AOSP 默认 x86_64 模拟器，实际编译平台仍是 37.2，不需要降低 compileSdk。每个截图场景从清空的预览包开始，配置屏幕、字体和主题。
- 仅允许指定模拟器序列号，确认 QEMU 和 ROOT。应用安装前，在模拟器设备内部设置 IPv4/IPv6 OUTPUT 防火墙，禁止非回环出口；任何规则无法建立或验证均失败。首登测试使用代码中既有的 loopback HTTP 假教务，不调用真实校园网、NekoHub 或 AI 服务。
- 只复用实际 `MainActivity`、实际页面与已有预览导航，不重建一份测试 UI。instrumentation 在前台窗口看到该页面的专属语义节点之后等待稳定，再调用系统 UiAutomation 抓取屏幕。不存在的页面、跳过的测试、缺失截图、重复页面截图、损坏或尺寸不符的 PNG 都会让运行失败；只有完整通过才上传为 verified。
- 每个产物保存提交 SHA、显示参数和真实 JUnit 输出。GitHub runner 上 AOSP/软件 GPU 的截图不是小米/三星等实体机验收；实机权限行为、不同 OEM、真实校园网、AI 请求、触控动效录屏需要另外验证。

## 维护

编译依赖跟随仓库 Android version catalog；GlesCompose v1.0.9 固定到实际 tag commit `41d67b3ee55a5b31dbe144738ea37989fd29f46d`，先通过原项目的 `:gles-ui:publishReleasePublicationToMavenLocal` 安装。升级 `com.glassous:gles-ui` 时同步调整 workflow 中 commit 与产物坐标。两项目均使用 Gradle 9.9.4 wrapper，其 distribution SHA-256 与 Gradle 官方分发一致。

运行轻量验证（不依赖 SDK）：

```bash
python3 android/ci/test_verify_native_png.py
bash -n android/ci/stage-apks.sh
bash -n android/ci/render-native.sh
actionlint .github/workflows/android-preview.yml
```

未来新增 UI 测试时，在 `CiNativeScreenshotTest` 中使用实际页面导航与专属的可见节点断言，并同步更新 `verify-native-png.py` 规定的产物清单。不应靠固定 sleep 或宣传图来冒充成功。若项目修改了页面文案或真实导航，应调整断言并重新运行，而不是删除验证。

参考：

- [Android SDK Manager](https://developer.android.com/tools/sdkmanager)，[官方 SDK 软件包索引](https://dl.google.com/android/repository/repository2-3.xml)
- [GlesCompose v1.0.9](https://github.com/Glassous/GlesCompose/tree/v1.0.9)
- [GitHub-hosted runner 的 Android 硬件加速](https://github.blog/changelog/2024-04-02-github-actions-hardware-accelerated-android-virtualization-now-available/)
- [GitHub Actions 触发事件](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows)
- [标准 runner 规格及计费](https://docs.github.com/en/actions/how-tos/write-workflows/choose-where-workflows-run/choose-the-runner-for-a-job)
- [GitHub Actions 产物和计费](https://docs.github.com/en/billing/concepts/product-billing/github-actions)

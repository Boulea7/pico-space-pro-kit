package com.example.spacepro.i18n

import com.example.spacepro.state.SpatialRoute

enum class StarterLocale {
    ZH_CN,
    EN_US,
}

data class StarterCopy(
    val tabLabels: Map<SpatialRoute, String>,
    val headings: Map<SpatialRoute, String>,
    val workspaceTitle: String,
    val workspaceBody: String,
    val commitButton: String,
    val audioCueButton: String,
    val tokensTitle: String,
    val tokensBody: String,
    val tokensHapticAudioNote: String,
    val reduceTransparency: String,
    val multiWinTitle: String,
    val multiWinBody: String,
    val reviewLifecycleButton: String,
    val ornamentInspector: String,
    val ornamentLangToggle: String,
    val inspectorTitle: String,
    val inspectorSubtitle: String,
    val inspectorMetrics: (commits: Int, cues: Int, audioLoaded: Boolean) -> String,
    val inspectorBackHint: String,
    val resetCounter: String,
    val closeInspector: String,
    val volumetricTitle: String,
    val volumetricBody: String,
    val statusReady: String,
    val statusSwitchedTab: (label: String) -> String,
    val statusCommitted: (count: Int) -> String,
    val statusAudioPlayed: (count: Int, loaded: Boolean) -> String,
    val statusInspectorOpened: String,
    val statusInspectorClosed: String,
    val statusReset: String,
    val statusLocaleSwitched: String,
)

object StarterStrings {
    private val zhCn = StarterCopy(
        tabLabels = mapOf(SpatialRoute.WORKSPACE to "计数", SpatialRoute.TOKENS to "规格", SpatialRoute.MULTIWIN to "侧窗"),
        headings = mapOf(SpatialRoute.WORKSPACE to "计数器", SpatialRoute.TOKENS to "交互规格", SpatialRoute.MULTIWIN to "独立显示"),
        workspaceTitle = "本次计数",
        workspaceBody = "注视按钮后捏合，或按下手柄扳机。",
        commitButton = "计数一次",
        audioCueButton = "试听提示音",
        tokensTitle = "按钮与文字",
        tokensBody = "点击区域 60 dp，按钮间距 16 dp，重置按钮间距 24 dp。",
        tokensHapticAudioNote = "正文字号为 17 sp，次要文字为 15 sp。选中按钮时提供反馈。",
        reduceTransparency = "减少透明度",
        multiWinTitle = "在旁边查看计数",
        multiWinBody = "主窗口继续计数时，右侧窗口会同步更新。",
        reviewLifecycleButton = "打开侧窗",
        ornamentInspector = "计数详情",
        ornamentLangToggle = "English",
        inspectorTitle = "计数详情",
        inspectorSubtitle = "与主窗口同步",
        inspectorMetrics = { commits, cues, loaded ->
            "计数  $commits\n试听次数  $cues\n声音文件  ${if (loaded) "已加载" else "未加载"}"
        },
        inspectorBackHint = "重置会清空计数和试听次数。",
        resetCounter = "重置计数",
        closeInspector = "关闭",
        volumetricTitle = "立体窗",
        volumetricBody = "这是可单独打开的辅助窗口。",
        statusReady = "准备就绪",
        statusSwitchedTab = { label -> label },
        statusCommitted = { count -> "已计数 $count 次" },
        statusAudioPlayed = { count, _ -> "已请求提示音 $count 次" },
        statusInspectorOpened = "详情已打开",
        statusInspectorClosed = "详情已关闭",
        statusReset = "计数已归零",
        statusLocaleSwitched = "简体中文",
    )

    private val enUs = StarterCopy(
        tabLabels = mapOf(SpatialRoute.WORKSPACE to "Count", SpatialRoute.TOKENS to "Layout", SpatialRoute.MULTIWIN to "Display"),
        headings = mapOf(SpatialRoute.WORKSPACE to "Counter", SpatialRoute.TOKENS to "Interaction sizes", SpatialRoute.MULTIWIN to "Side display"),
        workspaceTitle = "Current count",
        workspaceBody = "Look at the button and pinch, or press the controller trigger.",
        commitButton = "Add one",
        audioCueButton = "Preview sound",
        tokensTitle = "Controls and text",
        tokensBody = "60 dp hit targets, 16 dp between controls, and 24 dp next to reset.",
        tokensHapticAudioNote = "Body text is 17 sp and captions are 15 sp. Select a control for feedback.",
        reduceTransparency = "Reduce transparency",
        multiWinTitle = "Keep the count alongside",
        multiWinBody = "The side display updates as you add items in the main window.",
        reviewLifecycleButton = "Open display",
        ornamentInspector = "Count details",
        ornamentLangToggle = "中文",
        inspectorTitle = "Count details",
        inspectorSubtitle = "Synced with the workspace",
        inspectorMetrics = { commits, cues, loaded ->
            "Count  $commits\nSound previews  $cues\nAudio file  ${if (loaded) "Loaded" else "Unavailable"}"
        },
        inspectorBackHint = "Reset clears the count and sound preview total.",
        resetCounter = "Reset count",
        closeInspector = "Close",
        volumetricTitle = "Volume",
        volumetricBody = "A companion window that can open on its own.",
        statusReady = "Ready",
        statusSwitchedTab = { label -> label },
        statusCommitted = { count -> "Count $count" },
        statusAudioPlayed = { count, _ -> "Sound requests  $count" },
        statusInspectorOpened = "Display open",
        statusInspectorClosed = "Display closed",
        statusReset = "Count reset",
        statusLocaleSwitched = "English",
    )

    fun forLocale(locale: StarterLocale): StarterCopy = when (locale) {
        StarterLocale.ZH_CN -> zhCn
        StarterLocale.EN_US -> enUs
    }
}

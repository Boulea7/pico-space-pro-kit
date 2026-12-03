package com.example.spacepro.i18n

import com.example.spacepro.state.SpatialRoute

enum class StarterLocale {
    ZH_CN,
    EN_US,
}

data class StarterCopy(
    val appTitle: String,
    val subtitleSpec: String,
    val tabLabels: Map<SpatialRoute, String>,
    val headings: Map<SpatialRoute, String>,
    val workspaceTitle: String,
    val workspaceBody: (commits: Int, cues: Int, status: String) -> String,
    val commitButton: (commits: Int) -> String,
    val audioCueButton: String,
    val openInspectorButton: String,
    val tokensTitle: String,
    val tokensBody: String,
    val tokensHapticAudioNote: String,
    val multiWinTitle: String,
    val multiWinBody: (volumetricId: String) -> String,
    val reviewLifecycleButton: String,
    val ornamentInspector: String,
    val ornamentAudioCue: String,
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
        appTitle = "SpacePro 空间旗舰模板",
        subtitleSpec = "PICO Spatial Compose 6.3.4 · TabBar + Subwindow + Augment · ≥60.dp 热区 · 零悬停震动",
        tabLabels = mapOf(
            SpatialRoute.WORKSPACE to "空间台",
            SpatialRoute.TOKENS to "规范",
            SpatialRoute.MULTIWIN to "多窗",
        ),
        headings = mapOf(
            SpatialRoute.WORKSPACE to "云晶空间工作台",
            SpatialRoute.TOKENS to "云晶人因与触觉音频令牌",
            SpatialRoute.MULTIWIN to "平面与体积多窗协同",
        ),
        workspaceTitle = "克制的眼手捏合、宽频触觉与空间音效",
        workspaceBody = { commits, cues, status ->
            "所有交互控件严格执行 60.dp 热区与 16.dp 间距，悬停零震动；仅在显式捏合或扳机提交时触发 rememberSpatialHapticFeedback() 宽频反馈与 AudioResource 空间音效。当前提交：$commits · 音效：$cues · $status。"
        },
        commitButton = { count -> "捏合提交 ($count)" },
        audioCueButton = "播放空间音效",
        openInspectorButton = "打开 Subwindow 检视",
        tokensTitle = "可复用 SpatialTokens.kt 与 6.3.4 空间原语",
        tokensBody = "HitMin = 60.dp · GapMin = 16.dp · DestructiveGap = 24.dp · 圆角 = 32/22/16.dp · 正文 = 17.sp Medium · 元信息 = 14.sp Medium。",
        tokensHapticAudioNote = "内置 ZeroHoverBuzzHapticConfiguration（零悬停马达噪音）、AudioResource 资产预载（audio/spatial_commit_cue.wav）、OnBackInvokedCallback 6DoF 手柄 Y/B 返回拦截与 PXRC-Package-R1001 三层 1024×1024 空间图标。",
        multiWinTitle = "共享空间 Planar + Volumetric + Subwindow + Augment",
        multiWinBody = { id ->
            "通过 TabBar 承载左侧收起导航、Augment 承载底部单一胶囊、右侧 Subwindow 承载按需侧窗检视，并预置伴随立体容器 WindowContainer(id = \"$id\")。"
        },
        reviewLifecycleButton = "检视 Subwindow 生命周期",
        ornamentInspector = "侧窗检视",
        ornamentAudioCue = "空间音效",
        ornamentLangToggle = "EN",
        inspectorTitle = "Subwindow 空间检视侧窗",
        inspectorSubtitle = "原生云晶附着右侧 Subwindow，支持按钮关闭或 6DoF 手柄 Y/B 返回键优雅收起。",
        inspectorMetrics = { commits, cues, loaded ->
            "空间提交：$commits 次 · 空间音效：$cues 次 · AudioResource 状态：${if (loaded) "已加载 WAV 资产" else "系统空间音效就绪"}。"
        },
        inspectorBackHint = "破坏性重置按钮与关闭按钮以 SpatialTokens.DestructiveGap (24.dp) 隔离，防止眼动捏合误触。",
        resetCounter = "重置计数",
        closeInspector = "关闭侧窗",
        volumetricTitle = "Volumetric 立体伴随容器",
        volumetricBody = "640 × 480 × 480 dp 立体伴随容器，内置校准云晶玻璃背板（CE-001），确保透视背景下文字清晰可读。",
        statusReady = "共享空间已就绪 · 云晶玻璃",
        statusSwitchedTab = { label -> "当前视图：$label" },
        statusCommitted = { count -> "已完成第 #$count 次捏合提交（触觉 + 音效）" },
        statusAudioPlayed = { count, loaded ->
            if (loaded) "已播放 AudioResource 空间音效 (#$count)" else "已播放系统空间音效 (#$count)"
        },
        statusInspectorOpened = "已展开右侧 Subwindow 检视窗",
        statusInspectorClosed = "已收起 Subwindow 检视窗",
        statusReset = "会话计数器已重置",
        statusLocaleSwitched = "已切换为简体中文",
    )

    private val enUs = StarterCopy(
        appTitle = "SpacePro Compose Flagship",
        subtitleSpec = "PICO Spatial Compose 6.3.4 · TabBar + Subwindow + Augment · >=60.dp hits · Zero Hover Buzz",
        tabLabels = mapOf(
            SpatialRoute.WORKSPACE to "Home",
            SpatialRoute.TOKENS to "Tokens",
            SpatialRoute.MULTIWIN to "3D",
        ),
        headings = mapOf(
            SpatialRoute.WORKSPACE to "Cloud Crystal Spatial Workspace",
            SpatialRoute.TOKENS to "Ergonomics, Haptics & Audio Tokens",
            SpatialRoute.MULTIWIN to "Planar + Volumetric Multi-Window",
        ),
        workspaceTitle = "Deliberate Pinch, Broadband Haptics & Spatial Audio",
        workspaceBody = { commits, cues, status ->
            "Every control enforces 60.dp targets and 16.dp spacing with zero hover buzz. Deliberate commits trigger rememberSpatialHapticFeedback() and the AudioResource cue. Commits: $commits · Cues: $cues · $status."
        },
        commitButton = { count -> "Commit Pinch ($count)" },
        audioCueButton = "Play Audio Cue",
        openInspectorButton = "Open Subwindow Inspector",
        tokensTitle = "Reusable SpatialTokens.kt & 6.3.4 Primitives",
        tokensBody = "HitMin = 60.dp · GapMin = 16.dp · DestructiveGap = 24.dp · Radii = 32/22/16.dp · Body = 17.sp Medium · Metadata = 14.sp Medium.",
        tokensHapticAudioNote = "Ships with ZeroHoverBuzzHapticConfiguration, AudioResource cue preloading (audio/spatial_commit_cue.wav), OnBackInvokedCallback controller Y/B interception, and a PXRC-Package-R1001 3-layer 1024x1024 spatial icon.",
        multiWinTitle = "Shared Space Planar + Volumetric + Subwindow + Augment",
        multiWinBody = { id ->
            "Combines native leading TabBar, bottom Augment pill, on-demand right Subwindow inspector, and a calibrated companion WindowContainer(id = \"$id\")."
        },
        reviewLifecycleButton = "Review Subwindow Lifecycle",
        ornamentInspector = "Inspector",
        ornamentAudioCue = "Audio Cue",
        ornamentLangToggle = "中文",
        inspectorTitle = "Subwindow Spatial Inspector",
        inspectorSubtitle = "Native Cloud Crystal right-side Subwindow, dismissible via Close button or 6DoF controller Y/B back.",
        inspectorMetrics = { commits, cues, loaded ->
            "Commits: $commits · Audio cues: $cues · AudioResource: ${if (loaded) "WAV asset loaded" else "System spatial cue ready"}."
        },
        inspectorBackHint = "Destructive reset is separated from Close by SpatialTokens.DestructiveGap (24.dp) to prevent accidental gaze-pinch taps.",
        resetCounter = "Reset Counter",
        closeInspector = "Close",
        volumetricTitle = "Volumetric Companion Container",
        volumetricBody = "640 x 480 x 480 dp companion container with calibrated Cloud Crystal backdrop (CE-001) so passthrough stays legible.",
        statusReady = "Ready in Shared Space · Cloud Crystal",
        statusSwitchedTab = { label -> "Viewing $label" },
        statusCommitted = { count -> "Deliberate spatial commit #$count (haptic + cue)" },
        statusAudioPlayed = { count, loaded ->
            if (loaded) "Played AudioResource cue (#$count)" else "Played system spatial cue (#$count)"
        },
        statusInspectorOpened = "Opened right Subwindow inspector",
        statusInspectorClosed = "Dismissed Subwindow inspector",
        statusReset = "Session counters reset",
        statusLocaleSwitched = "Switched to English",
    )

    fun forLocale(locale: StarterLocale): StarterCopy =
        when (locale) {
            StarterLocale.ZH_CN -> zhCn
            StarterLocale.EN_US -> enUs
        }
}

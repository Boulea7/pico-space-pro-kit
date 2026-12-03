export type Locale = 'zh-CN' | 'en-US'

export interface TokenSpecRow {
  readonly token: string
  readonly value: string
  readonly role: string
}

export interface MaterialPresetCopy {
  readonly id: string
  readonly label: string
  readonly color: string
}

export interface Messages {
  readonly documentTitle: string
  readonly navAriaLabel: string
  readonly ornamentAriaLabel: string
  readonly rail: {
    readonly workspace: string
    readonly scene: string
    readonly tokens: string
  }
  readonly headings: {
    readonly workspace: string
    readonly scene: string
    readonly tokens: string
  }
  readonly subtitles: {
    readonly workspace: string
    readonly scene: string
    readonly tokens: string
  }
  readonly badge: {
    readonly active: string
    readonly preview: string
    readonly shortActive: string
    readonly shortPreview: string
  }
  readonly workspace: {
    readonly commitTitle: string
    readonly commitBody: string
    readonly activeNoteLabel: string
    readonly commitCountLabel: string
    readonly commitButton: (count: number) => string
    readonly open3dButton: string
    readonly multiWinTitle: string
    readonly multiWinBody: string
    readonly lastEventLabel: string
    readonly detachButton: string
    readonly inspectButton: string
    readonly defaultNote: string
    readonly defaultStatus: string
  }
  readonly scene: {
    readonly title: string
    readonly body: string
    readonly materials: readonly MaterialPresetCopy[]
    readonly materialApplied: (label: string) => string
  }
  readonly tokens: {
    readonly title: string
    readonly bodyPrefix: string
    readonly bodyConnector: string
    readonly bodySuffix: string
    readonly tableAria: string
    readonly colToken: string
    readonly colValue: string
    readonly colGuarantee: string
    readonly rows: readonly TokenSpecRow[]
  }
  readonly ornament: {
    readonly inspector: string
    readonly multiWindow: string
    readonly langToggle: string
    readonly langAria: string
  }
  readonly modal: {
    readonly title: string
    readonly subtitle: string
    readonly inputLabel: string
    readonly reset: string
    readonly cancel: string
    readonly save: string
  }
  readonly feedback: {
    readonly pinchCommitted: (count: number) => string
    readonly detachedOpened: string
    readonly inlineOpened: string
    readonly sessionReset: string
    readonly noteSaved: string
    readonly localeSwitched: string
  }
  readonly detached: {
    readonly title: string
    readonly subtitle: string
    readonly cardTitle: string
    readonly cardBody: (hit: number, gap: number, destructive: number, bodyPx: number) => string
    readonly ornamentNote: string
    readonly closeWindow: string
  }
}

const STORAGE_KEY = 'spacepro.webspatial.locale'

export const MESSAGES: Record<Locale, Messages> = {
  'zh-CN': {
    documentTitle: 'PICO Space Pro · WebSpatial React 2.0 空间旗舰模板',
    navAriaLabel: '空间主导航',
    ornamentAriaLabel: '底部空间快捷装饰条',
    rail: {
      workspace: '空间台',
      scene: '3D 实景',
      tokens: '规范',
    },
    headings: {
      workspace: '云晶空间工作台',
      scene: '声明式 3D Reality 场景',
      tokens: '空间人因与云晶设计令牌',
    },
    subtitles: {
      workspace:
        '透明系统底板（baseplate_visibility: hidden）+ --xr-background-material: transparent 单层云晶玻璃、左侧收起纵轨、底部原生 <Ornament> 胶囊与弹簧过渡。',
      scene:
        '通过 WebSpatial 2.0 <Reality> 与 <SceneGraph> 挂载声明式 3D 实体，搭配校准正向 Z 抬升与高对比度材质预设。',
      tokens:
        '可直接复用的 CSS 与 TypeScript 空间令牌，默认满足 CE-001..CE-016、SP-ERG 与 SP-WEBSPATIAL-001 全部校验。',
    },
    badge: {
      active: 'WebSpatial 运行时：已激活',
      preview: 'WebSpatial 运行时：2D 预览',
      shortActive: '空间态已激活',
      shortPreview: '2D 预览模式',
    },
    workspace: {
      commitTitle: '克制的眼动注视与捏合提交',
      commitBody:
        '视线悬停保持安静（零悬停位移与零音效骚扰），所有状态提交仅响应显式眼手捏合、手柄扳机或点击操作。',
      activeNoteLabel: '当前标注',
      commitCountLabel: '提交次数',
      commitButton: count => `捏合提交 (${count})`,
      open3dButton: '进入 3D 场景',
      multiWinTitle: '多窗体与完整生命周期',
      multiWinBody:
        '支持通过 initScene() 拆出独立空间检视窗并列排布，或打开内置检视面板完成“打开 → 保存/重置 → 关闭”闭环。',
      lastEventLabel: '最近事件',
      detachButton: '拆出独立检视窗',
      inspectButton: '打开空间检视',
      defaultNote: 'PICO OS 6 云晶空间旗舰模板',
      defaultStatus: '共享空间已就绪 · 透明底板',
    },
    scene: {
      title: '3D Reality 声明式场景图',
      body: '切换下方校准材质预设。每个按钮严格满足 60px 最小命中热区与 16px 安全间距。',
      materials: [
        { id: 'crystalSkyMat', label: '云境天青', color: '#38bdf8' },
        { id: 'crystalMintMat', label: '极光薄荷', color: '#34d399' },
        { id: 'crystalAmberMat', label: '暖珀流金', color: '#fbbf24' },
      ],
      materialApplied: label => `已切换 3D 材质：${label}`,
    },
    tokens: {
      title: '可复用空间人因与弹簧令牌',
      bodyPrefix: '直接引入 ',
      bodyConnector: ' 与 ',
      bodySuffix: ' 即可在任意 PICO OS 6 WebSpatial 2.0 工程中复用。',
      tableAria: '空间人因与材质令牌表',
      colToken: '令牌名',
      colValue: '基准值',
      colGuarantee: '空间人因与规范保障',
      rows: [
        {
          token: '--xr-background-material',
          value: 'transparent',
          role: '透明宿主基底 + app.webmanifest hidden 底板，消除黑/白实心背板 (CE-001)',
        },
        {
          token: '<Ornament attachmentAnchor="bottom">',
          value: 'bottom / back',
          role: '底部胶囊装饰条（禁用 top/topFront/topBack，遵守 SP-WEBSPATIAL-001）',
        },
        {
          token: '--sp-hit-min',
          value: '60px',
          role: '1.75m 眼动注视与 6DoF 指针最小命中热区 (SP-ERG-001)',
        },
        {
          token: '--sp-gap-min / --sp-destructive-gap',
          value: '16px / 24px',
          role: '相邻控件最小间距与破坏性操作安全隔离 (SP-ERG-002)',
        },
        {
          token: '--sp-font-body',
          value: '17px / 500',
          role: '微 OLED 抗闪烁 Medium 正文字号规范 (CE-002)',
        },
        {
          token: '--sp-spring-enter',
          value: '340ms spring',
          role: '云晶空间弹性过渡曲线，自动响应系统减弱动态效果偏好',
        },
      ],
    },
    ornament: {
      inspector: '空间检视',
      multiWindow: '独立多窗',
      langToggle: 'EN',
      langAria: '切换界面语言为英文',
    },
    modal: {
      title: '空间工作台检视器',
      subtitle: '切勿在打开面板时自动聚焦输入框；仅当用户主动捏合或点击输入框时唤起虚拟键盘。',
      inputLabel: '空间标注文本',
      reset: '重置会话',
      cancel: '取消',
      save: '保存并关闭',
    },
    feedback: {
      pinchCommitted: count => `空间捏合已提交 (#${count})`,
      detachedOpened: '已通过 initScene() 打开独立空间检视窗',
      inlineOpened: '已打开内置空间检视面板',
      sessionReset: '会话状态已重置',
      noteSaved: '空间标注已保存',
      localeSwitched: '已切换为简体中文',
    },
    detached: {
      title: '独立空间检视窗',
      subtitle: '通过 WebSpatial 2.0 initScene() 拆出的共享空间副窗，与主工作台并列呈现。',
      cardTitle: '空间人因基线',
      cardBody: (hit, gap, destructive, bodyPx) =>
        `命中热区下限：${hit}px · 控件间距：${gap}px · 破坏性隔离：${destructive}px · 正文字号：${bodyPx}px Medium。`,
      ornamentNote: '锚点：bottom / contentAlignment：back · 透明系统底板',
      closeWindow: '关闭窗口',
    },
  },
  'en-US': {
    documentTitle: 'PICO Space Pro · WebSpatial React 2.0 Flagship Starter',
    navAriaLabel: 'Primary spatial navigation',
    ornamentAriaLabel: 'Bottom spatial ornament controls',
    rail: {
      workspace: 'Home',
      scene: '3D',
      tokens: 'Tokens',
    },
    headings: {
      workspace: 'Cloud Crystal Spatial Workspace',
      scene: 'Declarative 3D Reality Scene',
      tokens: 'Spatial Ergonomics & Cloud Crystal Tokens',
    },
    subtitles: {
      workspace:
        'Transparent baseplate (baseplate_visibility: hidden) + --xr-background-material: transparent glass, collapsed leading rail, native bottom <Ornament>, and spring transitions.',
      scene:
        'Mounts declarative WebSpatial 2.0 <Reality> and <SceneGraph> 3D entities with positive Z elevation and high-contrast material presets.',
      tokens:
        'Reusable CSS and TypeScript spatial tokens verified against CE-001..CE-016, SP-ERG, and SP-WEBSPATIAL-001 rules.',
    },
    badge: {
      active: 'WebSpatial Runtime: Active',
      preview: 'WebSpatial Runtime: 2D Preview',
      shortActive: 'Spatial Active',
      shortPreview: '2D Preview',
    },
    workspace: {
      commitTitle: 'Deliberate Spatial Commit',
      commitBody:
        'Hover stays calm and silent (zero layout jump or hover-audio spam). Actions commit only on explicit eye-pinch, controller trigger, or click.',
      activeNoteLabel: 'Active note',
      commitCountLabel: 'Commits',
      commitButton: count => `Commit Pinch (${count})`,
      open3dButton: 'Open 3D Scene',
      multiWinTitle: 'Multi-Window & Complete Lifecycle',
      multiWinBody:
        'Detach a side-by-side spatial inspector via initScene() or open the inline inspector modal with a complete open → save/reset → dismiss lifecycle.',
      lastEventLabel: 'Last event',
      detachButton: 'Detach Inspector Window',
      inspectButton: 'Inspect Settings',
      defaultNote: 'PICO OS 6 Cloud Crystal Flagship Starter',
      defaultStatus: 'Ready in Shared Space · Transparent Baseplate',
    },
    scene: {
      title: '3D Reality Scene Graph',
      body: 'Switch calibrated material presets below. Every control meets the 60px hit-target and 16px gutter floor.',
      materials: [
        { id: 'crystalSkyMat', label: 'Cloud Sky', color: '#38bdf8' },
        { id: 'crystalMintMat', label: 'Aurora Mint', color: '#34d399' },
        { id: 'crystalAmberMat', label: 'Warm Amber', color: '#fbbf24' },
      ],
      materialApplied: label => `3D material switched: ${label}`,
    },
    tokens: {
      title: 'Reusable Ergonomics & Spring Tokens',
      bodyPrefix: 'Import ',
      bodyConnector: ' and ',
      bodySuffix: ' directly into any PICO OS 6 WebSpatial 2.0 app.',
      tableAria: 'Spatial Ergonomics Token Table',
      colToken: 'Token',
      colValue: 'Baseline',
      colGuarantee: 'Spatial Ergonomic Guarantee',
      rows: [
        {
          token: '--xr-background-material',
          value: 'transparent',
          role: 'Transparent host surface + app.webmanifest hidden baseplate (CE-001)',
        },
        {
          token: '<Ornament attachmentAnchor="bottom">',
          value: 'bottom / back',
          role: 'Bottom pill ornament (zero banned top/topFront/topBack anchors, SP-WEBSPATIAL-001)',
        },
        {
          token: '--sp-hit-min',
          value: '60px',
          role: 'Minimum eye-gaze + pinch hit target at 1.75m (SP-ERG-001)',
        },
        {
          token: '--sp-gap-min / --sp-destructive-gap',
          value: '16px / 24px',
          role: 'Minimum control gutter and destructive safety separation (SP-ERG-002)',
        },
        {
          token: '--sp-font-body',
          value: '17px / 500',
          role: 'Calm Medium body typography preventing micro-OLED shimmer (CE-002)',
        },
        {
          token: '--sp-spring-enter',
          value: '340ms spring',
          role: 'Calibrated Cloud Crystal spring easing with reduced-motion fallback',
        },
      ],
    },
    ornament: {
      inspector: 'Inspector',
      multiWindow: 'Multi-Window',
      langToggle: '中文',
      langAria: 'Switch interface language to Simplified Chinese',
    },
    modal: {
      title: 'Workspace Inspector',
      subtitle:
        'Never auto-focus inputs on panel open; virtual keyboard opens only when you deliberately pinch or tap the field.',
      inputLabel: 'Workspace Label',
      reset: 'Reset Session',
      cancel: 'Cancel',
      save: 'Save & Close',
    },
    feedback: {
      pinchCommitted: count => `Spatial pinch committed (#${count})`,
      detachedOpened: 'Opened detached multi-window inspector via initScene()',
      inlineOpened: 'Opened inline workspace inspector',
      sessionReset: 'Session metrics reset',
      noteSaved: 'Workspace label saved',
      localeSwitched: 'Switched to English',
    },
    detached: {
      title: 'Detached Spatial Inspector',
      subtitle:
        'Secondary PICO OS 6 Shared Space window opened via initScene() alongside your primary workspace.',
      cardTitle: 'Spatial Ergonomics Baseline',
      cardBody: (hit, gap, destructive, bodyPx) =>
        `Hit target floor: ${hit}px · Control gap: ${gap}px · Destructive gap: ${destructive}px · Body: ${bodyPx}px Medium.`,
      ornamentNote: 'Anchor: bottom / contentAlignment: back · Transparent baseplate',
      closeWindow: 'Close Window',
    },
  },
}

export function resolveInitialLocale(): Locale {
  if (typeof window === 'undefined') return 'zh-CN'

  const queryLang = new URLSearchParams(window.location.search).get('lang')?.toLowerCase()
  if (queryLang === 'en' || queryLang === 'en-us') return 'en-US'
  if (queryLang === 'zh' || queryLang === 'zh-cn') return 'zh-CN'

  try {
    const saved = window.localStorage.getItem(STORAGE_KEY)
    if (saved === 'en-US' || saved === 'zh-CN') return saved
  } catch {
    // Ignore storage restriction in sandboxed runtimes.
  }

  // Flagship PICO Space Pro default is Simplified Chinese (zh-CN).
  return 'zh-CN'
}

export function persistLocale(locale: Locale): void {
  if (typeof window === 'undefined') return
  try {
    window.localStorage.setItem(STORAGE_KEY, locale)
  } catch {
    // Ignore storage restriction in sandboxed runtimes.
  }
}

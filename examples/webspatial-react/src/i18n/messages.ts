export type Locale = 'zh-CN' | 'en-US'

const STORAGE_KEY = 'spacepro.webspatial.locale'

export const MESSAGES = {
  'zh-CN': {
    title: '空间练习', nav: '视图', tools: '窗口工具', tabs: ['计数', '材质', '规格'],
    counter: '计数器', hint: '按加号计数，按减号可撤回一次。', add: '计数一次', subtract: '减去一次',
    edit: '编辑名称', name: '计数器名称', unnamed: '本次计数', save: '保存', cancel: '取消',
    reset: '重置计数', resetTitle: '将计数归零？', resetHint: '计数器名称会保留。', close: '关闭',
    detach: '独立查看', detached: '计数显示', inline: '当前环境无法打开独立显示，可在这里查看计数。',
    localOnly: '浏览器限制了存储。计数仅保留在本窗口，关闭后会丢失。', writeFailed: '更改未保存。请重试。',
    glass: '材质对照', surfaceHelp: '选择试片，更改底部导航的材质。', surfaceLabel: '导航材质',
    frosted: '磨砂玻璃', solid: '不透明', frostedNote: '保留背景层次', solidNote: '隔开背景纹理',
    reduce: '当前环境使用不透明控件。', environment: '预览环境',
    environments: { dunes: '沙丘实景', softbox: '摄影棚 · 柔光', rim: '摄影棚 · 轮廓光', white: '白色背景', black: '黑色背景' },
    environmentCaptions: { dunes: '梅斯基特沙丘，美国死亡谷国家公园 · NPS', softbox: '左上柔光，右后方补光 · Blender 摄影棚', rim: '右后方轮廓光 · 同一机位与纸材', white: '白色背景 · 观察亮部边缘', black: '黑色背景 · 观察透光与文字对比' },
    studioAlt: '摄影棚中白色、沙色与灰蓝色纸张的弧面。',
    pictureAlt: '浅金色远山下，树枝横卧在有细纹的沙丘上。', geometry: '查看空间几何体', sceneHint: '选择颜色查看球体和方块。', flat: '二维光照示意', spatial: '空间几何 · 纯色材质',
    colors: ['岩灰', '海蓝', '陶土'], sizes: '交互规格', sizeLabels: ['点击区域', '按钮间距', '重置按钮间距', '正文字号'],
    language: 'English', langAria: '切换到英语', returnMain: '返回主窗口',
  },
  'en-US': {
    title: 'Spatial practice', nav: 'Views', tools: 'Window tools', tabs: ['Count', 'Material', 'Layout'],
    counter: 'Counter', hint: 'Use plus to count and minus to step back.', add: 'Add one', subtract: 'Subtract one',
    edit: 'Edit name', name: 'Counter name', unnamed: 'Current count', save: 'Save', cancel: 'Cancel',
    reset: 'Reset count', resetTitle: 'Reset the count to zero?', resetHint: 'Your counter name will stay the same.', close: 'Close',
    detach: 'Open display', detached: 'Count display', inline: 'A separate display is unavailable here. Your count is shown below.',
    localOnly: 'Storage is unavailable. Your count lasts until you close this window.', writeFailed: 'Your change could not be saved. Try again.',
    glass: 'Surface comparison', surfaceHelp: 'Choose a sample to change the navigation surface.', surfaceLabel: 'Navigation surface',
    frosted: 'Frosted glass', solid: 'Opaque', frostedNote: 'Lets the scene show through', solidNote: 'Separates text from detail',
    reduce: 'Opaque controls are active in this environment.', environment: 'Preview environment',
    environments: { dunes: 'Dune photograph', softbox: 'Studio · Softbox', rim: 'Studio · Rim light', white: 'White background', black: 'Black background' },
    environmentCaptions: { dunes: 'Mesquite Flat Sand Dunes, Death Valley National Park · NPS', softbox: 'Upper-left softbox with a rear-right fill · Blender studio', rim: 'Rear-right rim light · Same camera and paper', white: 'White background · Inspect the highlight edges', black: 'Black background · Inspect transmission and text contrast' },
    studioAlt: 'Curved sheets of white, sand and blue-grey paper in a studio.',
    pictureAlt: 'A weathered branch rests on rippled dunes beneath sunlit mountains.', geometry: 'View spatial shapes', sceneHint: 'Choose a colour for the sphere and cube.', flat: '2D lighting preview', spatial: 'Spatial shapes · Unlit colour',
    colors: ['Slate', 'Ocean', 'Clay'], sizes: 'Interaction sizes', sizeLabels: ['Hit target', 'Control spacing', 'Reset button spacing', 'Body type'],
    language: '中文', langAria: 'Switch to Simplified Chinese', returnMain: 'Back to workspace',
  },
} as const

export function resolveInitialLocale(): Locale {
  const language = new URLSearchParams(window.location.search).get('lang')?.toLowerCase()
  if (language === 'en' || language === 'en-us') return 'en-US'
  if (language === 'zh' || language === 'zh-cn') return 'zh-CN'
  try {
    if (localStorage.getItem(STORAGE_KEY) === 'en-US') return 'en-US'
  } catch {
    // Embedded browsers may disable local storage.
  }
  return 'zh-CN'
}

export function persistLocale(locale: Locale) {
  try {
    localStorage.setItem(STORAGE_KEY, locale)
  } catch {
    // The current window still uses the chosen language.
  }
}

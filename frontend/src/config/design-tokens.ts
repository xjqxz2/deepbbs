// 全局视觉令牌：与设计图（dsg_afabe0c2）保持一致。
// 颜色、圆角、间距只在这里定义，组件内通过 var(--db-*) 引用，
// 避免同一色值散落在多个组件里。
export const designTokens = {
  // 页面背景与层级。
  background: '#060A13',
  backgroundElevated: '#0A101E',
  surface: '#0D1524',
  surfaceSecondary: '#111B2E',
  border: '#1B2942',
  borderStrong: '#2A3A58',
  // 文本层级。
  text: '#E8EEF9',
  textSecondary: '#97A7C2',
  textMuted: '#61718C',
  textFaint: '#3D4A63',
  // 品牌色：青色用于强调/可交互，紫色用于辅助光晕。
  accent: '#35E0D0',
  accentSecondary: '#7C5CFF',
  // 布局尺寸。
  containerWidth: 1200,
  sidebarWidth: 352,
  headerHeight: 64,
  radiusLarge: 14,
  radiusMedium: 10,
  radiusSmall: 8,
} as const

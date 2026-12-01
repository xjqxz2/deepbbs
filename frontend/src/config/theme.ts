// Ant Design Vue 主题配置。
//
// 采用暗色算法 + 品牌 token，保证所有 a-* 组件（输入框、分页、抽屉、
// 消息提示等）与自定义页面样式处于同一视觉体系。
import { theme as antTheme } from 'ant-design-vue'

export const appTheme = {
  algorithm: antTheme.darkAlgorithm,
  token: {
    colorPrimary: '#35E0D0',
    colorInfo: '#35E0D0',
    colorSuccess: '#34D399',
    colorWarning: '#FBBF24',
    colorError: '#FB7185',
    colorBgBase: '#060A13',
    colorBgLayout: '#060A13',
    colorBgContainer: '#0D1524',
    colorBgElevated: '#0A101E',
    colorTextBase: '#E8EEF9',
    colorText: '#E8EEF9',
    colorTextSecondary: '#97A7C2',
    colorTextTertiary: '#61718C',
    colorBorder: '#1B2942',
    colorBorderSecondary: '#17223A',
    borderRadius: 10,
    borderRadiusLG: 14,
    fontFamily:
      'Inter, "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", "Noto Sans CJK SC", system-ui, -apple-system, sans-serif',
  },
  components: {
    Input: {
      colorBgContainer: '#0D1524',
      colorBorder: '#1B2942',
      hoverBorderColor: '#2A3A58',
      activeBorderColor: '#35E0D0',
      colorTextPlaceholder: '#61718C',
      paddingInline: 14,
    },
    Button: {
      defaultBg: '#0D1524',
      defaultBorderColor: '#2A3A58',
      defaultColor: '#E8EEF9',
      primaryColor: '#04121A',
    },
    Pagination: {
      itemBg: '#0D1524',
      itemLinkBg: '#0D1524',
      itemActiveBg: '#35E0D0',
      itemSize: 32,
    },
    Drawer: {
      colorBgElevated: '#0A101E',
    },
  },
}

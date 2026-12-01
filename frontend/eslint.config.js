// ESLint 扁平配置（ESLint 9）。
// 取舍：只启用 vue/essential 与 TypeScript 推荐规则，避免样式类规则淹没真正的问题。
import js from '@eslint/js'
import pluginVue from 'eslint-plugin-vue'
import globals from 'globals'
import tseslint from 'typescript-eslint'

export default tseslint.config(
  {
    ignores: ['dist/**', 'node_modules/**', 'test-results/**', 'playwright-report/**'],
  },
  js.configs.recommended,
  ...tseslint.configs.recommended,
  ...pluginVue.configs['flat/essential'],
  {
    languageOptions: {
      globals: { ...globals.browser, ...globals.node },
      parserOptions: {
        parser: tseslint.parser,
        extraFileExtensions: ['.vue'],
        ecmaVersion: 'latest',
        sourceType: 'module',
      },
    },
    rules: {
      // 页面组件采用目录命名（index.vue），不强制多词文件名。
      'vue/multi-word-component-names': 'off',
      // 业务代码禁止 any；如遇第三方类型确实未知，请用 unknown 收窄。
      '@typescript-eslint/no-explicit-any': 'error',
      // TypeScript 自身已检查未定义标识符，关闭基础规则避免重复误报。
      'no-undef': 'off',
      // 生产代码不输出 console，警告与错误保留给异常路径。
      'no-console': ['warn', { allow: ['warn', 'error'] }],
    },
  },
  {
    // 放在最后覆盖：开发辅助脚本允许输出构建/截图日志。
    files: ['scripts/**'],
    rules: { 'no-console': 'off' },
  },
)

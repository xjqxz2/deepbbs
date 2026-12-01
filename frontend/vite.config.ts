// Vite 入口只做薄转发：真正的构建/代理配置在 config/vite.ts，
// 保持根目录文件简短，便于快速定位配置来源。
import { defineConfig } from 'vite'
import { createAppConfig } from './config/vite'

export default defineConfig(({ mode }) => createAppConfig(mode))

<script setup lang="ts">
// App 根组件：只做全局主题与语言注入，页面结构交给 layouts。
import zhCN from 'ant-design-vue/es/locale/zh_CN'
import { appTheme } from '@/config/theme'
</script>

<template>
  <a-config-provider :locale="zhCN" :theme="appTheme">
    <router-view />
  </a-config-provider>
</template>

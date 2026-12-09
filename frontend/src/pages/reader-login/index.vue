<script setup lang="ts">
// 阅读端密钥认证页：进入 /show/bbs 前的唯一入口。
// 密钥只提交给后端换取 HttpOnly Cookie，前端不保存密钥明文。
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { LockOutlined } from '@ant-design/icons-vue'
import { loginReaderSession } from '@/composables/useReaderAuth'
import { READER_BASE_PATH } from '@/config/routes'
import { getErrorMessage } from '@/utils/request'

const route = useRoute()
const router = useRouter()

const key = ref('')
const submitting = ref(false)
const errorMessage = ref('')

/** redirectTarget 只允许跳回阅读端，避免开放重定向。 */
const redirectTarget = computed(() => {
  const raw = route.query.redirect
  if (typeof raw !== 'string') {
    return READER_BASE_PATH
  }
  if (raw !== READER_BASE_PATH && !raw.startsWith(`${READER_BASE_PATH}/`)) {
    return READER_BASE_PATH
  }
  if (raw.startsWith(`${READER_BASE_PATH}/login`)) {
    return READER_BASE_PATH
  }
  return raw
})

/** submit 校验密钥并换取会话。 */
async function submit(): Promise<void> {
  const value = key.value.trim()
  if (!value) {
    errorMessage.value = '请输入访问密钥'
    return
  }
  submitting.value = true
  errorMessage.value = ''
  try {
    await loginReaderSession(value)
    await router.replace(redirectTarget.value)
  } catch (error) {
    errorMessage.value = getErrorMessage(error)
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="reader-login" data-testid="reader-login">
    <div class="reader-login__aurora" aria-hidden="true" />

    <header class="reader-login__header">
      <span class="reader-login__mark" aria-hidden="true">D</span>
      <span class="reader-login__brand">
        <strong>DEEPBBS</strong>
        <small>READER ACCESS</small>
      </span>
      <span class="reader-login__badge">PRIVATE</span>
    </header>

    <main class="reader-login__main">
      <section class="login-card" aria-labelledby="login-title">
        <span class="login-card__icon" aria-hidden="true">
          <LockOutlined />
        </span>
        <p class="login-card__eyebrow">AUTHORIZED READERS ONLY</p>
        <h1 id="login-title">阅读端认证</h1>
        <p class="login-card__lead">这是一个私有阅读入口，需要访问密钥才能进入。</p>

        <label class="login-card__label" for="reader-key">访问密钥</label>
        <a-input-password
          id="reader-key"
          v-model:value="key"
          class="login-card__input"
          size="large"
          placeholder="请输入访问密钥"
          autocomplete="current-password"
          :disabled="submitting"
          data-testid="reader-key"
          @press-enter="submit"
        />

        <a-button
          type="primary"
          size="large"
          block
          class="login-card__submit"
          :loading="submitting"
          data-testid="reader-login-submit"
          @click="submit"
        >
          进入阅读端
        </a-button>

        <a-alert
          v-if="errorMessage"
          class="login-card__error"
          type="error"
          show-icon
          :message="errorMessage"
        />

        <p class="login-card__hint">密钥由论坛管理员提供。登录状态仅保存在当前浏览器。</p>
      </section>
    </main>

    <footer class="reader-login__footer">
      <span>DeepBBS · 只读阅读端</span>
      <span>NOINDEX · NO REFERRER</span>
    </footer>
  </div>
</template>

<style scoped>
.reader-login {
  position: relative;
  display: flex;
  min-height: 100vh;
  flex-direction: column;
  overflow: hidden;
  background: var(--db-bg);
}

.reader-login__aurora {
  position: absolute;
  inset: 0;
  pointer-events: none;
  background:
    radial-gradient(520px 320px at 50% 12%, rgba(53, 224, 208, 0.14), transparent 70%),
    radial-gradient(620px 420px at 82% 78%, rgba(124, 92, 255, 0.12), transparent 72%);
}

.reader-login__header,
.reader-login__footer {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  width: min(1180px, calc(100% - 48px));
  margin: 0 auto;
  padding: 28px 0;
}

.reader-login__header {
  align-items: center;
}

.reader-login__mark {
  display: grid;
  width: 32px;
  height: 32px;
  place-items: center;
  border-radius: 10px;
  background: linear-gradient(145deg, #35e0d0, #7c5cff);
  color: #04121a;
  font-size: 16px;
  font-weight: 800;
}

.reader-login__brand {
  display: flex;
  margin-right: auto;
  flex-direction: column;
  gap: 2px;
}

.reader-login__brand strong {
  color: var(--db-text);
  font-size: 15px;
  letter-spacing: 1.8px;
}

.reader-login__brand small {
  color: var(--db-text-faint);
  font-size: 8px;
  letter-spacing: 2.4px;
}

.reader-login__badge {
  padding: 4px 8px;
  border: 1px solid #1e2c47;
  border-radius: 999px;
  color: var(--db-accent);
  font-size: 8px;
  letter-spacing: 2px;
}

.reader-login__main {
  position: relative;
  z-index: 1;
  display: grid;
  flex: 1;
  place-items: center;
  width: 100%;
  padding: 24px;
}

.login-card {
  width: min(420px, 100%);
  padding: 38px 36px 30px;
  border: 1px solid var(--db-border);
  border-radius: var(--db-radius-lg);
  background: rgba(10, 17, 31, 0.92);
  box-shadow: 0 30px 80px rgba(0, 0, 0, 0.35);
  text-align: center;
}

.login-card__icon {
  display: inline-grid;
  width: 46px;
  height: 46px;
  margin-bottom: 16px;
  place-items: center;
  border: 1px solid #1e2c47;
  border-radius: 14px;
  background: var(--db-surface-2);
  color: var(--db-accent);
  font-size: 20px;
}

.login-card__eyebrow {
  margin: 0;
  color: var(--db-accent);
  font-size: 8px;
  font-weight: 700;
  letter-spacing: 2.2px;
}

.login-card h1 {
  margin: 10px 0 0;
  color: var(--db-text);
  font-size: 26px;
  font-weight: 700;
  letter-spacing: 0.4px;
}

.login-card__lead {
  margin: 10px 0 24px;
  color: var(--db-text-muted);
  font-size: 12px;
  line-height: 1.8;
}

.login-card__label {
  display: block;
  margin-bottom: 8px;
  color: var(--db-text-secondary);
  font-size: 11px;
  font-weight: 600;
  text-align: left;
}

.login-card__input {
  margin-bottom: 12px;
  text-align: left;
}

.login-card__submit {
  height: 44px;
  border: 0;
  background: var(--db-accent);
  color: #04121a;
  font-weight: 700;
}

.login-card__error {
  margin-top: 14px;
  text-align: left;
}

.login-card__hint {
  margin: 20px 0 0;
  color: var(--db-text-faint);
  font-size: 10px;
  line-height: 1.7;
}

.reader-login__footer {
  align-items: center;
  border-top: 1px solid var(--db-border);
  padding: 18px 0;
  color: var(--db-text-faint);
  font-size: 9px;
  letter-spacing: 0.8px;
}

@media (max-width: 640px) {
  .reader-login__header,
  .reader-login__footer {
    width: calc(100% - 32px);
  }

  .login-card {
    padding: 30px 22px 24px;
  }

  .reader-login__footer {
    flex-direction: column;
    align-items: flex-start;
    gap: 4px;
  }
}
</style>

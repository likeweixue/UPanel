<template>
  <main class="login">
    <div class="login__topbar">
      <UButton
        variant="ghost"
        icon-only
        :icon="isDark ? 'sun' : 'moon'"
        :aria-label="isDark ? '切换到浅色主题' : '切换到深色主题'"
        @click="toggleTheme"
      />
    </div>

    <section class="login__card" aria-labelledby="login-title">
      <!-- 左侧品牌区 -->
      <div class="login__brand">
        <div class="login__brand-inner">
          <ULogo size="lg" class="login__logo" />
          <p class="login__name">{{ panelName || 'UPanel' }}</p>
          <p class="login__tagline">轻量 · 可控 · 一站掌控你的服务器</p>
          <div class="login__brand-line" aria-hidden="true"></div>
          <p class="login__brand-note">服务器运维管理面板</p>
        </div>
      </div>

      <!-- 右侧登录表单区 -->
      <div class="login__panel">
        <div class="login__heading">
          <h1 id="login-title" class="login__title">验证许可</h1>
          <p class="login__subtitle">请使用管理员账号登录</p>
        </div>

        <div v-if="error" class="alert alert--danger" role="alert">
          <UIcon name="alert" :size="16" class="alert__icon" />
          <div class="alert__body">{{ error }}</div>
        </div>

        <form class="login__form" novalidate @submit.prevent="submit">
          <div class="login__field">
            <UInput
              id="login-username"
              v-model="username"
              :invalid="!!fieldErrors.username"
              autocomplete="username"
              placeholder="用户名"
              aria-label="用户名"
              autofocus
              aria-describedby="login-username-error"
              @keyup.enter="submit"
            />
            <p v-if="fieldErrors.username" id="login-username-error" class="field__error">
              {{ fieldErrors.username }}
            </p>
          </div>

          <div class="login__field">
            <UInput
              id="login-password"
              v-model="password"
              type="password"
              revealable
              :invalid="!!fieldErrors.password"
              autocomplete="current-password"
              placeholder="请输入管理员密码"
              aria-label="密码"
              aria-describedby="login-password-error"
              @keyup.enter="submit"
            />
            <p v-if="fieldErrors.password" id="login-password-error" class="field__error">
              {{ fieldErrors.password }}
            </p>
          </div>

          <UButton
            type="submit"
            variant="primary"
            size="lg"
            block
            :loading="loading"
            icon="lock"
            label="登录"
          />
        </form>
      </div>
    </section>
  </main>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import UButton from '@/components/ui/UButton.vue'
import UIcon from '@/components/ui/UIcon.vue'
import UInput from '@/components/ui/UInput.vue'
import ULogo from '@/components/ui/ULogo.vue'
import { errText, panelApi } from '@/api'
import { useAuth } from '@/composables/useAuth'
import { isDarkTheme, toggleTheme, useTheme } from '@/composables/useTheme'
import { toastSuccess } from '@/composables/useToast'

const route = useRoute()
const router = useRouter()
const { login, clear } = useAuth()
const { themeState } = useTheme()

const username = ref('')
const password = ref('')
const loading = ref(false)
const error = ref('')
const panelName = ref('UPanel')
const fieldErrors = reactive({ username: '', password: '' })

const isDark = computed(() => isDarkTheme(themeState.effective))

onMounted(async () => {
  try {
    const info = await panelApi.info()
    panelName.value = info.name || 'UPanel'
  } catch (e) {
    /* 面板信息不可用时保持默认 */
  }
})

function validate() {
  fieldErrors.username = username.value.trim() ? '' : '请输入用户名'
  fieldErrors.password = password.value ? '' : '请输入密码'
  return !fieldErrors.username && !fieldErrors.password
}

async function submit() {
  if (loading.value) return
  error.value = ''
  if (!validate()) return
  loading.value = true
  try {
    await login(username.value.trim(), password.value)
    toastSuccess('登录成功', '正在进入管理面板')
    const requested = typeof route.query.redirect === 'string' ? route.query.redirect : ''
    const redirect =
      requested.startsWith('/') && !requested.startsWith('//') ? requested : '/dashboard'
    router.replace(redirect)
  } catch (e) {
    error.value = errText(e, '登录失败，请检查用户名和密码')
    clear()
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  padding: 48px 24px;
  background: var(--color-bg);
}

.login__topbar {
  position: absolute;
  top: 12px;
  right: 12px;
}

/* 横版 2:1 卡片：外框方角 */
.login__card {
  display: grid;
  grid-template-columns: 1fr 1fr;
  width: 100%;
  max-width: 960px;
  aspect-ratio: 2 / 1;
  min-height: 400px;
  max-height: 82vh;
  overflow: hidden;
  border: 1px solid var(--color-border);
  border-radius: 0;
  background: var(--color-surface);
  /* 多层阴影，营造卡片浮起感 */
  box-shadow:
    0 2px 6px rgba(15, 23, 42, 0.06),
    0 12px 28px rgba(15, 23, 42, 0.12),
    0 32px 72px rgba(15, 23, 42, 0.16);
}

/* 左侧品牌区：白色背景 */
.login__brand {
  display: flex;
  align-items: center;
  padding: 48px;
  color: var(--color-text);
  background: var(--color-surface);
}

.login__brand-inner {
  width: 100%;
}

.login__logo {
  width: 64px;
  height: 64px;
  font-size: 24px;
  border-radius: 0;
}

.login__name {
  margin-top: 22px;
  font-size: 40px;
  font-weight: 750;
  letter-spacing: -0.02em;
  line-height: 1.1;
}

.login__tagline {
  margin-top: 14px;
  font-size: 15px;
  line-height: 1.6;
  color: var(--color-text-subtle);
}

.login__brand-line {
  width: 44px;
  height: 3px;
  margin: 30px 0 18px;
  background: var(--color-primary);
  border-radius: 0;
}

.login__brand-note {
  font-size: 13px;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
}

/* 右侧表单区 */
.login__panel {
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 48px 56px;
  background: var(--color-surface);
}

.login__heading {
  margin-bottom: 28px;
}

.login__title {
  font-size: 30px;
  font-weight: 650;
  letter-spacing: -0.02em;
}

.login__subtitle {
  margin-top: 8px;
  font-size: 13px;
  color: var(--color-text-subtle);
}

.login__form {
  display: flex;
  flex-direction: column;
  gap: 18px;
  margin-top: 20px;
}

.login__field {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

/* 输入框：方角 + 填充式 */
.login__field :deep(.input),
.login__field :deep(.input-affix .input) {
  height: 50px;
  padding: 0 14px;
  border-color: transparent;
  border-radius: 0;
  background: var(--color-surface-3);
  font-size: var(--text-base);
  transition: background var(--transition), color var(--transition);
}

.login__field :deep(.input::placeholder) {
  color: var(--color-text-subtle);
}

.login__field :deep(.input:hover) {
  border-color: transparent;
  background: var(--color-surface-2);
}

.login__field :deep(.input:focus) {
  border-color: transparent;
  background: var(--color-primary-soft);
  box-shadow: none;
}

.login__field :deep(.input[aria-invalid="true"]) {
  border-color: transparent;
  background: var(--color-danger-soft);
}

.login__field :deep(.input-affix),
.login__panel :deep(.button) {
  border-radius: 0;
}

.login__field :deep(.input-affix .input) {
  padding-right: 46px;
}

.login__field :deep(.input-affix__btn) {
  right: 7px;
}

.login__field :deep(.input:-webkit-autofill) {
  -webkit-box-shadow: 0 0 0 1000px var(--color-surface-3) inset;
  -webkit-text-fill-color: var(--color-text);
}

/* 窄屏退回竖版，避免拥挤 */
@media (max-width: 720px) {
  .login {
    align-items: flex-start;
    padding: 64px 16px 24px;
  }

  .login__card {
    grid-template-columns: 1fr;
    aspect-ratio: auto;
    max-width: 420px;
    max-height: none;
  }

  .login__brand {
    padding: 32px 28px;
  }

  .login__name {
    margin-top: 16px;
    font-size: 32px;
  }

  .login__tagline {
    margin-top: 10px;
    font-size: 14px;
  }

  .login__brand-line {
    margin: 20px 0 12px;
  }

  .login__panel {
    padding: 32px 28px;
  }
}
</style>

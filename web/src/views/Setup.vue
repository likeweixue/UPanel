<template>
  <main class="setup">
    <section class="setup__card" aria-labelledby="setup-title">
      <div class="setup__brand">
        <div class="setup__brand-inner">
          <ULogo size="lg" class="setup__logo" />
          <p class="setup__name">UPanel</p>
          <p class="setup__tagline">轻量 · 可控 · 一站掌控你的服务器</p>
          <div class="setup__brand-line" aria-hidden="true"></div>
          <p class="setup__brand-note">浏览器安装向导</p>
        </div>
      </div>

      <div class="setup__panel">
        <div class="setup__heading">
          <h1 id="setup-title" class="setup__title">{{ heading.title }}</h1>
          <p class="setup__subtitle">{{ heading.subtitle }}</p>
        </div>

        <div v-if="step < 4" class="setup__steps" aria-hidden="true">
          <span
            v-for="(label, i) in stepLabels"
            :key="label"
            class="setup__step"
            :class="{ 'is-active': i === step, 'is-done': i < step }"
          >
            <span class="setup__step-dot">{{ i < step ? '✓' : i + 1 }}</span>
            <span class="setup__step-label">{{ label }}</span>
          </span>
        </div>

        <div v-if="error" class="alert alert--danger" role="alert">
          <UIcon name="alert" :size="16" class="alert__icon" />
          <div class="alert__body">{{ error }}</div>
        </div>

        <div v-if="warnings.length" class="alert alert--warning" role="status">
          <UIcon name="alert" :size="16" class="alert__icon" />
          <div class="alert__body">
            <p v-for="w in warnings" :key="w">{{ w }}</p>
          </div>
        </div>

        <!-- 步骤 0：安装令牌 + 环境自检 -->
        <form v-if="step === 0" class="setup__form" novalidate @submit.prevent="next">
          <UField label="安装令牌" for-id="setup-token" required hint="在服务启动日志或数据目录的 setup-token.txt 中获取">
            <UInput
              id="setup-token"
              v-model="token"
              :invalid="!!errors.token"
              placeholder="请输入一次性安装令牌"
              autocomplete="off"
              autofocus
            />
          </UField>
          <div v-if="status" class="setup__env">
            <p class="setup__env-title">环境自检</p>
            <div class="setup__env-grid">
              <span>系统</span><span class="setup__env-val">{{ status.os }} / {{ status.arch }}</span>
              <span>Docker</span><span class="setup__env-val" :class="{ 'is-bad': !status.docker }">
                {{ status.docker ? '已就绪 ' + (status.docker_version || '') : '未检测到（网站/数据库功能不可用）' }}
              </span>
              <span>systemd</span><span class="setup__env-val">{{ status.systemd ? '可用' : '不可用' }}</span>
              <span>安装目录</span><span class="setup__env-val">{{ status.base_dir }}</span>
              <span>已占用端口</span><span class="setup__env-val">{{ (status.ports_in_use || []).join(', ') || '无' }}</span>
            </div>
          </div>
          <UButton type="submit" variant="primary" size="lg" block :loading="loading" label="下一步" />
        </form>

        <!-- 步骤 1：面板配置 -->
        <form v-else-if="step === 1" class="setup__form" novalidate @submit.prevent="next">
          <div class="setup__row">
            <UField label="面板端口" for-id="setup-port" required :error="errors.port">
              <UInput id="setup-port" v-model="form.port" :invalid="!!errors.port" placeholder="8080" />
            </UField>
            <UField label="管理员用户名" for-id="setup-user" required :error="errors.username">
              <UInput id="setup-user" v-model="form.username" :invalid="!!errors.username" placeholder="admin" />
            </UField>
          </div>
          <UField label="管理员密码" for-id="setup-pw" required :error="errors.password" hint="至少 8 位，需同时包含字母和数字">
            <UInput
              id="setup-pw"
              v-model="form.password"
              type="password"
              revealable
              :invalid="!!errors.password"
              placeholder="请输入管理员密码"
              autocomplete="new-password"
            />
          </UField>
          <UField label="确认密码" for-id="setup-pw2" required :error="errors.password_confirm">
            <UInput
              id="setup-pw2"
              v-model="form.password_confirm"
              type="password"
              revealable
              :invalid="!!errors.password_confirm"
              placeholder="请再次输入密码"
              autocomplete="new-password"
            />
          </UField>
          <UField label="安全入口" for-id="setup-entry" :error="errors.security_entry" hint="可选。设置后需通过 /入口 访问面板">
            <UInput id="setup-entry" v-model="form.security_entry" :invalid="!!errors.security_entry" placeholder="留空表示不启用" />
          </UField>
          <div class="setup__actions">
            <UButton type="button" variant="ghost" label="上一步" @click="back" />
            <UButton type="submit" variant="primary" :loading="loading" label="下一步" />
          </div>
        </form>

        <!-- 步骤 2：网关端口 -->
        <form v-else-if="step === 2" class="setup__form" novalidate @submit.prevent="next">
          <p class="setup__note">网站通过统一网关容器对外提供服务。若 80/443 已被其他面板（如 1Panel、nginx）占用，请改用其他端口。</p>
          <div class="setup__row">
            <UField label="网关 HTTP 端口" for-id="setup-gw-http" required :error="errors.gateway_http">
              <UInput id="setup-gw-http" v-model="form.gateway_http" :invalid="!!errors.gateway_http" placeholder="80" />
            </UField>
            <UField label="网关 HTTPS 端口" for-id="setup-gw-https" required :error="errors.gateway_https">
              <UInput id="setup-gw-https" v-model="form.gateway_https" :invalid="!!errors.gateway_https" placeholder="443" />
            </UField>
          </div>
          <div class="setup__actions">
            <UButton type="button" variant="ghost" label="上一步" @click="back" />
            <UButton type="submit" variant="primary" :loading="loading" label="下一步" />
          </div>
        </form>

        <!-- 步骤 3：确认 -->
        <div v-else-if="step === 3" class="setup__form">
          <div class="setup__summary">
            <p><span>安装目录</span><strong>{{ status?.base_dir || '-' }}</strong></p>
            <p><span>面板端口</span><strong>{{ form.port }}</strong></p>
            <p><span>管理员</span><strong>{{ form.username }}</strong></p>
            <p><span>安全入口</span><strong>{{ form.security_entry ? '/' + form.security_entry : '未启用' }}</strong></p>
            <p><span>网关端口</span><strong>{{ form.gateway_http }} / {{ form.gateway_https }}</strong></p>
          </div>
          <p class="setup__note">确认后将写入配置并启动面板服务，向导会自动关闭。</p>
          <div class="setup__actions">
            <UButton type="button" variant="ghost" label="上一步" @click="back" />
            <UButton type="button" variant="primary" :loading="loading" label="开始安装" @click="install" />
          </div>
        </div>

        <!-- 完成 -->
        <div v-else class="setup__form setup__done">
          <div class="setup__done-icon" aria-hidden="true">✓</div>
          <p class="setup__done-title">安装完成</p>
          <p class="setup__done-desc">面板服务正在启动，稍后将自动跳转到登录页。</p>
          <UButton variant="primary" size="lg" block label="立即访问面板" @click="goPanel" />
        </div>
      </div>
    </section>
  </main>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { setupApi, errText } from '@/api'
import UButton from '@/components/ui/UButton.vue'
import UField from '@/components/ui/UField.vue'
import UInput from '@/components/ui/UInput.vue'
import UIcon from '@/components/ui/UIcon.vue'
import ULogo from '@/components/ui/ULogo.vue'

const stepLabels = ['验证', '面板', '网关', '确认']
const step = ref(0)
const loading = ref(false)
const error = ref('')
const warnings = ref([])
const errors = ref({})
const status = ref(null)
const token = ref('')
const result = ref(null)

const form = reactive({
  port: '8080',
  username: 'admin',
  password: '',
  password_confirm: '',
  security_entry: '',
  gateway_http: '80',
  gateway_https: '443',
})

const heading = computed(() => {
  const map = [
    { title: '安装 UPanel', subtitle: '验证安装令牌并确认服务器环境' },
    { title: '面板配置', subtitle: '设置访问端口与管理员账号' },
    { title: '网站网关', subtitle: '设置网站对外服务端口' },
    { title: '确认安装', subtitle: '核对以下配置后即可完成安装' },
    { title: '安装完成', subtitle: '面板已就绪' },
  ]
  return map[step.value]
})

function payload() {
  return { token: token.value, ...form }
}

onMounted(async () => {
  try {
    status.value = await setupApi.status()
    const d = status.value.defaults || {}
    if (d.port) form.port = d.port
    if (d.username) form.username = d.username
    if (d.gateway_http) form.gateway_http = d.gateway_http
    if (d.gateway_https) form.gateway_https = d.gateway_https
  } catch (e) {
    error.value = errText(e, '无法获取安装状态')
  }
})

function back() {
  error.value = ''
  warnings.value = []
  errors.value = {}
  step.value--
}

async function next() {
  error.value = ''
  warnings.value = []
  errors.value = {}
  loading.value = true
  try {
    const res = await setupApi.check(payload())
    errors.value = res.errors || {}
    warnings.value = res.warnings || []
    if (!res.ok) return
    step.value++
  } catch (e) {
    error.value = errText(e, '校验失败')
  } finally {
    loading.value = false
  }
}

async function install() {
  error.value = ''
  loading.value = true
  try {
    result.value = await setupApi.install(payload())
    step.value = 4
    setTimeout(goPanel, 5000)
  } catch (e) {
    error.value = errText(e, '安装失败')
  } finally {
    loading.value = false
  }
}

function goPanel() {
  const port = result.value?.port || form.port
  const entry = result.value?.entry || (form.security_entry ? '/' + form.security_entry : '')
  window.location.href = `${window.location.protocol}//${window.location.hostname}:${port}${entry}/`
}
</script>

<style scoped>
.setup {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  padding: 24px;
  background: var(--color-bg);
  font-family: var(--font-sans);
}

.setup__card {
  display: grid;
  grid-template-columns: 0.85fr 1.15fr;
  width: 100%;
  max-width: 1000px;
  min-height: 560px;
  max-height: 90vh;
  overflow: hidden;
  border: 1px solid var(--color-border);
  border-radius: 0;
  background: var(--color-surface);
  box-shadow:
    0 2px 6px rgba(15, 23, 42, 0.06),
    0 12px 28px rgba(15, 23, 42, 0.12),
    0 32px 72px rgba(15, 23, 42, 0.16);
}

.setup__brand {
  display: flex;
  align-items: center;
  padding: 48px;
  color: var(--color-text);
  background: var(--color-surface);
}

.setup__brand-inner { width: 100%; }
.setup__logo { width: 64px; height: 64px; font-size: 24px; border-radius: 0; }
.setup__name { margin-top: 22px; font-size: 40px; font-weight: 750; letter-spacing: -0.02em; line-height: 1.1; }
.setup__tagline { margin-top: 14px; font-size: 15px; line-height: 1.6; color: var(--color-text-subtle); }
.setup__brand-line { width: 44px; height: 3px; margin: 30px 0 18px; background: var(--color-primary); }
.setup__brand-note { font-size: 13px; letter-spacing: 0.08em; color: var(--color-text-muted); }

.setup__panel {
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 40px 48px;
  overflow-y: auto;
  background: var(--color-surface);
}

.setup__heading { margin-bottom: 20px; }
.setup__title { font-size: 28px; font-weight: 650; letter-spacing: -0.02em; }
.setup__subtitle { margin-top: 8px; font-size: 13px; color: var(--color-text-subtle); }

.setup__steps { display: flex; gap: 4px; margin-bottom: 24px; }
.setup__step { display: flex; align-items: center; gap: 6px; flex: 1; color: var(--color-text-subtle); font-size: 12px; }
.setup__step-dot {
  display: inline-flex; align-items: center; justify-content: center;
  width: 22px; height: 22px; border: 1px solid var(--color-border-strong);
  background: var(--color-surface-2); font-size: 11px; flex-shrink: 0;
}
.setup__step.is-active { color: var(--color-primary); }
.setup__step.is-active .setup__step-dot { border-color: var(--color-primary); background: var(--color-primary-soft); }
.setup__step.is-done { color: var(--color-success); }
.setup__step.is-done .setup__step-dot { border-color: var(--color-success); background: var(--color-success-soft); }
.setup__step-label { white-space: nowrap; }

.setup__form { display: flex; flex-direction: column; gap: 16px; margin-top: 8px; }
.setup__row { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; }
.setup__actions { display: flex; justify-content: flex-end; gap: 10px; margin-top: 4px; }

.setup__env { border: 1px solid var(--color-border); background: var(--color-surface-2); padding: 14px 16px; }
.setup__env-title { font-size: 12px; font-weight: 600; margin-bottom: 10px; color: var(--color-text-muted); }
.setup__env-grid { display: grid; grid-template-columns: 96px 1fr; gap: 6px 10px; font-size: 12px; color: var(--color-text-subtle); }
.setup__env-val { color: var(--color-text); word-break: break-all; }
.setup__env-val.is-bad { color: var(--color-warning); }

.setup__note { font-size: 12px; line-height: 1.6; color: var(--color-text-subtle); }
.setup__summary { border: 1px solid var(--color-border); background: var(--color-surface-2); padding: 6px 16px; }
.setup__summary p { display: flex; justify-content: space-between; gap: 16px; padding: 9px 0; border-bottom: 1px solid var(--color-border); font-size: 13px; }
.setup__summary p:last-child { border-bottom: none; }
.setup__summary span { color: var(--color-text-subtle); }
.setup__summary strong { font-weight: 600; word-break: break-all; }

.setup__done { align-items: center; text-align: center; padding: 24px 0; }
.setup__done-icon {
  display: flex; align-items: center; justify-content: center;
  width: 56px; height: 56px; border-radius: 50%;
  background: var(--color-success-soft); color: var(--color-success); font-size: 26px;
}
.setup__done-title { font-size: 20px; font-weight: 600; margin-top: 16px; }
.setup__done-desc { font-size: 13px; color: var(--color-text-subtle); margin-bottom: 8px; }

.alert { margin-bottom: 16px; }
.alert__body p + p { margin-top: 4px; }

@media (max-width: 860px) {
  .setup__card { grid-template-columns: 1fr; max-height: none; }
  .setup__brand { padding: 28px; }
  .setup__name { font-size: 30px; }
  .setup__brand-line { margin: 16px 0 10px; }
  .setup__panel { padding: 28px; }
  .setup__row { grid-template-columns: 1fr; }
}
</style>

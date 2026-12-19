<template>
  <div class="page">
    <div class="page-shell">
      <Teleport defer to="#app-page-header">
        <header class="page__header">
          <div>
            <div class="page__title-row">
              <h1 class="page__title">运行环境</h1>
              <span class="badge badge--primary">{{ installed.length }}</span>
            </div>
          </div>
          <div class="page__actions">
            <UButton icon="refresh" label="刷新" :loading="loading" @click="loadAll" />
          </div>
        </header>
      </Teleport>
      <Teleport defer to="#app-page-subtitle">安装 PHP / Go / Java / Node.js / Python 等运行环境，自选版本与镜像源</Teleport>

      <div v-if="error" class="alert alert--danger" role="alert">
        <UIcon name="alert" :size="16" class="alert__icon" />
        <div class="alert__body">{{ error }}</div>
      </div>

      <div v-if="loading && catalog.length === 0" class="loading-block"><span class="spinner" /> 正在加载运行环境目录…</div>

      <div v-else class="stack">
        <!-- 运行环境类型标签：点击直接打开安装抽屉 -->
        <section class="env-section">
          <div class="theme-tabs env-tabs">
            <button
              v-for="def in catalog"
              :key="def.type"
              type="button"
              class="theme-tab"
              :class="{ active: activeEnv === def.type }"
              @click="selectEnv(def)"
            >
              {{ def.name }}
            </button>
          </div>
        </section>

        <!-- 已安装环境 -->
        <section class="env-section">
          <div class="split" style="align-items: baseline">
            <h2 class="section-title">已安装</h2>
            <span class="subtle" style="font-size: 12px">PHP 环境可在「网站 → 创建/编辑」中直接选用</span>
          </div>
          <div v-if="installed.length === 0" class="table-wrap">
            <UEmpty icon="code" title="还没有安装运行环境" description="安装后，新建 PHP 站点即可选用带自定义扩展的环境。" />
          </div>
          <div v-else class="table-wrap">
            <table class="table">
              <thead>
                <tr>
                  <th scope="col">环境</th>
                  <th scope="col">版本</th>
                  <th scope="col">镜像源</th>
                  <th scope="col">镜像</th>
                  <th scope="col">扩展</th>
                  <th scope="col">状态</th>
                  <th scope="col">操作</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="env in installed" :key="env.name">
                  <td>
                    <div class="row" style="gap: 8px">
                      <UIcon :name="envIcon(env.type)" :size="16" />
                      <span class="table__primary">{{ envTypeName(env.type) }}</span>
                    </div>
                  </td>
                  <td class="mono">{{ env.version }}</td>
                  <td>{{ env.source || '官方' }}</td>
                  <td class="mono" style="font-size: 11px; max-width: 240px; overflow: hidden; text-overflow: ellipsis">{{ env.image }}</td>
                  <td>
                    <div class="row" style="gap: 4px; flex-wrap: wrap">
                      <span v-for="ext in (env.extensions || [])" :key="ext" class="badge badge--soft">{{ ext }}</span>
                      <span v-if="!env.extensions || env.extensions.length === 0" class="subtle">默认</span>
                    </div>
                  </td>
                  <td>
                    <span class="badge" :class="env.status === 'running' ? 'badge--success' : 'badge--danger'">
                      {{ env.status === 'running' ? '可用' : env.status === 'missing' ? '镜像缺失' : env.status }}
                    </span>
                  </td>
                  <td>
                    <UButton variant="ghost" size="sm" icon="trash" :disabled="removing === env.name" @click="removeEnv(env)">
                      卸载
                    </UButton>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
      </div>
    </div>

    <!-- 安装向导：右侧抽屉 -->
    <UDrawer
      v-model="installOpen"
      :title="`安装 ${currentDef?.name || ''} 运行环境`"
      description="选择版本、镜像源与扩展，确认后会拉取镜像并在后台完成安装"
      size="lg"
    >
      <div class="wizard">
        <div class="theme-tabs wizard__steps">
          <span
            v-for="(s, i) in steps"
            :key="s"
            class="theme-tab wizard__step"
            :class="{ active: i === step, 'is-active': i === step, 'is-done': i < step }"
          >
            <span class="wizard__step-num">{{ i < step ? '✓' : i + 1 }}</span>
            {{ s }}
          </span>
        </div>

        <!-- 步骤 1：版本 -->
        <div v-if="step === 0" class="wizard__body">
          <UField label="大版本" :hint="currentDef?.majorHint || '选择主版本号'">
            <div class="chip-grid">
              <button
                v-for="m in (currentDef?.majors || [])"
                :key="m"
                type="button"
                class="chip"
                :class="{ 'is-selected': form.major === m }"
                @click="selectMajor(m)"
              >
                {{ currentDef?.name }} {{ m }}
              </button>
            </div>
          </UField>
          <UField label="小版本" :hint="currentDef?.versionHint || '选择具体版本，镜像将使用该版本构建'">
            <UDropdownSelect
              v-model="form.version"
              :options="versionOptions"
              placeholder="请选择具体版本"
              aria-label="小版本"
            />
          </UField>
        </div>

        <!-- 步骤 2：镜像源 -->
        <div v-if="step === 1" class="wizard__body">
          <UField label="镜像源" hint="从哪个仓库拉取基础镜像；网络不通时换用国内镜像">
            <UDropdownSelect
              v-model="form.sourceId"
              :options="sourceOptions"
              placeholder="请选择镜像源"
              aria-label="镜像源"
            />
          </UField>
          <UField v-if="form.sourceId === 'custom'" label="自定义镜像前缀" hint="例如 docker.m.daocloud.io/library，不要带镜像名">
            <UInput id="env-custom-prefix" v-model="form.customPrefix" placeholder="registry.example.com/library" />
          </UField>
          <div class="alert alert--info">
            <UIcon name="info" :size="16" class="alert__icon" />
            <div class="alert__body">基础镜像：<span class="mono">{{ baseImagePreview }}</span></div>
          </div>
        </div>

        <!-- 步骤 3：扩展（仅 PHP） -->
        <div v-if="step === 2" class="wizard__body">
          <template v-if="currentDef?.type === 'php'">
            <UField label="PHP 扩展" hint="勾选需要编译进镜像的扩展，默认扩展已预选">
              <div class="ext-list">
                <label v-for="ext in (currentDef?.extensions || [])" :key="ext.id" class="ext-item">
                  <input type="checkbox" :checked="form.extensions.includes(ext.id)" @change="toggleExt(ext.id, $event)" />
                  <span class="ext-item__body">
                    <span class="ext-item__name">{{ ext.name }} <span class="badge badge--soft">{{ ext.category === 'pecl' ? 'PECL' : '内置' }}</span></span>
                    <span class="subtle" style="font-size: 11px">{{ ext.desc }}</span>
                  </span>
                </label>
              </div>
            </UField>
          </template>
          <div v-else class="alert alert--info">
            <UIcon name="info" :size="16" class="alert__icon" />
            <div class="alert__body">{{ currentDef?.name }} 运行环境无需安装扩展，直接拉取对应版本镜像即可。</div>
          </div>
        </div>

        <!-- 步骤 4：确认 -->
        <div v-if="step === 3" class="wizard__body">
          <div class="confirm-list">
            <div class="confirm-row"><span>环境</span><strong>{{ currentDef?.name }}</strong></div>
            <div class="confirm-row"><span>版本</span><strong class="mono">{{ form.version }}</strong></div>
            <div class="confirm-row"><span>镜像源</span><strong>{{ sourceLabel }}</strong></div>
            <div class="confirm-row"><span>基础镜像</span><strong class="mono">{{ baseImagePreview }}</strong></div>
            <div v-if="currentDef?.type === 'php'" class="confirm-row">
              <span>扩展（{{ form.extensions.length }}）</span>
              <strong class="mono">{{ form.extensions.length ? form.extensions.join(', ') : '仅默认' }}</strong>
            </div>
          </div>
          <div v-if="taskMessage" class="alert" :class="taskStatus === 'failed' ? 'alert--danger' : 'alert--info'">
            <UIcon :name="taskStatus === 'failed' ? 'alert' : 'info'" :size="16" class="alert__icon" />
            <div class="alert__body">{{ taskMessage }}</div>
          </div>
        </div>

      </div>
      <template #footer>
        <div class="wizard__footer">
          <UButton
            variant="secondary"
            :label="installing ? '后台继续' : (step === 0 ? '取消' : '上一步')"
            @click="installing || step === 0 ? closeInstall() : step--"
          />
          <UButton
            v-if="step < 3"
            variant="primary"
            label="下一步"
            :disabled="!canNext"
            @click="step++"
          />
          <UButton
            v-else
            variant="primary"
            label="开始安装"
            icon="check"
            :loading="installing"
            :disabled="installing || taskStatus === 'failed'"
            @click="submitInstall"
          />
        </div>
      </template>
    </UDrawer>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { environmentApi, errText } from '@/api'
import { toastSuccess } from '@/composables/useToast'
import UButton from '@/components/ui/UButton.vue'
import UField from '@/components/ui/UField.vue'
import UInput from '@/components/ui/UInput.vue'
import UIcon from '@/components/ui/UIcon.vue'
import UEmpty from '@/components/ui/UEmpty.vue'
import UDrawer from '@/components/ui/UDrawer.vue'
import UDropdownSelect from '@/components/ui/UDropdownSelect.vue'

const catalog = ref([])
const installed = ref([])
const activeEnv = ref('')
const loading = ref(false)
const error = ref('')

const installOpen = ref(false)
const currentDef = ref(null)
const step = ref(0)
const steps = ['版本', '镜像源', '扩展', '确认']
const form = reactive({ major: '', version: '', sourceId: 'official', customPrefix: '', extensions: [] })
const installing = ref(false)
// 安装过程中允许关闭抽屉转后台：停止本地轮询，但不中断服务端任务
let pollToken = 0
let pollCancelled = false
const taskStatus = ref('')
const taskMessage = ref('')
const removing = ref('')

async function loadAll() {
  loading.value = true
  error.value = ''
  try {
    const [cat, ins] = await Promise.all([environmentApi.catalog(), environmentApi.installed()])
    catalog.value = cat.data || []
    if (!activeEnv.value && catalog.value.length) activeEnv.value = catalog.value[0].type
    installed.value = ins.data || []
  } catch (e) {
    error.value = errText(e, '加载运行环境失败')
  } finally {
    loading.value = false
  }
}

onMounted(loadAll)

function envTypeName(type) {
  return catalog.value.find((d) => d.type === type)?.name || String(type || '').toUpperCase()
}

function envIcon(type) {
  return catalog.value.find((d) => d.type === type)?.icon || 'box'
}

function selectEnv(def) {
  activeEnv.value = def.type
  openInstall(def)
}

function openInstall(def) {
  pollToken++
  pollCancelled = false
  currentDef.value = def
  step.value = 0
  taskStatus.value = ''
  taskMessage.value = ''
  form.sourceId = 'official'
  form.customPrefix = ''
  form.extensions = (def.extensions || []).filter((e) => e.default).map((e) => e.id)
  form.major = ''
  form.version = ''
  if (def.majors && def.majors.length) selectMajor(def.majors[0])
  installOpen.value = true
}

function closeInstall() {
  if (installing.value) {
    pollCancelled = true
    toastSuccess('已在后台继续', '安装任务不会中断，稍后刷新「已安装」列表即可查看结果')
  }
  installOpen.value = false
}

function selectMajor(m) {
  form.major = m
  const first = (currentDef.value?.versions || []).find((v) => v.major === m)
  form.version = first ? first.version : ''
}

const versionOptions = computed(() =>
  (currentDef.value?.versions || [])
    .filter((v) => !form.major || v.major === form.major)
    .map((v) => ({ value: v.version, label: v.label }))
)

const sourceOptions = computed(() =>
  (currentDef.value?.sources || []).map((s) => ({ value: s.id, label: s.name }))
)

const sourceLabel = computed(() => {
  const s = (currentDef.value?.sources || []).find((x) => x.id === form.sourceId)
  if (!s) return form.sourceId
  if (s.id === 'custom') return form.customPrefix || '自定义'
  return s.name
})

const baseImagePreview = computed(() => {
  const def = currentDef.value
  if (!def || !form.version) return '—'
  const src = (def.sources || []).find((x) => x.id === form.sourceId)
  let prefix = src ? src.prefix : ''
  if (src && src.id === 'custom') prefix = (form.customPrefix || '').replace(/\/$/, '')
  const repo = def.imageRepo || (def.type === 'go' ? 'golang' : 'php')
  const tag = `${form.version}${def.tagSuffix || ''}`
  return prefix ? `${prefix}/${repo}:${tag}` : `${repo}:${tag}`
})

const canNext = computed(() => {
  if (step.value === 0) return !!form.version
  if (step.value === 1) return form.sourceId !== 'custom' || !!form.customPrefix.trim()
  return true
})

function toggleExt(id, event) {
  const checked = event.target.checked
  if (checked && !form.extensions.includes(id)) form.extensions.push(id)
  if (!checked) form.extensions = form.extensions.filter((x) => x !== id)
}

async function submitInstall() {
  installing.value = true
  taskStatus.value = 'running'
  taskMessage.value = '正在启动安装任务…'
  try {
    const res = await environmentApi.install({
      type: currentDef.value.type,
      version: form.version,
      sourceId: form.sourceId,
      customPrefix: form.customPrefix,
      extensions: currentDef.value.type === 'php' ? form.extensions : [],
    })
    const taskId = res.data && res.data.taskId
    if (!taskId) throw new Error('未获取到安装任务')
    await pollTask(taskId)
  } catch (e) {
    taskStatus.value = 'failed'
    taskMessage.value = errText(e, '安装失败')
  } finally {
    installing.value = false
  }
}

function pollTask(taskId) {
  return new Promise((resolve, reject) => {
    const token = pollToken
    let tries = 0
    let failures = 0
    const startedAt = Date.now()
    const tick = async () => {
      if (pollCancelled || token !== pollToken) return resolve()
      try {
        const res = await environmentApi.installStatus(taskId)
        failures = 0
        const task = res.data || {}
        taskStatus.value = task.status || 'running'
        taskMessage.value = task.message || ''
        if (task.status === 'success') {
          toastSuccess('安装成功', `${currentDef.value.name} ${form.version} 已就绪`)
          installOpen.value = false
          await loadAll()
          return resolve()
        }
        if (task.status === 'failed') {
          return reject(new Error(task.message || '安装失败'))
        }
        // 长时间 running 时给出可操作的提示，避免用户只看到一直转圈
        const waited = Math.floor((Date.now() - startedAt) / 60000)
        if (waited >= 1) {
          taskMessage.value = `已等待约 ${waited} 分钟，镜像拉取中；若迟迟没有进展，请检查 Docker 是否运行、镜像源是否可用`
        }
      } catch (e) {
        const code = e?.response?.status
        // 任务不存在、Docker 不可用、认证失效属于确定性失败，立即结束而非无限重试
        if (code === 404 || code === 503 || code === 401) {
          return reject(new Error(errText(e, '安装任务已失效，请重试')))
        }
        if (++failures > 10) {
          return reject(new Error(errText(e, '无法查询安装进度，请检查面板与 Docker 状态')))
        }
      }
      if (++tries > 600) {
        return reject(new Error('安装超时，请检查 Docker 状态与镜像源后重试'))
      }
      setTimeout(tick, 1500)
    }
    tick()
  })
}

async function removeEnv(env) {
  if (!window.confirm(`确认卸载 ${env.type.toUpperCase()} ${env.version} 运行环境？\n已用它创建的网站容器不会受影响，但后续重建站点需要该镜像。`)) return
  removing.value = env.name
  try {
    await environmentApi.remove(env.name)
    toastSuccess('已卸载', `${env.type.toUpperCase()} ${env.version}`)
    await loadAll()
  } catch (e) {
    error.value = errText(e, '卸载失败')
  } finally {
    removing.value = ''
  }
}
</script>

<style scoped>
.env-section { margin-bottom: 4px; }
.section-title { font-size: 15px; font-weight: 600; margin: 0 0 12px; }
.env-tabs { margin-bottom: 16px; }
.badge--soft { background: var(--color-surface-2, rgba(127,127,127,.08)); }

.wizard { display: flex; flex-direction: column; gap: 18px; }
.wizard__step {
  flex: 1 1 0; display: inline-flex; align-items: center; justify-content: center; gap: 6px;
  font-size: 13px; color: var(--color-text-subtle);
  padding: 9px 8px; white-space: nowrap;
}
.wizard__step.active { color: var(--color-text); font-weight: 650; }
.wizard__step-num {
  display: inline-flex; align-items: center; justify-content: center;
  width: 20px; height: 20px; border-radius: 50%;
  background: rgba(127, 127, 127, .14); color: var(--color-text-subtle); font-size: 11px;
}
.wizard__step.is-active .wizard__step-num { background: var(--color-primary, #2563eb); color: #fff; }
.wizard__step.is-done .wizard__step-num { background: var(--color-success, #16a34a); color: #fff; }
.wizard__body { display: flex; flex-direction: column; gap: 16px; min-height: 180px; }
.wizard__footer { display: flex; justify-content: space-between; gap: 10px; width: 100%; }

.chip-grid { display: flex; gap: 8px; flex-wrap: wrap; }
.chip {
  border: 1px solid var(--color-border); background: var(--color-surface);
  border-radius: 8px; padding: 8px 14px; cursor: pointer; font-size: 13px;
  color: var(--color-text);
}
.chip:hover { border-color: var(--color-primary, #2563eb); }
.chip.is-selected { border-color: var(--color-primary, #2563eb); background: var(--color-primary-soft, rgba(59,130,246,.1)); color: var(--color-primary, #2563eb); font-weight: 600; }

.ext-list { display: grid; grid-template-columns: repeat(2, 1fr); gap: 8px; max-height: 280px; overflow-y: auto; }
.ext-item {
  display: flex; gap: 8px; align-items: flex-start; padding: 8px 10px;
  border: 1px solid var(--color-border); border-radius: 8px; cursor: pointer;
}
.ext-item:hover { border-color: var(--color-primary, #2563eb); }
.ext-item__body { display: flex; flex-direction: column; gap: 2px; }
.ext-item__name { font-size: 13px; font-weight: 500; }

.confirm-list { display: flex; flex-direction: column; gap: 0; border: 1px solid var(--color-border); border-radius: 8px; overflow: hidden; }
.confirm-row { display: flex; justify-content: space-between; gap: 16px; padding: 10px 14px; font-size: 13px; border-bottom: 1px solid var(--color-border); }
.confirm-row:last-child { border-bottom: none; }
.confirm-row > span { color: var(--color-text-subtle); }
.confirm-row > strong { text-align: right; word-break: break-all; }
</style>

<script setup lang="ts">
import { computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useWorkbench } from './stores/workbench'

const store = useWorkbench()
const route = useRoute()
const router = useRouter()
const nav = [
  { key: 'product', label: '产品', caption: '工程与产品范围' },
  { key: 'goal', label: '目标', caption: '结果与阻断' },
  { key: 'work', label: '执行', caption: 'Work · Agent' },
  { key: 'attention', label: '待我处理', caption: '真实授权事项' },
  { key: 'evidence', label: '证据', caption: '验证与交付' },
  { key: 'resources', label: '运行资源', caption: '进程与预算' },
]
const titles: Record<string, string> = {
  product: '产品与工程',
  goal: '当前工程目标',
  work: '执行与进展',
  attention: '人工关注事项',
  evidence: '证据与交付',
  resources: '运行资源',
}
const currentTab = computed(() => typeof route.name === 'string' ? route.name : 'goal')
const title = computed(() => titles[currentTab.value] ?? '当前工程目标')
const s = computed(() => store.snapshot)
const isReady = computed(() => store.connected)
const goal = computed(() => s.value?.goal)
const work = computed(() => s.value?.work)
const attention = computed(() => s.value?.attention)
const budget = computed(() => s.value?.budget)
const isAttention = computed(() => store.attentionRequired)

function labelState(state: string | undefined): string {
  if (!state) return '未提供状态'
  return state
}
function humanTime(value: string | undefined): string {
  if (!value) return '未观测'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? '时间未知' : date.toLocaleString('zh-CN')
}
function onFocusWork(event: Event) {
  const target = event.target as HTMLSelectElement
  void store.focusWork(target.value)
}
function formatMemory(bytes: number): string {
  return bytes >= 1024 * 1024 ? (bytes / (1024 * 1024)).toFixed(1) + ' MiB'
    : (bytes / 1024).toFixed(1) + ' KiB'
}
function stateType(state: string | undefined): 'success' | 'danger' | 'warning' | 'info' {
  if (!state) return 'info'
  if (/UNCERTAIN|ERROR|FAILED|CONFLICT|BLOCKED|RETAINED/.test(state)) return 'danger'
  if (/PENDING|QUEUED|UNKNOWN|WAIT|REVIEW/.test(state)) return 'warning'
  if (/READY|ALLOWED|SUCCEEDED|ACCEPTED|RUNNING/.test(state)) return 'success'
  return 'info'
}

let poll: ReturnType<typeof setInterval> | undefined
onMounted(async () => {
  await store.refresh()
  // One WebView, one bounded poll. The Runtime remains the sole source of truth;
  // no client-side unbounded events, logs, execution or acceptance state.
  poll = setInterval(() => {
    if (s.value?.workspace && !store.busy) void store.refresh()
  }, 5000)
})
onUnmounted(() => {
  if (poll !== undefined) clearInterval(poll)
})
</script>

<template>
  <div class="shell">
    <aside class="sidebar">
      <div class="brand">
        <div class="brand-symbol">H</div>
        <div class="brand-copy"><strong>HyAgent</strong><span>智能工程工作台</span></div>
      </div>
      <div class="side-section-heading">ENGINEERING</div>
      <nav class="side-nav" aria-label="工作台导航">
        <button v-for="item in nav" :key="item.key"
          class="side-link" :class="{ active: currentTab === item.key }"
          type="button" @click="router.push('/' + item.key)">
          <span class="side-dot"></span>
          <span class="nav-copy"><strong>{{ item.label }}</strong><small>{{ item.caption }}</small></span>
          <span v-if="item.key === 'attention' && isAttention" class="attention-pip" aria-label="有待决策事项"></span>
        </button>
      </nav>
      <div class="sidebar-footer">
        <span class="connection-dot" :class="{ connected: isReady }"></span>
        <div><strong>{{ isReady ? 'Runtime 已连接' : 'Runtime 未连接' }}</strong>
          <span>本地运行 · 不托管代码</span></div>
      </div>
    </aside>

    <div class="workspace">
      <header class="topbar">
        <div class="crumb">工作台 <span>/</span> <strong>{{ title }}</strong></div>
        <div class="top-actions">
          <span class="observed">最后观测：{{ humanTime(s?.observedAt) }}</span>
          <el-button :loading="store.busy" plain @click="store.refresh">刷新事实</el-button>
          <el-button type="primary" :loading="store.busy" @click="store.choose">选择工作区</el-button>
        </div>
      </header>

      <main class="content">
        <section class="page-intro">
          <div class="eyebrow">WORKSPACE / LIVE FACTS</div>
          <div class="page-intro-row">
            <div>
              <h1>{{ title }}</h1>
              <p>把真正的工程目标、执行状态和需要处理的决策放在同一个地方。</p>
            </div>
            <el-tag :type="isReady ? 'success' : 'warning'" effect="plain" size="large">
              {{ isReady ? '实时事实已连接' : '事实源未连接' }}
            </el-tag>
          </div>
        </section>

        <section class="workspace-banner">
          <div class="workspace-icon">⌘</div>
          <div class="workspace-banner-body">
            <div class="mini-label">当前工作区</div>
            <strong class="workspace-path">{{ s?.workspace || '未选择本地工作区' }}</strong>
            <span>工作区身份 {{ s?.workspaceId || '尚未确认' }}</span>
          </div>
          <el-button v-if="s?.workspace && !isReady" type="primary" :loading="store.busy"
            @click="store.startRuntime">连接 / 启动本地 Runtime</el-button>
        </section>

        <section v-if="store.lastError || !isReady" class="connection-note" role="status">
          <div class="note-icon">!</div>
          <div>
            <strong>{{ store.lastError ? '客户端连接异常' : '等待真实 Runtime 事实' }}</strong>
            <p>{{ store.lastError || s?.detail || '选择工作区后读取 Runtime 当前状态。' }}</p>
            <p class="note-sub">离线时不展示缓存的成功状态，不启动模拟 Agent，也不会改写事实。</p>
          </div>
        </section>

        <template v-if="isReady">
          <div class="stats-row">
            <div class="stat-card"><span>Goal Guard</span>
              <div><strong>{{ labelState(goal?.state) }}</strong><el-tag :type="stateType(goal?.state)" size="small">当前</el-tag></div>
              <small>修订 {{ goal?.revision ?? '—' }}</small>
            </div>
            <div class="stat-card"><span>执行结果</span>
              <div><strong>{{ work?.present ? labelState(work?.resultState || work?.state) : '未聚焦 Work' }}</strong></div>
              <small>来自当前工作区事实</small>
            </div>
            <div class="stat-card"><span>人工关注</span>
              <div><strong>{{ isAttention ? '需人工授权' : '无授权请求' }}</strong></div>
              <small>{{ attention?.blockers?.length ?? 0 }} 个当前阻断</small>
            </div>
            <div class="stat-card"><span>受管进程</span>
              <div><strong>{{ budget?.running ?? 0 }} <small>/ {{ budget?.limit ?? '—' }}</small></strong></div>
              <small>{{ budget?.queued ?? 0 }} 个队列中</small>
            </div>
          </div>

          <section v-if="currentTab === 'goal'" class="panel">
            <div class="panel-heading"><h2>当前目标契约</h2><span>GOAL / ACCEPTED FACT</span></div>
            <div v-if="goal?.id" class="goal-identity">
              <div class="mini-label">目标标识</div><strong>{{ goal.id }}</strong>
              <p>{{ goal.outcome || '当前事实未提供预期结果描述' }}</p>
              <div class="detail-grid">
                <div><span>守护状态</span><el-tag :type="stateType(goal.state)">{{ labelState(goal.state) }}</el-tag></div>
                <div><span>目标修订</span><strong>{{ goal.revision }}</strong></div>
                <div><span>阻断边界</span><strong>{{ goal.boundary || '无当前阻断描述' }}</strong></div>
                <div><span>目标原因</span><strong>{{ goal.why || '未提供原因' }}</strong></div>
              </div>
            </div>
            <el-empty v-else description="Runtime 未返回当前目标，不能据此推断目标完成" />
            <div class="panel-subsection"><h3>允许推进的 Work</h3>
              <div v-if="s?.allowedWork?.length" class="chips">
                <span v-for="id in s.allowedWork" :key="id" class="chip">{{ id }}</span>
              </div>
              <p v-else class="muted">当前未返回可执行的 Work；不自动授权新的操作。</p>
            </div>
          </section>

          <section v-else-if="currentTab === 'work'" class="panel">
            <div class="panel-heading"><h2>当前工作与执行</h2><span>WORK / RESULT</span></div>
            <div class="focus-toolbar">
              <label for="work-focus">聚焦一个已允许的 Work</label>
              <select id="work-focus" class="work-select" :value="work?.id || ''" :disabled="store.busy"
                @change="onFocusWork">
                <option value="">选择 Work</option>
                <option v-if="work?.present && !s?.allowedWork?.includes(work.id)" :value="work.id">{{ work.id }}（当前聚焦）</option>
                <option v-for="id in s?.allowedWork || []" :key="id" :value="id">{{ id }}</option>
              </select>
            </div>
            <template v-if="work?.present">
              <div class="work-title"><strong>{{ work.title || work.id }}</strong>
                <el-tag :type="stateType(work.state)">{{ labelState(work.state) }}</el-tag></div>
              <p class="muted mono">{{ work.id }}</p>
              <div class="detail-grid">
                <div><span>执行状态</span><strong>{{ labelState(work.executionState) }}</strong></div>
                <div><span>结果状态</span><strong>{{ labelState(work.resultState) }}</strong></div>
                <div><span>工作类型</span><strong>{{ labelState(work.workClass) }}</strong></div>
                <div><span>停止原因</span><strong>{{ work.stopReason || '无当前停止原因' }}</strong></div>
              </div>
            </template>
            <el-empty v-else description="状态接口未返回聚焦 Work；并不代表工程中不存在其他 Work" />
          </section>

          <section v-else-if="currentTab === 'attention'" class="panel">
            <div class="panel-heading"><h2>Human Attention</h2><span>ONLY REQUIRED DECISIONS</span></div>
            <div v-if="isAttention" class="attention-header">Goal Guard 明确要求 Human Authority 决策</div>
            <div v-else class="quiet-state">当前未发现明确的 Human Authority 请求；普通阻断、恢复或延期信息不等于需要人工点击“继续”。</div>
            <div v-for="(reason, i) in attention?.reasons || []" :key="'r'+i" class="attention-row">{{ reason }}</div>
            <div v-for="(blocker, i) in attention?.blockers || []" :key="'b'+i" class="attention-row warning">{{ blocker }}</div>
            <div class="panel-subsection"><h3>恢复与延期</h3>
              <p class="muted">{{ attention?.recovery || '没有已报告的恢复状态' }}</p>
              <div class="chips"><span v-for="id in attention?.deferred || []" :key="id" class="chip">{{ id }}</span></div>
            </div>
          </section>

          <section v-else-if="currentTab === 'evidence'" class="panel">
            <div class="panel-heading"><h2>事实关联的证据</h2><span>EVIDENCE / NOT ACCEPTANCE</span></div>
            <h3>当前 Work 产生的证据 ID</h3>
            <div v-if="work?.evidence?.length" class="fact-list"><div v-for="id in work.evidence" :key="id">{{ id }}</div></div>
            <p v-else class="muted">无当前 Work 证据投影，不能推断测试通过。</p>
            <div class="panel-subsection"><h3>目标要求的证据</h3>
              <div v-if="goal?.evidence?.length" class="fact-list">
                <div v-for="id in goal.evidence" :key="id">{{ id }}</div>
              </div><p v-else class="muted">目标尚未提供必需证据目录。</p>
            </div>
            <p class="boundary-note">证据 ID 不等于工程验收结论。当前 IPC 不提供完整交付物明细。</p>
          </section>

          <section v-else-if="currentTab === 'resources'" class="panel">
            <div class="panel-heading"><h2>HyAgent 自有运行资源</h2><span>NOT PROVIDER / NOT EXTERNAL IDE</span></div>
            <div class="detail-grid resource-budget">
              <div><span>运行 / 全局限额</span><strong>{{ budget?.running ?? 0 }} / {{ budget?.limit ?? 0 }}</strong></div>
              <div><span>队列</span><strong>{{ budget?.queued ?? 0 }}</strong></div>
              <div><span>限流事件</span><strong>{{ budget?.throttled ?? 0 }}</strong></div>
              <div><span>拒绝事件</span><strong>{{ budget?.rejected ?? 0 }}</strong></div>
            </div>
            <div v-if="s?.resources?.length" class="resource-list">
              <div class="resource-item" v-for="resource in s.resources" :key="resource.id">
                <div><strong>{{ resource.purpose || resource.id }}</strong><small>{{ resource.id }} · PID {{ resource.pid }}</small></div>
                <div><el-tag :type="stateType(resource.state)">{{ resource.state }}</el-tag></div>
                <div class="resource-metrics"><span>CPU {{ resource.sampled ? resource.cpuMillis + ' ms' : '未采样' }}</span>
                  <span>内存 {{ resource.sampled ? formatMemory(resource.rssBytes) : '未采样' }}</span></div>
              </div>
            </div>
            <el-empty v-else description="当前无已归属 HyAgent 的受管资源" />
            <p class="boundary-note">外部 IDE、编译器和本地模型服务不自动归属 HyAgent；测量值仅来自 Runtime。</p>
          </section>

          <section v-else class="panel">
            <div class="panel-heading"><h2>工程与产品边界</h2><span>PRODUCT / WORKSPACE</span></div>
            <div class="detail-grid">
              <div><span>工作区</span><strong class="breakable">{{ s?.workspace }}</strong></div>
              <div><span>运行时身份</span><strong>{{ s?.runtimeId }}</strong></div>
              <div><span>已接受目标</span><strong>{{ goal?.id || '尚无当前目标' }}</strong></div>
              <div><span>观测时间</span><strong>{{ humanTime(s?.observedAt) }}</strong></div>
            </div>
            <p class="boundary-note">当前 Runtime 协议尚不提供完整 Product 目录、需求清单和交付物索引。这里只显示可证实的工作区与目标事实，不伪造产品数据。</p>
          </section>
        </template>
        <footer class="page-footer">
          <span>HyAgent V1 · 独立 AI 工程工作台</span>
          <span>人工代码查看与编辑在外部 IDE 中完成</span>
        </footer>
      </main>
    </div>
  </div>
</template>

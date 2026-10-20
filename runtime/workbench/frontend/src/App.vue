<script lang="ts" setup>
import {ref, onMounted, onUnmounted} from 'vue'
import {
  Connect,
  Disconnect,
  Status,
  Resources,
  GraceStop,
  StartWatch,
  StopWatch,
} from '../wailsjs/go/main/App'
import {EventsOn, EventsOff} from '../wailsjs/runtime/runtime'

interface GoalView {
  goal_id: string
  guard_state: string
  why: string
  state_change: string
  expected_outcome: string
  goal_fact_id: string
  scope: string[]
  out_of_scope: string[]
  invariants: string[]
  required_evidence: string[]
  acceptance: string[]
  stop_conditions: string[]
  human_decisions: string[]
}

interface WorkView {
  present: boolean
  work_id: string
  title: string
  state: string
  work_class: string
  action_class: string
  serves_outcome: string
  required_evidence: string[]
  advances_evidence: string[]
  mutates_workspace: boolean
  requires_human: boolean
  goal_revision_at_registration: number
  execution_id: string
  execution_state: string
  stop_reason: string
  result_id: string
  result_state: string
  attempt: number
  process_started: boolean
  assertion_satisfied: boolean
  side_effect: string
  produced_evidence_ids: string[]
  completion_basis: string
}

interface AttentionView {
  required: boolean
  reasons: string[]
  recovery_status: string
  blockers: string[]
  deferred_work: string[]
}

interface StatusView {
  workspace_id: string
  runtime_instance_id: string
  sequence: number
  observed_unix_ms: number
  error_detail?: string
  goal?: GoalView
  work?: WorkView
  attention?: AttentionView
  allowed_work: string[]
}

interface ResourceView {
  resource_id: string
  kind: string
  purpose: string
  work_id: string
  state: string
  owner_state: string
  owner_party: string
  owner_basis: string
  owner_source: string
  managed_resource_contract_id: string
  principal: string
  executable: string
  pid: number
  cpu_millis: number
  rss_bytes: number
  started_unix_ms: number
  sampled: boolean
  controls: string[]
}

interface BudgetView {
  global_limit: number
  global_in_use: number
  global_queued: number
  per_project_limit: number
  per_project_in_use: number
  policy: string
  throttle_events: number
  rejected_requests: number
}

interface ResourcesView {
  resources: ResourceView[]
  budget?: BudgetView
}

const workspace = ref('')
const connected = ref(false)
const watching = ref(false)
const status = ref<StatusView | null>(null)
const resources = ref<ResourcesView | null>(null)
const errorMsg = ref<string | null>(null)
const graceMsg = ref<string | null>(null)
const busy = ref(false)

async function doConnect() {
  if (!workspace.value.trim()) {
    errorMsg.value = 'enter a workspace root first'
    return
  }
  busy.value = true
  errorMsg.value = null
  try {
    const s = await Connect(workspace.value.trim()) as unknown as StatusView
    status.value = s
    connected.value = true
    await refresh()
  } catch (e: any) {
    errorMsg.value = String(e)
    connected.value = false
  } finally {
    busy.value = false
  }
}

async function doDisconnect() {
  try {
    await Disconnect()
  } catch (e: any) {
    errorMsg.value = String(e)
  }
  connected.value = false
  watching.value = false
  status.value = null
  resources.value = null
}

async function refresh() {
  try {
    const s = await Status() as unknown as StatusView
    const r = await Resources() as unknown as ResourcesView
    status.value = s
    resources.value = r
  } catch (e: any) {
    errorMsg.value = String(e)
  }
}

async function toggleWatch() {
  if (watching.value) {
    await StopWatch()
    watching.value = false
    return
  }
  try {
    await StartWatch(1000)
    watching.value = true
  } catch (e: any) {
    errorMsg.value = String(e)
  }
}

async function doGraceStop() {
  graceMsg.value = null
  try {
    const r = await GraceStop('workbench operator request')
    graceMsg.value = `accepted=${r.accepted} state=${r.state} will_exit=${r.runtime_will_exit}`
    if (r.error_detail) graceMsg.value += ` (${r.error_detail})`
  } catch (e: any) {
    graceMsg.value = String(e)
  }
}

function fmtBytes(n: number): string {
  if (!n) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB']
  const i = Math.min(units.length - 1, Math.floor(Math.log(n) / Math.log(1024)))
  return `${(n / Math.pow(1024, i)).toFixed(1)} ${units[i]}`
}

onMounted(() => {
  EventsOn('hyagent:status', (s: StatusView) => {
    status.value = s
    errorMsg.value = s.error_detail || null
  })
  EventsOn('hyagent:status-error', (e: string) => {
    errorMsg.value = e
  })
})

onUnmounted(() => {
  EventsOff('hyagent:status')
  EventsOff('hyagent:status-error')
})
</script>

<template>
  <el-container class="app">
    <el-header class="topbar">
      <div class="brand">HyAgent Workbench</div>
      <el-input
        v-model="workspace"
        placeholder="workspace root, e.g. F:/workspace/HyAgent/HyAgent"
        class="ws-input"
        :disabled="connected"
      />
      <el-button type="primary" :loading="busy" @click="doConnect" v-if="!connected">Connect</el-button>
      <el-button type="warning" @click="doDisconnect" v-else>Disconnect</el-button>
      <el-tag :type="connected ? 'success' : 'info'" effect="dark">
        {{ connected ? 'connected' : 'disconnected' }}
      </el-tag>
    </el-header>

    <el-main v-if="errorMsg">
      <el-alert :title="errorMsg" type="error" show-icon closable @close="errorMsg = null" />
    </el-main>

    <el-main v-else-if="!connected" class="empty">
      <el-empty description="Connect to a hyagentd workspace to monitor goals, work and owned resources" />
      <p class="note">
        The workbench is a read-only projection + control console. It shows the goal/work/attention
        projection and owned resources exposed by the hyagentd runtime, and can request a graceful stop.
        Plan execution and acceptance are not exposed by this contract.
      </p>
    </el-main>

    <el-main v-else class="grid">
      <el-card shadow="never" class="card">
        <template #header><b>Goal</b></template>
        <el-descriptions v-if="status?.goal" :column="1" border size="small">
          <el-descriptions-item label="goal_id">{{ status.goal.goal_id }}</el-descriptions-item>
          <el-descriptions-item label="guard_state">{{ status.goal.guard_state }}</el-descriptions-item>
          <el-descriptions-item label="why">{{ status.goal.why }}</el-descriptions-item>
          <el-descriptions-item label="expected_outcome">{{ status.goal.expected_outcome }}</el-descriptions-item>
          <el-descriptions-item label="required_evidence">
            <el-tag v-for="e in status.goal.required_evidence" :key="e" size="small" class="tag">{{ e }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="scope">
            <el-tag v-for="s in status.goal.scope" :key="s" size="small" type="info" class="tag">{{ s }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="acceptance">
            <el-tag v-for="a in status.goal.acceptance" :key="a" size="small" type="success" class="tag">{{ a }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="invariants">
            <el-tag v-for="i in status.goal.invariants" :key="i" size="small" type="warning" class="tag">{{ i }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="stop_conditions">
            <el-tag v-for="s in status.goal.stop_conditions" :key="s" size="small" class="tag">{{ s }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="human_decisions">
            <el-tag v-for="h in status.goal.human_decisions" :key="h" size="small" type="info" class="tag">{{ h }}</el-tag>
          </el-descriptions-item>
        </el-descriptions>
        <el-empty v-else description="no goal projection" :image-size="60" />
      </el-card>

      <el-card shadow="never" class="card">
        <template #header><b>Work</b></template>
        <el-descriptions v-if="status?.work" :column="1" border size="small">
          <el-descriptions-item label="work_id">{{ status.work.work_id || '(none)' }}</el-descriptions-item>
          <el-descriptions-item label="title">{{ status.work.title }}</el-descriptions-item>
          <el-descriptions-item label="state">{{ status.work.state }}</el-descriptions-item>
          <el-descriptions-item label="execution_state">{{ status.work.execution_state }}</el-descriptions-item>
          <el-descriptions-item label="attempt">{{ status.work.attempt }}</el-descriptions-item>
          <el-descriptions-item label="assertion_satisfied">
            <el-tag :type="status.work.assertion_satisfied ? 'success' : 'danger'">
              {{ status.work.assertion_satisfied }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="mutates_workspace">{{ status.work.mutates_workspace }}</el-descriptions-item>
          <el-descriptions-item label="requires_human">{{ status.work.requires_human }}</el-descriptions-item>
          <el-descriptions-item label="completion_basis">{{ status.work.completion_basis }}</el-descriptions-item>
          <el-descriptions-item label="serves_outcome">{{ status.work.serves_outcome }}</el-descriptions-item>
          <el-descriptions-item label="side_effect">{{ status.work.side_effect }}</el-descriptions-item>
          <el-descriptions-item label="produced_evidence_ids">
            <el-tag v-for="e in status.work.produced_evidence_ids" :key="e" size="small" type="success" class="tag">{{ e }}</el-tag>
          </el-descriptions-item>
        </el-descriptions>
        <el-empty v-else description="no work projection" :image-size="60" />
      </el-card>

      <el-card shadow="never" class="card">
        <template #header>
          <span><b>Human Attention</b></span>
          <el-switch v-model="watching" @change="toggleWatch" class="watch" active-text="watch" />
        </template>
        <template v-if="status?.attention">
          <el-alert
            v-if="status.attention.required"
            :title="'attention required: ' + (status.attention.recovery_status || '')"
            type="warning"
            :closable="false"
            show-icon
          />
          <el-alert v-else title="no human attention required" type="success" :closable="false" show-icon />
          <div class="blockers" v-if="status.attention.blockers?.length">
            <div>blockers:</div>
            <el-tag v-for="b in status.attention.blockers" :key="b" type="danger" size="small" class="tag">{{ b }}</el-tag>
          </div>
          <div class="blockers" v-if="status.attention.reasons?.length">
            <div>reasons:</div>
            <el-tag v-for="r in status.attention.reasons" :key="r" size="small" class="tag">{{ r }}</el-tag>
          </div>
          <div class="blockers" v-if="status.attention.deferred_work?.length">
            <div>deferred_work:</div>
            <el-tag v-for="d in status.attention.deferred_work" :key="d" size="small" type="info" class="tag">{{ d }}</el-tag>
          </div>
        </template>
        <el-empty v-else description="no attention projection" :image-size="60" />
      </el-card>

      <el-card shadow="never" class="card wide">
        <template #header><b>Owned Resources</b></template>
        <el-table :data="resources?.resources || []" size="small" border max-height="260" empty-text="no owned resources">
          <el-table-column prop="resource_id" label="resource_id" min-width="160" />
          <el-table-column prop="kind" label="kind" width="90" />
          <el-table-column prop="state" label="state" width="90" />
          <el-table-column prop="owner_party" label="owner" width="90" />
          <el-table-column prop="pid" label="pid" width="70" />
          <el-table-column prop="cpu_millis" label="cpu_ms" width="90" />
          <el-table-column label="rss" width="100">
            <template #default="{ row }">{{ fmtBytes(row.rss_bytes) }}</template>
          </el-table-column>
          <el-table-column prop="executable" label="executable" min-width="160" show-overflow-tooltip />
        </el-table>
        <el-descriptions v-if="resources?.budget" :column="4" border size="small" class="budget">
          <el-descriptions-item label="global_in_use">{{ resources.budget.global_in_use }}/{{ resources.budget.global_limit }}</el-descriptions-item>
          <el-descriptions-item label="global_queued">{{ resources.budget.global_queued }}</el-descriptions-item>
          <el-descriptions-item label="per_project_in_use">{{ resources.budget.per_project_in_use }}/{{ resources.budget.per_project_limit }}</el-descriptions-item>
          <el-descriptions-item label="throttle_events">{{ resources.budget.throttle_events }}</el-descriptions-item>
        </el-descriptions>
      </el-card>

      <el-card shadow="never" class="card wide">
        <template #header><b>Control</b></template>
        <el-button type="danger" @click="doGraceStop">Request Graceful Stop</el-button>
        <el-alert v-if="graceMsg" :title="graceMsg" type="info" :closable="false" show-icon class="grace" />
        <p class="note">
          runtime instance: {{ status?.runtime_instance_id || '—' }} · sequence {{ status?.sequence || 0 }}
        </p>
        <p class="note" v-if="status?.allowed_work?.length">
          allowed_work:
          <el-tag v-for="w in status.allowed_work" :key="w" size="small" type="success" class="tag">{{ w }}</el-tag>
        </p>
      </el-card>
    </el-main>
  </el-container>
</template>

<style scoped>
.app { height: 100vh; }
.topbar { display: flex; align-items: center; gap: 12px; background: #1b2636; color: #e6edf3; }
.brand { font-weight: 700; font-size: 16px; white-space: nowrap; }
.ws-input { flex: 1; max-width: 520px; }
.empty { display: flex; flex-direction: column; align-items: center; }
.note { color: #8b98a5; font-size: 12px; max-width: 640px; margin-top: 12px; line-height: 1.6; }
.grid { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; align-items: start; }
.card { background: #fff; }
.wide { grid-column: 1 / -1; }
.tag { margin: 2px; }
.watch { margin-left: auto; }
.blockers { margin-top: 8px; font-size: 12px; color: #5a6b7b; }
.budget { margin-top: 10px; }
.grace { margin-top: 10px; }
</style>

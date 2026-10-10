// Native Wails bridge only returns these read-only, bearer-free projections.
// Absence is not success; unknown state cannot be coerced to completed Work.
export interface GoalView {
  id: string; revision: number; state: string; why: string;
  outcome: string; boundary: string; evidence: string[]; humanDecisions: string[]
}
export interface WorkView {
  present: boolean; id: string; title: string; state: string; workClass: string;
  executionState: string; resultState: string; stopReason: string; evidence: string[]
}
export interface AttentionView {
  required: boolean; reasons: string[]; blockers: string[];
  recovery: string; deferred: string[]
}
export interface ResourceView {
  id: string; purpose: string; workId: string; state: string; ownerState: string;
  pid: number; cpuMillis: number; rssBytes: number; sampled: boolean
}
export interface BudgetView {
  running: number; limit: number; queued: number; throttled: number; rejected: number
}
export interface Snapshot {
  connection: 'NO_WORKSPACE' | 'DISCONNECTED' | 'CONNECTED' | 'ERROR' | 'STARTING' | 'UNAVAILABLE'
  detail: string; workspace: string; workspaceId: string; runtimeId: string;
  observedAt: string; goal: GoalView; work: WorkView; attention: AttentionView;
  allowedWork: string[]; resources: ResourceView[]; budget: BudgetView
}
export interface NativeBridge {
  ChooseWorkspace(): Promise<Snapshot>
  Snapshot(): Promise<Snapshot>
  StartRuntime(): Promise<Snapshot>
  FocusWork(workId: string): Promise<Snapshot>
}
declare global {
  interface Window {
    go?: { main?: { Bridge?: NativeBridge } }
  }
}

export namespace runtimeclient {
	
	export class AttentionView {
	    required: boolean;
	    reasons?: string[];
	    recovery_status: string;
	    blockers?: string[];
	    deferred_work?: string[];
	
	    static createFrom(source: any = {}) {
	        return new AttentionView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.required = source["required"];
	        this.reasons = source["reasons"];
	        this.recovery_status = source["recovery_status"];
	        this.blockers = source["blockers"];
	        this.deferred_work = source["deferred_work"];
	    }
	}
	export class BudgetView {
	    global_limit: number;
	    global_in_use: number;
	    global_queued: number;
	    per_project_limit: number;
	    per_project_in_use: number;
	    policy: string;
	    throttle_events: number;
	    rejected_requests: number;
	
	    static createFrom(source: any = {}) {
	        return new BudgetView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.global_limit = source["global_limit"];
	        this.global_in_use = source["global_in_use"];
	        this.global_queued = source["global_queued"];
	        this.per_project_limit = source["per_project_limit"];
	        this.per_project_in_use = source["per_project_in_use"];
	        this.policy = source["policy"];
	        this.throttle_events = source["throttle_events"];
	        this.rejected_requests = source["rejected_requests"];
	    }
	}
	export class GoalView {
	    goal_id: string;
	    guard_state: string;
	    why: string;
	    state_change: string;
	    expected_outcome: string;
	    goal_fact_id: string;
	    scope?: string[];
	    out_of_scope?: string[];
	    invariants?: string[];
	    required_evidence?: string[];
	    acceptance?: string[];
	    stop_conditions?: string[];
	    human_decisions?: string[];
	
	    static createFrom(source: any = {}) {
	        return new GoalView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.goal_id = source["goal_id"];
	        this.guard_state = source["guard_state"];
	        this.why = source["why"];
	        this.state_change = source["state_change"];
	        this.expected_outcome = source["expected_outcome"];
	        this.goal_fact_id = source["goal_fact_id"];
	        this.scope = source["scope"];
	        this.out_of_scope = source["out_of_scope"];
	        this.invariants = source["invariants"];
	        this.required_evidence = source["required_evidence"];
	        this.acceptance = source["acceptance"];
	        this.stop_conditions = source["stop_conditions"];
	        this.human_decisions = source["human_decisions"];
	    }
	}
	export class GraceStopView {
	    accepted: boolean;
	    state: string;
	    runtime_will_exit: boolean;
	    error_detail?: string;
	
	    static createFrom(source: any = {}) {
	        return new GraceStopView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.accepted = source["accepted"];
	        this.state = source["state"];
	        this.runtime_will_exit = source["runtime_will_exit"];
	        this.error_detail = source["error_detail"];
	    }
	}
	export class ResourceView {
	    resource_id: string;
	    kind: string;
	    purpose: string;
	    work_id: string;
	    state: string;
	    owner_state: string;
	    owner_party: string;
	    owner_basis: string;
	    owner_source: string;
	    managed_resource_contract_id: string;
	    principal: string;
	    executable: string;
	    pid: number;
	    cpu_millis: number;
	    rss_bytes: number;
	    started_unix_ms: number;
	    sampled: boolean;
	    controls?: string[];
	
	    static createFrom(source: any = {}) {
	        return new ResourceView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.resource_id = source["resource_id"];
	        this.kind = source["kind"];
	        this.purpose = source["purpose"];
	        this.work_id = source["work_id"];
	        this.state = source["state"];
	        this.owner_state = source["owner_state"];
	        this.owner_party = source["owner_party"];
	        this.owner_basis = source["owner_basis"];
	        this.owner_source = source["owner_source"];
	        this.managed_resource_contract_id = source["managed_resource_contract_id"];
	        this.principal = source["principal"];
	        this.executable = source["executable"];
	        this.pid = source["pid"];
	        this.cpu_millis = source["cpu_millis"];
	        this.rss_bytes = source["rss_bytes"];
	        this.started_unix_ms = source["started_unix_ms"];
	        this.sampled = source["sampled"];
	        this.controls = source["controls"];
	    }
	}
	export class ResourcesView {
	    resources: ResourceView[];
	    budget?: BudgetView;
	
	    static createFrom(source: any = {}) {
	        return new ResourcesView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.resources = this.convertValues(source["resources"], ResourceView);
	        this.budget = this.convertValues(source["budget"], BudgetView);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class WorkView {
	    present: boolean;
	    work_id: string;
	    title: string;
	    state: string;
	    work_class: string;
	    action_class: string;
	    serves_outcome: string;
	    required_evidence?: string[];
	    advances_evidence?: string[];
	    mutates_workspace: boolean;
	    requires_human: boolean;
	    goal_revision_at_registration: number;
	    execution_id: string;
	    execution_state: string;
	    stop_reason: string;
	    result_id: string;
	    result_state: string;
	    attempt: number;
	    process_started: boolean;
	    assertion_satisfied: boolean;
	    side_effect: string;
	    produced_evidence_ids?: string[];
	    completion_basis: string;
	
	    static createFrom(source: any = {}) {
	        return new WorkView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.present = source["present"];
	        this.work_id = source["work_id"];
	        this.title = source["title"];
	        this.state = source["state"];
	        this.work_class = source["work_class"];
	        this.action_class = source["action_class"];
	        this.serves_outcome = source["serves_outcome"];
	        this.required_evidence = source["required_evidence"];
	        this.advances_evidence = source["advances_evidence"];
	        this.mutates_workspace = source["mutates_workspace"];
	        this.requires_human = source["requires_human"];
	        this.goal_revision_at_registration = source["goal_revision_at_registration"];
	        this.execution_id = source["execution_id"];
	        this.execution_state = source["execution_state"];
	        this.stop_reason = source["stop_reason"];
	        this.result_id = source["result_id"];
	        this.result_state = source["result_state"];
	        this.attempt = source["attempt"];
	        this.process_started = source["process_started"];
	        this.assertion_satisfied = source["assertion_satisfied"];
	        this.side_effect = source["side_effect"];
	        this.produced_evidence_ids = source["produced_evidence_ids"];
	        this.completion_basis = source["completion_basis"];
	    }
	}
	export class StatusView {
	    workspace_id: string;
	    runtime_instance_id: string;
	    sequence: number;
	    observed_unix_ms: number;
	    error_detail?: string;
	    goal?: GoalView;
	    work?: WorkView;
	    attention?: AttentionView;
	    allowed_work?: string[];
	
	    static createFrom(source: any = {}) {
	        return new StatusView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workspace_id = source["workspace_id"];
	        this.runtime_instance_id = source["runtime_instance_id"];
	        this.sequence = source["sequence"];
	        this.observed_unix_ms = source["observed_unix_ms"];
	        this.error_detail = source["error_detail"];
	        this.goal = this.convertValues(source["goal"], GoalView);
	        this.work = this.convertValues(source["work"], WorkView);
	        this.attention = this.convertValues(source["attention"], AttentionView);
	        this.allowed_work = source["allowed_work"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}


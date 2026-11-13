//! Strong, non-interchangeable object identities. A shared display name is never an identity.
use std::fmt;
use std::str::FromStr;
use uuid::Uuid;

macro_rules! typed_id {
    ($name:ident) => {
        #[derive(Clone, Copy, Debug, Eq, PartialEq, Ord, PartialOrd, Hash)]
        pub struct $name(Uuid);

        impl $name {
            pub fn new() -> Self { Self(Uuid::new_v4()) }
            pub fn as_uuid(self) -> Uuid { self.0 }
        }

        impl Default for $name {
            fn default() -> Self { Self::new() }
        }

        impl fmt::Display for $name {
            fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
                write!(f, "{}", self.0)
            }
        }

        impl FromStr for $name {
            type Err = uuid::Error;
            fn from_str(raw: &str) -> Result<Self, Self::Err> {
                Uuid::parse_str(raw).map(Self)
            }
        }
    };
}

typed_id!(ProjectId);
typed_id!(GoalId);
typed_id!(WorkItemId);
typed_id!(AttemptId);
typed_id!(DecisionId);
typed_id!(GrantRecordId);
typed_id!(EvidenceId);
typed_id!(EffectIntentId);

#[derive(Debug, Clone, Eq, PartialEq)]
pub struct Project {
    pub id: ProjectId,
    pub name: String,
}

#[derive(Debug, Clone, Eq, PartialEq)]
pub struct Goal {
    pub id: GoalId,
    pub project_id: ProjectId,
    pub revision: i64,
    pub title: String,
    pub source_ref: String,
    pub owner_ref: String,
    /// WK-03 records a draft. It cannot approve a goal or grant business authority.
    pub state: String,
}

/// Original and subsequent draft Goal revisions remain queryable by exact ID.
#[derive(Debug, Clone, Eq, PartialEq)]
pub struct GoalRevision {
    pub goal_id: GoalId,
    pub revision: i64,
    pub title: String,
    pub source_ref: String,
    pub owner_ref: String,
    pub created_at_ms: i64,
}

#[derive(Debug, Clone, Eq, PartialEq)]
pub struct WorkItem {
    pub id: WorkItemId,
    pub project_id: ProjectId,
    pub goal_id: GoalId,
    pub goal_revision: i64,
    pub revision: i64,
    pub title: String,
    pub state: String,
}

/// Durable historical snapshot of a WorkItem draft; a revision is never
/// an accepted execution instruction or a source of authorization.
#[derive(Debug, Clone, Eq, PartialEq)]
pub struct WorkItemRevision {
    pub work_item_id: WorkItemId,
    pub revision: i64,
    pub goal_revision: i64,
    pub title: String,
    pub created_at_ms: i64,
}

#[derive(Debug, Clone, Eq, PartialEq)]
pub struct Attempt {
    pub id: AttemptId,
    pub project_id: ProjectId,
    pub work_item_id: WorkItemId,
    pub work_item_revision: i64,
    pub predecessor: Option<AttemptId>,
    pub state: String,
}

/// Read-only projection of one WorkItem and its append-only historical records.
/// A snapshot is not an execution grant or a validated acceptance statement.
#[derive(Debug, Clone, Eq, PartialEq)]
pub struct WorkItemSnapshot {
    pub current: WorkItem,
    pub history: Vec<WorkItemRevision>,
    pub attempts: Vec<Attempt>,
}

/// One consistent SQLite read transaction for a Goal and its child objects.
/// All contained records are local DRAFT/recorded facts, not authoritative
/// approval, live execution status or external platform readback.
#[derive(Debug, Clone, Eq, PartialEq)]
pub struct GoalSnapshot {
    pub current: Goal,
    pub history: Vec<GoalRevision>,
    pub work_items: Vec<WorkItemSnapshot>,
}

#[derive(Debug, Clone, Eq, PartialEq)]
pub struct EffectIntent {
    pub id: EffectIntentId,
    pub project_id: ProjectId,
    pub goal_id: GoalId,
    /// Bound to the authoritative Goal draft revision at intent registration.
    pub goal_revision: i64,
    pub attempt_id: AttemptId,
    pub idempotency_key: String,
    pub effect_scope_digest: String,
    /// This is never interpreted as remotely executed, approved or accepted.
    pub state: String,
}

#[derive(Debug, Clone, Eq, PartialEq)]
pub struct Event {
    pub seq: i64,
    pub project_id: ProjectId,
    pub object_kind: String,
    pub object_id: String,
    pub event_kind: String,
    pub payload_json: String,
    pub previous_digest: String,
    pub digest: String,
}

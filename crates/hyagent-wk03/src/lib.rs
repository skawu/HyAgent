//! WK-03 is **persistence only**. No UI, Agent runtime, permit issuance, OS process,
//! Git write, network transport, approval or external action can be performed by this crate.
//!
//! Human approved a bounded implementation exception on 2026-11-12 (HyAgent #149/#151).
//! A persisted draft, decision source, GrantRecord or EffectIntent is **not** an ALLOW.

mod store;
mod types;

pub use store::{Error, Result, Store};
pub use types::{
    Attempt, AttemptId, DecisionId, DecisionSource, EffectIntent, EffectIntentId,
    Event, EvidenceId, EvidenceRecord, Goal, GoalId, GoalRevision, GoalSnapshot,
    GrantRecordId, GrantReference, Project, ProjectId, WorkItem, WorkItemId,
    WorkItemRevision, WorkItemSnapshot, RejectedProposal, RejectedProposalId,
};

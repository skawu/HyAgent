package main

import (
    "encoding/json"
    "strings"
    "testing"

    hyagentv1 "github.com/skawu/HyAgent/runtime/hyagentd/internal/desktopipc/gen/hyagentv1"
)

// Projection deliberately cannot serialize an endpoint bearer or grant Goal
// authority: its only source is the accepted versioned Runtime status.
func TestProjectionCarriesAcceptedTruthWithoutCredentials(t *testing.T) {
    status := &hyagentv1.StatusResponse{
        WorkspaceId: "workspace.accepted", RuntimeInstanceId: "rt-public",
        Goal: &hyagentv1.GoalProjection{GoalId:"goal.accepted", Revision: 3,
            GuardState:"BLOCKED", ExpectedOutcome:"deliver real workbench",
            BlockingBoundary:"Human authorization pending"},
        Work: &hyagentv1.WorkProjection{Present:true, WorkId:"work.accepted",
            Title:"limited work", State:"UNCERTAIN", ResultState:"UNCERTAIN",
            ProducedEvidenceIds:[]string{"ev.verified"}},
        Attention:&hyagentv1.HumanAttentionProjection{Required:true,
            Blockers:[]string{"Accepted Goal currently blocked"}},
        AllowedWork:[]string{},
        Resources:[]*hyagentv1.OwnedResource{
            {ResourceId:"res.one",State:"RETAINED",OwnerState:"KNOWN",RssBytes:1024, Sampled:true},
        },
        Budget:&hyagentv1.ResourceBudgetProjection{GlobalInUse:1,GlobalLimit:2},
    }
    view := projectSnapshot("C:/real/project", status)
    if view.Connection!="CONNECTED" || view.Goal.State!="BLOCKED" ||
        view.Work.ResultState!="UNCERTAIN" || !view.Attention.Required ||
        view.Budget.Running!=1 || len(view.Resources)!=1 {
        t.Fatalf("a real blocker cannot be projected as success: %+v",view)
    }
    body,err:=json.Marshal(view)
    if err!=nil {t.Fatal(err)}
    for _, forbidden :=range []string{"session_token","SessionToken","bearer","SECRET_CREDENTIAL"} {
        if strings.Contains(string(body),forbidden) {
            t.Fatalf("frontend projection leaked privileged metadata %s",forbidden)
        }
    }
    offline:=projectSnapshot("C:/real/project",nil)
    if offline.Connection=="CONNECTED" || offline.Goal.ID!="" {
        t.Fatalf("no Runtime status must not manufacture a goal: %+v",offline)
    }
}


// A Work once permitted can be revoked between UI selections and later
// polling. Neither its content nor its evidence may pass to the renderer.
func TestRevokedWorkFocusIsNotProjected(t *testing.T) {
    status := &hyagentv1.StatusResponse{
        AllowedWork: []string{"work.other"},
        Work: &hyagentv1.WorkProjection{
            Present: true, WorkId: "work.revoked", Title: "should remain private",
            ProducedEvidenceIds: []string{"evidence.revoked"},
        },
    }
    revoked, allowed := projectAuthorizedSnapshot("C:/workspace", "work.revoked", status)
    if allowed || revoked.Work.Present || revoked.Work.ID != "" || len(revoked.Work.Evidence) != 0 {
        t.Fatalf("revoked Work cannot reach the renderer: %+v", revoked.Work)
    }
    if revoked.Connection != "CONNECTED" || len(revoked.AllowedWork) != 1 {
        t.Fatalf("revocation must preserve truthful current status: %+v", revoked)
    }
    status.AllowedWork = []string{"work.revoked"}
    current, allowed := projectAuthorizedSnapshot("C:/workspace", "work.revoked", status)
    if !allowed || !current.Work.Present || current.Work.ID != "work.revoked" ||
        len(current.Work.Evidence) != 1 {
        t.Fatalf("an actually allowed focused Work should be visible: %+v", current.Work)
    }
    status.Work.WorkId = "work.other"
    mismatched, allowed := projectAuthorizedSnapshot("C:/workspace", "work.revoked", status)
    if allowed || mismatched.Work.Present {
        t.Fatalf("a mismatched returned Work must fail closed: %+v", mismatched.Work)
    }
}

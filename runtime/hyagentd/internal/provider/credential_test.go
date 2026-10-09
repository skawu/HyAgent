package provider

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// TP-04 case 7: a credential is referenced through an approved boundary and never serialised into a durable
// fact, a Result, Evidence, a log or a diagnostic.

// TestTP04Case7CredentialNeverReachesDurableFacts proves the whole durable store is free of the secret after a
// real authenticated turn and a real capability probe.
func TestTP04Case7CredentialNeverReachesDurableFacts(t *testing.T) {
	cloud, base := newFakeTLSEndpoint(t, testToken)
	e := newEnvWith(t, envOptions{base: base})
	stored := e.register(cloudBinding("provider.cloud", cloud, TransportOpenAISDK))
	if _, err := e.registry.RegisterBinding(ctx(), gatewayBinding("provider.gateway",
		newFakeEndpoint(t, testToken), TransportOpenAICompatible)); err != nil {
		t.Fatalf("register gateway: %v", err)
	}
	e.probe("provider.cloud")
	e.probe("provider.gateway")
	cloud.setAnswer(answer(true, "the turn closed"))
	if _, _, err := e.router.Turn(ctx(), routeRequest("provider.cloud"), turnInput()); err != nil {
		t.Fatalf("turn: %v", err)
	}

	// the durable credential reference is a name, never a value
	if stored.Credential.Name != keyEnvName {
		t.Fatalf("the binding must store the reference name: %+v", stored.Credential)
	}
	if stored.Credential.SourceID == testToken || strings.Contains(stored.Credential.Name, testToken) {
		t.Fatal("the binding must not store the credential value")
	}

	var snapshot bytes.Buffer
	if err := e.registry.ExportSnapshot(ctx(), &snapshot); err != nil {
		t.Fatalf("export snapshot: %v", err)
	}
	text := snapshot.String()
	if strings.Contains(text, testToken) {
		t.Fatalf("the durable store must not contain the credential value; offending fact near %q",
			excerptAround(text, testToken))
	}
	if !strings.Contains(text, keyEnvName) {
		t.Fatal("the durable store must still record which reference was used, so the boundary is auditable")
	}
}

// TestTP04Case7SecretTypeNeverSerialises proves the Secret type cannot leak through formatting or encoding.
func TestTP04Case7SecretTypeNeverSerialises(t *testing.T) {
	ref := CredentialRef{Kind: CredentialEnv, Name: keyEnvName, SourceID: "workspace:test"}
	secret := NewSecret(testToken, ref)
	if secret.Reveal() != testToken {
		t.Fatal("Reveal must return the value for the adapter")
	}
	encoded, err := json.Marshal(struct {
		Credential Secret `json:"credential"`
	}{secret})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(encoded), testToken) {
		t.Fatalf("a serialised secret must be redacted, got %s", encoded)
	}
	if !strings.Contains(string(encoded), secretMarker) {
		t.Fatalf("the redaction marker must be explicit, got %s", encoded)
	}
	rendered := fmt.Sprintf("%s|%v|%#v|%+v", secret, secret, secret, secret)
	if strings.Contains(rendered, testToken) {
		t.Fatalf("formatting a secret must not reveal it, got %s", rendered)
	}
	if Redact("Authorization: Bearer "+testToken+" to provider", secret) == "Authorization: Bearer "+testToken+" to provider" {
		t.Fatal("Redact must remove the value")
	}
	if strings.Contains(DescribeRef(ref), testToken) {
		t.Fatal("a credential reference description must never contain the value")
	}
	if !strings.Contains(DescribeRef(ref), keyEnvName) {
		t.Fatalf("a credential reference description must name the boundary: %s", DescribeRef(ref))
	}
	var log strings.Builder
	fmt.Fprintf(&log, "turn failed with credential %v at %s", secret, DescribeRef(ref))
	if strings.Contains(log.String(), testToken) {
		t.Fatalf("a log line must not contain the value: %s", log.String())
	}
}

// TestTP04Case7SecretShapedProbeDetailIsRefused proves the probe writer refuses a detail that would persist a
// credential.
func TestTP04Case7SecretShapedProbeDetailIsRefused(t *testing.T) {
	local := newFakeEndpoint(t, "")
	e := newEnv(t)
	e.register(localBinding("provider.local", local))
	_, err := e.registry.RecordProbe(ctx(), ProbeResult{ProviderID: "provider.local",
		Availability: AvailabilityUnreachable, FailureClass: ProbeTransport,
		Detail: "the endpoint rejected Authorization: Bearer " + testToken})
	mustError(t, err, ErrCredentialBoundary, "secret-shaped probe detail")
}

// TestCredentialBoundaryFailClosed proves an unusable credential reference fails closed before any request.
func TestCredentialBoundaryFailClosed(t *testing.T) {
	t.Run("no resolver for a declared credential", func(t *testing.T) {
		cloud, base := newFakeTLSEndpoint(t, testToken)
		e := newEnvWith(t, envOptions{base: base})
		e.register(cloudBinding("provider.cloud", cloud, TransportOpenAISDK))
		boundary := CredentialBoundary{}
		binding, err := e.registry.CurrentBinding(ctx(), "provider.cloud")
		if err != nil {
			t.Fatalf("binding: %v", err)
		}
		if _, err := boundary.Resolve(ctx(), binding); !isError(err, ErrCredentialBoundary) {
			t.Fatalf("a declared credential without a resolver must fail closed, got %v", err)
		}
	})

	t.Run("an unset environment variable fails closed", func(t *testing.T) {
		boundary := CredentialBoundary{Resolver: EnvResolver{Lookup: func(string) (string, bool) {
			return "", false
		}}}
		if _, err := boundary.Resolve(ctx(), cloudBinding("provider.cloud", newFakeEndpoint(t, ""),
			TransportOpenAISDK)); !isError(err, ErrCredentialBoundary) {
			t.Fatalf("an unset reference must fail closed, got %v", err)
		}
	})

	t.Run("an empty resolved value fails closed", func(t *testing.T) {
		boundary := CredentialBoundary{Resolver: EnvResolver{Lookup: func(string) (string, bool) {
			return "   ", true
		}}}
		if _, err := boundary.Resolve(ctx(), cloudBinding("provider.cloud", newFakeEndpoint(t, ""),
			TransportOpenAISDK)); !isError(err, ErrCredentialBoundary) {
			t.Fatalf("an empty value must fail closed, got %v", err)
		}
	})

	t.Run("a resolver failure is propagated", func(t *testing.T) {
		sentinel := errors.New("keyring locked")
		boundary := CredentialBoundary{Resolver: StaticResolver{Err: sentinel}}
		_, err := boundary.Resolve(ctx(), cloudBinding("provider.cloud", newFakeEndpoint(t, ""),
			TransportOpenAISDK))
		if !errors.Is(err, sentinel) {
			t.Fatalf("a resolver failure must be reported, got %v", err)
		}
	})

	t.Run("no credential is required for a local endpoint", func(t *testing.T) {
		boundary := CredentialBoundary{}
		secret, err := boundary.Resolve(ctx(), localBinding("provider.local", newFakeEndpoint(t, "")))
		if err != nil {
			t.Fatalf("a local endpoint must not require a credential: %v", err)
		}
		if !secret.Empty() || secret.Reveal() != "" {
			t.Fatalf("a NONE credential must resolve to nothing: %+v", secret)
		}
	})
}

func excerptAround(text, needle string) string {
	index := strings.Index(text, needle)
	if index < 0 {
		return ""
	}
	start := index - 120
	if start < 0 {
		start = 0
	}
	end := index + 120
	if end > len(text) {
		end = len(text)
	}
	return text[start:end]
}

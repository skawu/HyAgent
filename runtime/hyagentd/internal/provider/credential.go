package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// secretMarker is what replaces a secret everywhere it could be observed.
const secretMarker = "[REDACTED]"

// Secret is a credential value with a deliberately hostile surface: it cannot be printed, serialised or
// formatted into a durable payload, a log or a diagnostic by accident (TP-04 case 7).
//
// The only way to obtain the value is Reveal(), which is named so that a reviewer can see every place a
// credential is used, and which is never called by persistence, diagnostics or error formatting.
type Secret struct {
	value string
	// ref remembers which reference produced the value, so a diagnostic can name the boundary instead of the
	// value.
	ref CredentialRef
}

// NewSecret wraps a raw value together with the reference it was resolved from.
func NewSecret(value string, ref CredentialRef) Secret {
	return Secret{value: strings.TrimSpace(value), ref: ref}
}

// Reveal returns the raw value. Call sites of Reveal must be reviewed: it is only legitimate inside an
// adapter's request construction.
func (s Secret) Reveal() string { return s.value }

// Empty reports whether the secret carries no value.
func (s Secret) Empty() bool { return s.value == "" }

// Ref returns the non-secret reference.
func (s Secret) Ref() CredentialRef { return s.ref }

// String never reveals the value.
func (s Secret) String() string { return secretMarker }

// GoString never reveals the value (covers %#v formatting).
func (s Secret) GoString() string { return secretMarker }

// MarshalJSON never writes the value into a durable or serialised payload.
func (s Secret) MarshalJSON() ([]byte, error) { return json.Marshal(secretMarker) }

// LogValue keeps structured loggers honest.
func (s Secret) LogValue() any { return secretMarker }

// CredentialResolver resolves a reference to a value at call time. Implementations must not cache secrets in
// durable state.
type CredentialResolver interface {
	Resolve(ctx context.Context, ref CredentialRef) (Secret, error)
}

// EnvResolver reads credentials from process environment variables. The environment variable *name* is the
// reference that gets persisted; the value never is.
type EnvResolver struct {
	// Lookup defaults to os.LookupEnv.
	Lookup func(name string) (string, bool)
}

// Resolve implements CredentialResolver. A NONE reference resolves to an empty secret (a local endpoint needs
// no credential); a declared reference that cannot be resolved fails closed.
func (r EnvResolver) Resolve(_ context.Context, ref CredentialRef) (Secret, error) {
	switch ref.Kind {
	case CredentialNone:
		return Secret{ref: ref}, nil
	case CredentialEnv:
		lookup := r.Lookup
		if lookup == nil {
			lookup = os.LookupEnv
		}
		if strings.TrimSpace(ref.Name) == "" {
			return Secret{}, fmt.Errorf("%w: environment credential reference has no name", ErrCredentialBoundary)
		}
		value, ok := lookup(ref.Name)
		if !ok || strings.TrimSpace(value) == "" {
			return Secret{}, fmt.Errorf("%w: environment variable %q is not set; the request is not attempted",
				ErrCredentialBoundary, ref.Name)
		}
		return Secret{value: strings.TrimSpace(value), ref: ref}, nil
	case CredentialFile:
		if strings.TrimSpace(ref.Name) == "" {
			return Secret{}, fmt.Errorf("%w: file credential reference has no path", ErrCredentialBoundary)
		}
		data, err := os.ReadFile(ref.Name)
		if err != nil {
			return Secret{}, fmt.Errorf("%w: cannot read credential file %q: %v", ErrCredentialBoundary,
				ref.Name, err)
		}
		value := strings.TrimSpace(string(data))
		if value == "" {
			return Secret{}, fmt.Errorf("%w: credential file %q is empty", ErrCredentialBoundary, ref.Name)
		}
		return Secret{value: value, ref: ref}, nil
	default:
		return Secret{}, fmt.Errorf("%w: unsupported credential kind %q", ErrCredentialBoundary, ref.Kind)
	}
}

// StaticResolver is a deterministic resolver for tests and for callers that already hold a secret. It never
// persists anything.
type StaticResolver struct {
	Value Secret
	Err   error
}

// Resolve implements CredentialResolver.
func (r StaticResolver) Resolve(_ context.Context, ref CredentialRef) (Secret, error) {
	if r.Err != nil {
		return Secret{}, r.Err
	}
	secret := r.Value
	secret.ref = ref
	return secret, nil
}

// CredentialBoundary is the only supported way to obtain a credential for one request. It applies the
// resolver and refuses to hand out a usable secret for an unusable reference.
type CredentialBoundary struct {
	Resolver CredentialResolver
}

// Resolve returns the secret for one binding, or a fail-closed error. It never returns a partially resolved
// credential.
func (b CredentialBoundary) Resolve(ctx context.Context, binding ProviderBinding) (Secret, error) {
	if !binding.Credential.Kind.valid() {
		return Secret{}, fmt.Errorf("%w: unknown credential kind %q", ErrCredentialBoundary,
			binding.Credential.Kind)
	}
	resolver := b.Resolver
	if resolver == nil {
		if binding.Credential.Kind == CredentialNone {
			return Secret{ref: binding.Credential}, nil
		}
		return Secret{}, fmt.Errorf(
			"%w: provider %s declares credential kind %s but no approved credential resolver is configured",
			ErrCredentialBoundary, binding.ProviderID, binding.Credential.Kind)
	}
	secret, err := resolver.Resolve(ctx, binding.Credential)
	if err != nil {
		return Secret{}, err
	}
	if err := ctx.Err(); err != nil {
		return Secret{}, err
	}
	if binding.Credential.Kind != CredentialNone && secret.Empty() {
		return Secret{}, fmt.Errorf("%w: resolver returned an empty credential for provider %s",
			ErrCredentialBoundary, binding.ProviderID)
	}
	return secret, nil
}

// DescribeRef renders a credential reference for diagnostics: never the value, only the boundary.
func DescribeRef(ref CredentialRef) string {
	switch ref.Kind {
	case CredentialNone:
		return "credential=none"
	case CredentialEnv:
		return "credential=env:" + ref.Name
	case CredentialFile:
		return "credential=file:" + ref.Name
	default:
		return "credential=invalid"
	}
}

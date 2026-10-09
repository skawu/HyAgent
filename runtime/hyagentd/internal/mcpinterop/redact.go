package mcpinterop

import (
	"strings"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/provider"
)

// secretMarker is the fixed replacement for a credential wherever it could be observed.
const secretMarker = "[REDACTED]"

// secretShapePrefixes is the accepted conservative credential-shape rule. The accepted provider package keeps
// its own copy unexported, so this package repeats the same shape vocabulary rather than weakening it.
var secretShapePrefixes = []string{"sk-", "sk_", "api_key=", "apikey=", "authorization:", "bearer",
	"x-api-key:", "password=", "secret=", "token=", "-----begin"}

// LooksLikeSecret is a deterministic guard against recording a secret where a reference belongs.
func LooksLikeSecret(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	if matchesSecretShape(strings.ToLower(value)) {
		return true
	}
	tokens := strings.FieldsFunc(value, func(r rune) bool {
		switch r {
		case ' ', '\t', '\n', '\r', '"', '\'', ',', ';', '(', ')', '[', ']', '{', '}':
			return true
		}
		return false
	})
	for _, token := range tokens {
		if matchesSecretShape(strings.ToLower(token)) {
			return true
		}
	}
	return false
}

func matchesSecretShape(candidate string) bool {
	for _, prefix := range secretShapePrefixes {
		if strings.HasPrefix(candidate, prefix) {
			return true
		}
	}
	if len(candidate) >= 40 && !strings.ContainsAny(candidate, " .:/\\") {
		return true
	}
	return false
}

// Redact removes every known secret and every secret-shaped token from text bound for a log, a durable fact
// or a diagnostic. The known secrets are removed by value through the accepted provider.Redact; the shape rule
// then masks anything credential-shaped that was not known to this call. Whitespace and layout are preserved,
// so redaction never rewrites a payload into something else.
func Redact(text string, secrets ...provider.Secret) string {
	out := provider.Redact(text, secrets...)
	var builder strings.Builder
	builder.Grow(len(out))
	run := make([]rune, 0, 64)
	flush := func() {
		if len(run) == 0 {
			return
		}
		candidate := string(run)
		if LooksLikeSecret(candidate) {
			builder.WriteString(secretMarker)
		} else {
			builder.WriteString(candidate)
		}
		run = run[:0]
	}
	for _, r := range out {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '"' {
			flush()
			builder.WriteRune(r)
			continue
		}
		run = append(run, r)
	}
	flush()
	return builder.String()
}

package desktopipc

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/desktopipc/gen/hyagentv1"
)

// sessionCredentials presents the workspace session identity on every call. The transport is loopback-only and
// therefore plaintext, which is a deliberate, documented decision: the local socket is not a network boundary,
// and the *session token* (published only in the workspace's private endpoint file) is what authenticates a
// caller. A foreign process that cannot read that file cannot call this runtime.
type sessionCredentials struct {
	token     string
	workspace string
}

func (c sessionCredentials) GetRequestMetadata(ctx context.Context, uri ...string) (map[string]string, error) {
	_ = ctx
	_ = uri
	return map[string]string{
		MetadataSessionKey:   c.token,
		MetadataWorkspaceKey: c.workspace,
		MetadataProtocolKey:  fmt.Sprint(ProtocolVersion),
	}, nil
}

// RequireTransportSecurity is false because the endpoint is loopback-only; the session token, not TLS, is the
// authentication gate. A remote or non-loopback deployment is out of scope for this contract.
func (c sessionCredentials) RequireTransportSecurity() bool { return false }

// Client is the Go side of the typed contract. The Qt desktop uses the same generated service over QtGrpc.
type Client struct {
	conn     *grpc.ClientConn
	runtime  hyagentv1.RuntimeClient
	endpoint Endpoint
}

// Dial connects to one endpoint record.
func Dial(ctx context.Context, endpoint Endpoint, options ...grpc.DialOption) (*Client, error) {
	if strings.TrimSpace(endpoint.SessionToken) == "" {
		return nil, fmt.Errorf("%w: the endpoint record carries no session identity", ErrUnidentifiedClient)
	}
	base := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithPerRPCCredentials(sessionCredentials{token: endpoint.SessionToken,
			workspace: endpoint.WorkspaceID}),
	}
	connection, err := grpc.NewClient(endpoint.Address(), append(base, options...)...)
	if err != nil {
		return nil, fmt.Errorf("desktopipc: dialling %s failed: %w", endpoint.Address(), err)
	}
	return &Client{conn: connection, runtime: hyagentv1.NewRuntimeClient(connection), endpoint: endpoint}, nil
}

// DialWorkspace finds the runtime of a workspace and reuses it only after the identity checks pass: the endpoint
// must speak this protocol revision, must serve this workspace identity, and its process must be alive.
func DialWorkspace(ctx context.Context, workspaceRoot string, options ...grpc.DialOption) (*Client, error) {
	root, err := NormalizeWorkspaceRoot(workspaceRoot)
	if err != nil {
		return nil, err
	}
	workspaceID, err := WorkspaceIdentity(root)
	if err != nil {
		return nil, err
	}
	endpoint, err := ReadEndpoint(root)
	if err != nil {
		return nil, err
	}
	if endpoint.ProtocolVersion != ProtocolVersion {
		return nil, fmt.Errorf("%w: endpoint implements %d, this client implements %d", ErrProtocolVersion,
			endpoint.ProtocolVersion, ProtocolVersion)
	}
	if endpoint.WorkspaceID != workspaceID {
		return nil, fmt.Errorf("%w: endpoint serves %q, workspace %q is %q", ErrWorkspaceMismatch,
			endpoint.WorkspaceID, root, workspaceID)
	}
	if !ProcessAlive(endpoint.PID) {
		return nil, fmt.Errorf("%w: the recorded runtime pid %d is not running", ErrNoEndpoint, endpoint.PID)
	}
	client, err := Dial(ctx, endpoint, options...)
	if err != nil {
		return nil, err
	}
	handshake, err := client.Handshake(ctx, &hyagentv1.HandshakeRequest{ClientId: "hyagent-go-client",
		ProtocolVersion: ProtocolVersion, WorkspaceId: workspaceID})
	if err != nil {
		_ = client.Close()
		return nil, err
	}
	if !handshake.GetCompatible() {
		_ = client.Close()
		// an incompatible revision and a foreign workspace are refused before any projection is used
		switch handshake.GetErrorCategory() {
		case hyagentv1.ErrorCategory_ERROR_CATEGORY_WORKSPACE_MISMATCH:
			return nil, fmt.Errorf("%w: %s", ErrWorkspaceMismatch, handshake.GetErrorDetail())
		default:
			return nil, fmt.Errorf("%w: %s", ErrProtocolVersion, handshake.GetErrorDetail())
		}
	}
	// A matching workspace alone does not prove this is the same process
	// which published the endpoint. Fail closed on an instance mismatch,
	// including when an endpoint carries lifecycle policy metadata.
	if handshake.GetRuntimeInstanceId() != endpoint.RuntimeInstanceID {
		_ = client.Close()
		return nil, fmt.Errorf("%w: endpoint runtime instance %q differs from the live runtime %q",
			ErrWorkspaceMismatch, endpoint.RuntimeInstanceID, handshake.GetRuntimeInstanceId())
	}
	return client, nil
}

// Endpoint reports the endpoint this client is bound to.
func (c *Client) Endpoint() Endpoint { return c.endpoint }

// Handshake negotiates with the runtime.
func (c *Client) Handshake(ctx context.Context, request *hyagentv1.HandshakeRequest) (
	*hyagentv1.HandshakeResponse, error) {
	return c.runtime.Handshake(ctx, request)
}

// Status reads the accepted projection.
func (c *Client) Status(ctx context.Context, workID string) (*hyagentv1.StatusResponse, error) {
	return c.runtime.GetStatus(ctx, &hyagentv1.StatusRequest{WorkId: workID})
}

// Watch opens the change stream.
func (c *Client) Watch(ctx context.Context, workID string, pollMillis uint32) (
	grpc.ServerStreamingClient[hyagentv1.StatusResponse], error) {
	return c.runtime.WatchStatus(ctx, &hyagentv1.WatchStatusRequest{WorkId: workID, PollMillis: pollMillis})
}

// Resources reads the owned managed resource snapshot.
func (c *Client) Resources(ctx context.Context) (*hyagentv1.ListOwnedResourcesResponse, error) {
	return c.runtime.ListOwnedResources(ctx, &hyagentv1.ListOwnedResourcesRequest{})
}

// GraceStop requests a controlled stop of the runtime.
func (c *Client) GraceStop(ctx context.Context, reason string) (*hyagentv1.GraceStopResponse, error) {
	return c.runtime.RequestGraceStop(ctx, &hyagentv1.GraceStopRequest{Reason: reason})
}

// RequestWork asks the runtime to execute one governed Work (admitted by the Goal Guard).
func (c *Client) RequestWork(ctx context.Context, request *hyagentv1.WorkRequest) (*hyagentv1.WorkResponse, error) {
	return c.runtime.RequestWork(ctx, request)
}

// Close releases the connection.
func (c *Client) Close() error {
	if c == nil || c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

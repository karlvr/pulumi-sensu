package provider

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"

	"github.com/pulumi/pulumi-go-provider/infer"
)

// Namespace is a Sensu namespace, the core/v2 Namespace.
type Namespace struct{}

func (n *Namespace) Annotate(a infer.Annotator) {
	a.Describe(&n, "A namespace holds resources, such as checks and handlers, and roles give access to it.\n\n"+
		"The ID of a namespace is its name. Sensu deletes a namespace only when it has no resources.")
}

type NamespaceArgs struct {
	Name string `pulumi:"name" provider:"replaceOnChanges" sensu:"name"`
}

func (n *NamespaceArgs) Annotate(a infer.Annotator) {
	a.Describe(&n.Name, "The name of the namespace. It defaults to the Pulumi resource name with a random suffix.")
}

func (n *NamespaceArgs) AutoName(autoname infer.SetAutoName) {
	autoname(&n.Name, infer.AutoNameConfig{})
}

func namespacePath(name string) string { return "/api/core/v2/namespaces/" + url.PathEscape(name) }

func (*Namespace) Create(ctx context.Context, req infer.CreateRequest[NamespaceArgs]) (
	infer.CreateResponse[NamespaceArgs], error,
) {
	resp := infer.CreateResponse[NamespaceArgs]{ID: req.Inputs.Name, Output: req.Inputs}
	if req.DryRun {
		return resp, nil
	}
	c := infer.GetConfig[Config](ctx).client
	if _, err := c.do(ctx, http.MethodPost, "/api/core/v2/namespaces", toWire(req.Inputs)); err != nil {
		if isConflict(err) {
			return resp, alreadyExists(kind{typeName: "Namespace"}, req.Inputs.Name)
		}
		return resp, err
	}
	return resp, nil
}

func (*Namespace) Read(ctx context.Context, req infer.ReadRequest[NamespaceArgs, NamespaceArgs]) (
	infer.ReadResponse[NamespaceArgs, NamespaceArgs], error,
) {
	var ns NamespaceArgs
	err := infer.GetConfig[Config](ctx).client.getWire(ctx, namespacePath(req.ID), &ns)
	if isNotFound(err) {
		return infer.ReadResponse[NamespaceArgs, NamespaceArgs]{}, nil
	}
	return infer.ReadResponse[NamespaceArgs, NamespaceArgs]{ID: ns.Name, Inputs: ns, State: ns}, err
}

func (*Namespace) Delete(ctx context.Context, req infer.DeleteRequest[NamespaceArgs]) (infer.DeleteResponse, error) {
	c := infer.GetConfig[Config](ctx).client
	return infer.DeleteResponse{}, c.deleteIgnoringNotFound(ctx, namespacePath(req.State.Name))
}

// User is a Sensu user, the core/v2 User.
type User struct{}

func (u *User) Annotate(a infer.Annotator) {
	a.Describe(&u, "A user can sign in to Sensu with a password, or use an API key. Role bindings give roles to "+
		"the user or to its groups.\n\n"+
		"Sensu cannot delete users, so deleting this resource disables the user. Creating a user with the name of a "+
		"disabled user enables it again, with the new settings.\n\n"+
		"The ID of a user is its username.")
}

type UserArgs struct {
	Username     string   `pulumi:"username" provider:"replaceOnChanges" sensu:"username"`
	Password     *string  `pulumi:"password,optional" provider:"secret" sensu:"password"`
	PasswordHash *string  `pulumi:"passwordHash,optional" provider:"secret" sensu:"password_hash"`
	Groups       []string `pulumi:"groups,optional" sensu:"groups"`
	Disabled     *bool    `pulumi:"disabled,optional" sensu:"disabled"`
}

func (u *UserArgs) Annotate(a infer.Annotator) {
	a.Describe(&u.Username, "The username. Changing it replaces the user.")
	a.Describe(&u.Password, "The password, of at least 8 characters. Set password or passwordHash. Sensu does not "+
		"return it, so a refresh does not show changes to it.")
	a.Describe(&u.PasswordHash, "The bcrypt hash of the password, from sensuctl user hash-password. Set password or "+
		"passwordHash.")
	a.Describe(&u.Groups, "The groups of the user.")
	a.Describe(&u.Disabled, "Whether the user is disabled, so that it cannot sign in or use its API keys.")
}

func userPath(name string) string { return "/api/core/v2/users/" + url.PathEscape(name) }

func (*User) Create(ctx context.Context, req infer.CreateRequest[UserArgs]) (infer.CreateResponse[UserArgs], error) {
	resp := infer.CreateResponse[UserArgs]{ID: req.Inputs.Username, Output: req.Inputs}
	if req.DryRun {
		return resp, nil
	}
	c := infer.GetConfig[Config](ctx).client
	_, err := c.do(ctx, http.MethodPost, "/api/core/v2/users", toWire(req.Inputs))
	if !isConflict(err) {
		return resp, err
	}
	// Sensu disables users instead of deleting them, so enable a disabled user again
	var existing UserArgs
	if err := c.getWire(ctx, userPath(req.Inputs.Username), &existing); err != nil {
		return resp, err
	}
	if existing.Disabled == nil || !*existing.Disabled {
		return resp, alreadyExists(kind{typeName: "User"}, req.Inputs.Username)
	}
	_, err = c.do(ctx, http.MethodPut, userPath(req.Inputs.Username), toWire(userBody(req.Inputs)))
	return resp, err
}

// userBody is the body of a PUT, which needs disabled even when it is false.
func userBody(u UserArgs) UserArgs {
	if u.Disabled == nil {
		u.Disabled = new(bool)
	}
	return u
}

func (*User) Update(ctx context.Context, req infer.UpdateRequest[UserArgs, UserArgs]) (
	infer.UpdateResponse[UserArgs], error,
) {
	resp := infer.UpdateResponse[UserArgs]{Output: req.Inputs}
	if req.DryRun {
		return resp, nil
	}
	c := infer.GetConfig[Config](ctx).client
	_, err := c.do(ctx, http.MethodPut, userPath(req.Inputs.Username), toWire(userBody(req.Inputs)))
	return resp, err
}

func (*User) Read(ctx context.Context, req infer.ReadRequest[UserArgs, UserArgs]) (
	infer.ReadResponse[UserArgs, UserArgs], error,
) {
	var u UserArgs
	err := infer.GetConfig[Config](ctx).client.getWire(ctx, userPath(req.ID), &u)
	if isNotFound(err) {
		return infer.ReadResponse[UserArgs, UserArgs]{}, nil
	}
	if err != nil {
		return infer.ReadResponse[UserArgs, UserArgs]{}, err
	}
	normalize(&u, &req.Inputs)
	// Sensu does not return the password
	u.Password, u.PasswordHash = req.Inputs.Password, req.Inputs.PasswordHash
	return infer.ReadResponse[UserArgs, UserArgs]{ID: u.Username, Inputs: u, State: u}, nil
}

func (*User) Delete(ctx context.Context, req infer.DeleteRequest[UserArgs]) (infer.DeleteResponse, error) {
	c := infer.GetConfig[Config](ctx).client
	return infer.DeleteResponse{}, c.deleteIgnoringNotFound(ctx, userPath(req.State.Username))
}

// ApiKey is a Sensu API key, the core/v2 APIKey.
type ApiKey struct{} //nolint:revive // The name is the schema's token

func (k *ApiKey) Annotate(a infer.Annotator) {
	a.Describe(&k, "An API key authenticates as a user, with the header \"Authorization: Key <key>\".\n\n"+
		"The ID of an API key is the SHA-256 hash of the key, so that the ID does not reveal it. To import an API "+
		"key, use the key itself as the ID.")
}

type ApiKeyArgs struct { //nolint:revive // The name is the schema's token
	Username string `pulumi:"username" provider:"replaceOnChanges" sensu:"username"`
}

func (k *ApiKeyArgs) Annotate(a infer.Annotator) {
	a.Describe(&k.Username, "The user that the key authenticates as. Changing it replaces the key.")
}

type ApiKeyState struct { //nolint:revive // The name is the schema's token
	ApiKeyArgs
	Key       string `pulumi:"key" provider:"secret"`
	CreatedAt int    `pulumi:"createdAt"`
}

func (k *ApiKeyState) Annotate(a infer.Annotator) {
	a.Describe(&k.Key, "The API key.")
	a.Describe(&k.CreatedAt, "When Sensu created the key, in seconds since the Unix epoch.")
}

func apiKeyPath(key string) string { return "/api/core/v2/apikeys/" + url.PathEscape(key) }

func apiKeyID(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

type wireAPIKey struct {
	Metadata  wireMetadata `json:"metadata"`
	Username  string       `json:"username"`
	CreatedAt int          `json:"created_at"`
}

func (*ApiKey) Create(ctx context.Context, req infer.CreateRequest[ApiKeyArgs]) (
	infer.CreateResponse[ApiKeyState], error,
) {
	if req.DryRun {
		return infer.CreateResponse[ApiKeyState]{Output: ApiKeyState{ApiKeyArgs: req.Inputs}}, nil
	}
	c := infer.GetConfig[Config](ctx).client
	resp, err := c.do(ctx, http.MethodPost, "/api/core/v2/apikeys", toWire(req.Inputs))
	if err != nil {
		return infer.CreateResponse[ApiKeyState]{}, err
	}
	key := path.Base(resp.header.Get("Location"))
	if key == "" || key == "." || key == "/" {
		return infer.CreateResponse[ApiKeyState]{}, errors.New("sensu did not return the new API key")
	}
	var k wireAPIKey
	if err := c.getJSON(ctx, apiKeyPath(key), &k); err != nil {
		return infer.CreateResponse[ApiKeyState]{}, err
	}
	return infer.CreateResponse[ApiKeyState]{
		ID:     apiKeyID(key),
		Output: ApiKeyState{ApiKeyArgs: req.Inputs, Key: key, CreatedAt: k.CreatedAt},
	}, nil
}

func (*ApiKey) Read(ctx context.Context, req infer.ReadRequest[ApiKeyArgs, ApiKeyState]) (
	infer.ReadResponse[ApiKeyArgs, ApiKeyState], error,
) {
	// An import has the key as its ID, and no state
	key := req.State.Key
	if key == "" {
		key = req.ID
	} else if apiKeyID(key) != req.ID {
		return infer.ReadResponse[ApiKeyArgs, ApiKeyState]{}, fmt.Errorf("the ID %q is not the hash of the key", req.ID)
	}
	var k wireAPIKey
	err := infer.GetConfig[Config](ctx).client.getJSON(ctx, apiKeyPath(key), &k)
	if isNotFound(err) {
		return infer.ReadResponse[ApiKeyArgs, ApiKeyState]{}, nil
	}
	if err != nil {
		return infer.ReadResponse[ApiKeyArgs, ApiKeyState]{}, err
	}
	args := ApiKeyArgs{Username: k.Username}
	return infer.ReadResponse[ApiKeyArgs, ApiKeyState]{
		ID:     apiKeyID(key),
		Inputs: args,
		State:  ApiKeyState{ApiKeyArgs: args, Key: key, CreatedAt: k.CreatedAt},
	}, nil
}

func (*ApiKey) Delete(ctx context.Context, req infer.DeleteRequest[ApiKeyState]) (infer.DeleteResponse, error) {
	c := infer.GetConfig[Config](ctx).client
	return infer.DeleteResponse{}, c.deleteIgnoringNotFound(ctx, apiKeyPath(req.State.Key))
}

// Tessen is the Tessen configuration of Sensu, the core/v2 TessenConfig.
type Tessen struct{}

func (t *Tessen) Annotate(a infer.Annotator) {
	a.Describe(&t, "Tessen sends anonymous data about the use of Sensu to Sensu Inc. There is one Tessen "+
		"configuration, so a stack should have at most one of this resource. Deleting it opts in again, which is "+
		"Sensu's default.\n\nThe ID is tessen.")
}

type TessenArgs struct {
	OptOut bool `pulumi:"optOut" sensu:"opt_out"`
}

func (t *TessenArgs) Annotate(a infer.Annotator) {
	a.Describe(&t.OptOut, "Whether to stop sending data.")
}

const tessenPath = "/api/core/v2/tessen"

// tessenBody is the body of a PUT, which needs opt_out even when it is false.
func tessenBody(t TessenArgs) map[string]any { return map[string]any{"opt_out": t.OptOut} }

func (*Tessen) Create(ctx context.Context, req infer.CreateRequest[TessenArgs]) (
	infer.CreateResponse[TessenArgs], error,
) {
	resp := infer.CreateResponse[TessenArgs]{ID: "tessen", Output: req.Inputs}
	if req.DryRun {
		return resp, nil
	}
	_, err := infer.GetConfig[Config](ctx).client.do(ctx, http.MethodPut, tessenPath, tessenBody(req.Inputs))
	return resp, err
}

func (*Tessen) Update(ctx context.Context, req infer.UpdateRequest[TessenArgs, TessenArgs]) (
	infer.UpdateResponse[TessenArgs], error,
) {
	resp := infer.UpdateResponse[TessenArgs]{Output: req.Inputs}
	if req.DryRun {
		return resp, nil
	}
	_, err := infer.GetConfig[Config](ctx).client.do(ctx, http.MethodPut, tessenPath, tessenBody(req.Inputs))
	return resp, err
}

func (*Tessen) Read(ctx context.Context, req infer.ReadRequest[TessenArgs, TessenArgs]) (
	infer.ReadResponse[TessenArgs, TessenArgs], error,
) {
	var t TessenArgs
	if err := infer.GetConfig[Config](ctx).client.getWire(ctx, tessenPath, &t); err != nil {
		return infer.ReadResponse[TessenArgs, TessenArgs]{}, err
	}
	return infer.ReadResponse[TessenArgs, TessenArgs]{ID: "tessen", Inputs: t, State: t}, nil
}

func (*Tessen) Delete(ctx context.Context, _ infer.DeleteRequest[TessenArgs]) (infer.DeleteResponse, error) {
	_, err := infer.GetConfig[Config](ctx).client.do(ctx, http.MethodPut, tessenPath, tessenBody(TessenArgs{}))
	return infer.DeleteResponse{}, err
}

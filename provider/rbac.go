package provider

import "github.com/pulumi/pulumi-go-provider/infer"

// Rule allows verbs on types of resources.
type Rule struct {
	Verbs         []string `pulumi:"verbs" sensu:"verbs"`
	Resources     []string `pulumi:"resources" sensu:"resources"`
	ResourceNames []string `pulumi:"resourceNames,optional" sensu:"resource_names"`
}

func (r *Rule) Annotate(a infer.Annotator) {
	a.Describe(&r.Verbs, "The verbs that the rule allows: get, list, create, update and delete, or * for all.")
	a.Describe(&r.Resources, "The types of resources, such as checks or handlers, or * for all.")
	a.Describe(&r.ResourceNames, "The names of the resources. All resources of the types if it is not set.")
}

// RoleRef refers to the role of a binding.
type RoleRef struct {
	Type string `pulumi:"type" sensu:"type"`
	Name string `pulumi:"name" sensu:"name"`
}

func (r *RoleRef) Annotate(a infer.Annotator) {
	a.Describe(&r.Type, "Role or ClusterRole.")
	a.Describe(&r.Name, "The name of the role.")
}

// Subject is a user or group that a binding gives a role to.
type Subject struct {
	Type string `pulumi:"type" sensu:"type"`
	Name string `pulumi:"name" sensu:"name"`
}

func (s *Subject) Annotate(a infer.Annotator) {
	a.Describe(&s.Type, "User or Group.")
	a.Describe(&s.Name, "The name of the user or group.")
}

// Role is a Sensu role, the core/v2 Role.
type Role struct {
	base[RoleArgs, *RoleArgs]
}

func (r *Role) Annotate(a infer.Annotator) {
	a.Describe(&r, "A role allows actions on the resources of one namespace. A role binding gives it to users and "+
		"groups.\n\nThe ID of a role is namespace/name.")
}

type RoleArgs struct {
	Metadata
	Rules []Rule `pulumi:"rules" sensu:"rules"`
}

func (*RoleArgs) kind() kind {
	return kind{apiVersion: "core/v2", typeName: "Role", plural: "roles", namespaced: true}
}

func (r *RoleArgs) Annotate(a infer.Annotator) {
	a.Describe(&r.Rules, "The actions that the role allows.")
}

// ClusterRole is a Sensu cluster role, the core/v2 ClusterRole.
type ClusterRole struct {
	base[ClusterRoleArgs, *ClusterRoleArgs]
}

func (r *ClusterRole) Annotate(a infer.Annotator) {
	a.Describe(&r, "A cluster role allows actions on resources in all namespaces, and on resources that do not "+
		"belong to a namespace. A cluster role binding gives it to users and groups in all namespaces, and a role "+
		"binding in one namespace.\n\nThe ID of a cluster role is its name.")
}

type ClusterRoleArgs struct {
	ClusterMetadata
	Rules []Rule `pulumi:"rules" sensu:"rules"`
}

func (*ClusterRoleArgs) kind() kind {
	return kind{apiVersion: "core/v2", typeName: "ClusterRole", plural: "clusterroles"}
}

func (r *ClusterRoleArgs) Annotate(a infer.Annotator) {
	a.Describe(&r.Rules, "The actions that the cluster role allows.")
}

// RoleBinding is a Sensu role binding, the core/v2 RoleBinding.
type RoleBinding struct {
	base[RoleBindingArgs, *RoleBindingArgs]
}

func (r *RoleBinding) Annotate(a infer.Annotator) {
	a.Describe(&r, "A role binding gives a role, or a cluster role, to users and groups in one namespace.\n\n"+
		"The ID of a role binding is namespace/name.")
}

type RoleBindingArgs struct {
	Metadata
	RoleRef  RoleRef   `pulumi:"roleRef" sensu:"role_ref"`
	Subjects []Subject `pulumi:"subjects" sensu:"subjects"`
}

func (*RoleBindingArgs) kind() kind {
	return kind{apiVersion: "core/v2", typeName: "RoleBinding", plural: "rolebindings", namespaced: true}
}

func (r *RoleBindingArgs) Annotate(a infer.Annotator) {
	a.Describe(&r.RoleRef, "The role or cluster role to give.")
	a.Describe(&r.Subjects, "The users and groups to give it to.")
}

// ClusterRoleBinding is a Sensu cluster role binding, the core/v2 ClusterRoleBinding.
type ClusterRoleBinding struct {
	base[ClusterRoleBindingArgs, *ClusterRoleBindingArgs]
}

func (r *ClusterRoleBinding) Annotate(a infer.Annotator) {
	a.Describe(&r, "A cluster role binding gives a cluster role to users and groups in all namespaces.\n\n"+
		"The ID of a cluster role binding is its name.")
}

type ClusterRoleBindingArgs struct {
	ClusterMetadata
	RoleRef  RoleRef   `pulumi:"roleRef" sensu:"role_ref"`
	Subjects []Subject `pulumi:"subjects" sensu:"subjects"`
}

func (*ClusterRoleBindingArgs) kind() kind {
	return kind{apiVersion: "core/v2", typeName: "ClusterRoleBinding", plural: "clusterrolebindings"}
}

func (r *ClusterRoleBindingArgs) Annotate(a infer.Annotator) {
	a.Describe(&r.RoleRef, "The cluster role to give, with type ClusterRole.")
	a.Describe(&r.Subjects, "The users and groups to give it to.")
}

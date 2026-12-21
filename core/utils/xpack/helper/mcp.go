package helper

import (
	"strconv"

	"github.com/qq563778000-lgtm/zhi-ops/core/app/auth"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/repo"
	"github.com/qq563778000-lgtm/zhi-ops/core/buserr"
	"github.com/qq563778000-lgtm/zhi-ops/core/global"
	"github.com/qq563778000-lgtm/zhi-ops/core/init/session/psession"
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/rbac"
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/xpack/providers"
)

var _ providers.MCPNodeProvider = (*authHelper)(nil)

func resolveMCPOwnerPrincipal(owner auth.APIKeyOwner) rbac.Principal {
	if owner.IsSuperAdmin || owner.ID == psession.SuperAdminSessionUserID || owner.ID == "" {
		return rbac.BuildPrincipal(owner.ID, owner.Name, rbac.RoleSuperAdmin, true, true, nil, nil)
	}
	if p, ok := auth.ResolvePrincipalFromSession(psession.SessionUser{
		ID:   owner.ID,
		Name: owner.Name,
	}); ok {
		return p
	}
	return rbac.BuildPrincipal(owner.ID, owner.Name, rbac.RoleAuditor, false, false, nil, nil)
}

func (a *authHelper) ResolveMCPNode(owner auth.APIKeyOwner, id string) (providers.MCPNode, error) {
	resolvedOwner, err := a.ResolveAPIKeyOwner(nil, owner.Type, owner.ID)
	if err != nil {
		return providers.MCPNode{}, err
	}
	principal := resolveMCPOwnerPrincipal(resolvedOwner)

	if id == "local" {
		if !principal.CanAccessNode("local", 0) {
			return providers.MCPNode{}, buserr.New("ErrRBAC")
		}
		return providers.MCPNode{ID: "local", Name: "local", Status: "Healthy", IsLocal: true}, nil
	}

	nodeID, parseErr := strconv.ParseUint(id, 10, 64)
	if parseErr != nil || nodeID == 0 || global.DB == nil {
		return providers.MCPNode{}, buserr.New("ErrNoSuchNode")
	}
	node, dbErr := repo.NewINodeRepo().Get(repo.WithByID(uint(nodeID)))
	if dbErr != nil || node.ID == 0 {
		return providers.MCPNode{}, buserr.New("ErrNoSuchNode")
	}
	if !principal.CanAccessNode(node.Name, node.GroupID) {
		return providers.MCPNode{}, buserr.New("ErrRBAC")
	}
	status := node.Status
	if status == "" {
		status = "Unknown"
	}
	return providers.MCPNode{
		ID:      strconv.FormatUint(uint64(node.ID), 10),
		Name:    node.Name,
		Status:  status,
		IsLocal: false,
	}, nil
}

func (a *authHelper) ListMCPNodes(owner auth.APIKeyOwner) ([]providers.MCPNode, error) {
	resolvedOwner, err := a.ResolveAPIKeyOwner(nil, owner.Type, owner.ID)
	if err != nil {
		return nil, err
	}
	principal := resolveMCPOwnerPrincipal(resolvedOwner)

	result := make([]providers.MCPNode, 0, 4)
	if principal.CanAccessNode("local", 0) {
		result = append(result, providers.MCPNode{ID: "local", Name: "local", Status: "Healthy", IsLocal: true})
	}
	if global.DB != nil {
		if nodes, nErr := repo.NewINodeRepo().GetList(repo.WithNodeFavoriteDesc()); nErr == nil {
			for _, n := range nodes {
				if !principal.CanAccessNode(n.Name, n.GroupID) {
					continue
				}
				status := n.Status
				if status == "" {
					status = "Unknown"
				}
				result = append(result, providers.MCPNode{
					ID:      strconv.FormatUint(uint64(n.ID), 10),
					Name:    n.Name,
					Status:  status,
					IsLocal: false,
				})
			}
		}
	}
	return result, nil
}

package menutree

import (
	"testing"

	"github.com/qq563778000-lgtm/zhi-ops/core/app/dto"
)

func TestReconcileHideMenuIntegrityStripsXpackPreservesOpsMenus(t *testing.T) {
	menus := []dto.ShowMenu{
		{
			ID:     "2",
			Title:  "menu.website",
			Label:  "Website-Menu",
			Path:   "/websites",
			IsShow: true,
			Children: []dto.ShowMenu{
				{ID: "21", Title: "menu.website", Label: "Website", Path: "/websites", IsShow: true},
				{ID: "22", Title: "menu.ssl", Label: "SSL", Path: "/websites/ssl", IsShow: true},
				{ID: "23", Title: "menu.runtime", Label: "Runtime", Path: "/websites/runtimes/php", IsShow: true},
			},
		},
		{
			ID:     "7",
			Title:  "menu.system",
			Label:  "System-Menu",
			Path:   "/hosts/files",
			IsShow: true,
		},
		{
			ID:     "11",
			Title:  "xpack.menu",
			Label:  "Xpack-Menu",
			IsShow: true,
			Children: []dto.ShowMenu{
				{ID: "118", Title: "xpack.app.app", Label: "XApp", Path: "/xpack/app", IsShow: true},
				{ID: "119", Title: "xpack.upage", Label: "Upage", Path: "/xpack/upage", IsShow: true},
			},
		},
	}

	got, changed := ReconcileHideMenuIntegrity(menus, nil)
	if !changed {
		t.Fatalf("expected ReconcileHideMenuIntegrity to report changes")
	}

	var hasWebsite, hasNetwork, hasXpack bool
	for _, m := range got {
		if m.ID == "2" && m.Label == "Website-Menu" {
			hasWebsite = len(m.Children) == 3
		}
		if m.ID == "7" && m.Label == "System-Menu" {
			for _, child := range m.Children {
				if child.ID == "78" && child.Label == "NetworkManage" {
					hasNetwork = true
				}
			}
		}
		if m.ID == "11" || m.Label == "Xpack-Menu" || m.Label == "XApp" || m.Label == "Upage" {
			hasXpack = true
		}
	}

	if !hasWebsite {
		t.Fatalf("expected Website-Menu with Website/SSL/Runtime children to be preserved")
	}
	if !hasNetwork {
		t.Fatalf("expected NetworkManage under System-Menu to be ensured")
	}
	if hasXpack {
		t.Fatalf("expected Xpack-Menu, XApp, and Upage to be stripped")
	}
}

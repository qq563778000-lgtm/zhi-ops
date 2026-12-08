package service

import (
	"testing"

	"github.com/qq563778000-lgtm/zhi-ops/agent/app/dto"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/task"
	"github.com/qq563778000-lgtm/zhi-ops/agent/global"
)

func TestRewriteAppRepoURL(t *testing.T) {
	defaultIcon := global.DefaultAppRepoURL + "/dev/apps/nginx/logo.png"
	defaultPkg := global.DefaultAppRepoURL + "/dev/apps/nginx/1.24/nginx-1.24.tar.gz"
	mirrorIcon := global.MirrorAppRepoURL + "/dev/apps/nginx/logo.png"
	thirdPartyIcon := "https://cdn.example.com/nginx/logo.png"

	t.Cleanup(global.ResetActiveAppRepoURL)

	t.Run("default repo keeps original urls", func(t *testing.T) {
		global.ResetActiveAppRepoURL()
		t.Setenv("ZHIOPS_APP_REPO_URL", "")
		if got := rewriteAppRepoURL(defaultIcon); got != defaultIcon {
			t.Fatalf("got %q, want %q", got, defaultIcon)
		}
		if got := rewriteAppRepoURL(thirdPartyIcon); got != thirdPartyIcon {
			t.Fatalf("got %q, want %q", got, thirdPartyIcon)
		}
		candidates := global.AppRepoCandidates()
		if len(candidates) != 2 || candidates[0] != global.DefaultAppRepoURL || candidates[1] != global.MirrorAppRepoURL {
			t.Fatalf("unexpected default candidates: %#v", candidates)
		}
	})

	t.Run("active mirror rewrites default prefix and orders mirror first", func(t *testing.T) {
		global.ResetActiveAppRepoURL()
		t.Setenv("ZHIOPS_APP_REPO_URL", "")
		markActiveAppRepoFromURL(mirrorIcon)
		if got := global.AppRepoURL(); got != global.MirrorAppRepoURL {
			t.Fatalf("active repo = %q, want %q", got, global.MirrorAppRepoURL)
		}
		if got := rewriteAppRepoURL(defaultIcon); got != mirrorIcon {
			t.Fatalf("got %q, want %q", got, mirrorIcon)
		}
		reqURLs := appRepoRequestURLs(defaultPkg)
		wantFirst := global.MirrorAppRepoURL + "/dev/apps/nginx/1.24/nginx-1.24.tar.gz"
		if len(reqURLs) != 2 || reqURLs[0] != wantFirst || reqURLs[1] != defaultPkg {
			t.Fatalf("appRepoRequestURLs = %#v", reqURLs)
		}
	})

	t.Run("custom mirror rewrites both default and jsdelivr prefixes", func(t *testing.T) {
		global.ResetActiveAppRepoURL()
		iconSyncDB(t)
		t.Setenv("ZHIOPS_APP_REPO_URL", "https://mirror.example.com/appstore/")
		wantIcon := "https://mirror.example.com/appstore/dev/apps/nginx/logo.png"
		if got := rewriteAppRepoURL(defaultIcon); got != wantIcon {
			t.Fatalf("got %q, want %q", got, wantIcon)
		}
		if got := rewriteAppRepoURL(mirrorIcon); got != wantIcon {
			t.Fatalf("mirror prefix rewrite got %q, want %q", got, wantIcon)
		}
		if got := rewriteAppRepoURL(thirdPartyIcon); got != thirdPartyIcon {
			t.Fatalf("third-party URL changed: %q", got)
		}

		apps := getApps(
			[]model.App{{Key: "nginx"}},
			[]dto.AppDefine{{Icon: defaultIcon, AppProperty: dto.AppProperty{Key: "nginx", Type: "website"}}},
			"2.4.0",
			&task.Task{Logger: global.LOG},
		)
		if apps["nginx"].Icon != wantIcon {
			t.Fatalf("getApps icon = %q, want %q", apps["nginx"].Icon, wantIcon)
		}

		gotPkg, err := appDownloadURL(defaultPkg, "42")
		wantPkg := "https://mirror.example.com/appstore/dev/apps/nginx/1.24/nginx-1.24.tar.gz?v=42"
		if err != nil || gotPkg != wantPkg {
			t.Fatalf("appDownloadURL = %q, %v; want %q", gotPkg, err, wantPkg)
		}
	})
}

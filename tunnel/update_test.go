package tunnel

import (
	"testing"

	C "github.com/metacubex/mihomo/constant"
	P "github.com/metacubex/mihomo/constant/provider"
)

func TestUpdateReturnsPreviousSnapshot(t *testing.T) {
	proxies, providers := UpdateProxies(map[string]C.Proxy{"first": nil}, map[string]P.ProxyProvider{"first": nil})
	defer UpdateProxies(proxies, providers)
	rules, subs, sources := UpdateRules([]C.Rule{nil}, map[string][]C.Rule{"first": nil}, map[string]P.RuleProvider{"first": nil})
	defer UpdateRules(rules, subs, sources)
	oldProxies, oldProviders := UpdateProxies(nil, nil)
	oldRules, oldSubs, oldSources := UpdateRules(nil, nil, nil)
	if len(oldProxies) != 1 || len(oldProviders) != 1 || len(oldRules) != 1 || len(oldSubs) != 1 || len(oldSources) != 1 {
		t.Fatal("previous snapshot lost on reload")
	}
	if Proxies() != nil || Providers() != nil || Rules() != nil || RuleProviders() != nil {
		t.Fatal("stale snapshot after reload")
	}
}

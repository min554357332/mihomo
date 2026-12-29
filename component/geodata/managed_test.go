package geodata

import (
	"strings"
	"testing"

	"github.com/metacubex/mihomo/common/atomic"
)

func TestManagedFilesDisabled(t *testing.T) {
	if _, ok := managed.LoadOk(); ok {
		t.Fatal("managed mode enabled by default")
	}
	site, ip := GeoSiteEnable(), GeoIpEnable()
	defer func() {
		managed = atomic.TypedValue[managedFiles]{}
		geoSiteEnable.Store(site)
		geoIpEnable.Store(ip)
	}()
	SetManagedGeoFiles(false, false)
	for name, initFile := range map[string]func() error{"site": InitGeoSite, "ip": InitGeoIP, "asn": InitASN} {
		if err := initFile(); err == nil || !strings.Contains(err.Error(), localFileError) {
			t.Errorf("%s: expected unavailable local resource, got %v", name, err)
		}
	}
}

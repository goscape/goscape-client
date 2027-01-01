//go:build !js

package client

import (
	"github.com/zsrv/goscape-client/pkg/jagex2/client/sign/signlink"
	"github.com/zsrv/goscape-client/pkg/jagex2/io/ondemand"
)

// newOnDemandCache opens the on-disk main_file_cache store in the native cache
// directory (signlink.FindCacheDir, e.g. /tmp/.file_store_32). A nil return
// (open failure) leaves OnDemand cache-less, exactly as Java tolerates a null
// signlink.cache_dat.
func newOnDemandCache() ondemand.Cache {
	return openFileStreamCache(signlink.FindCacheDir())
}

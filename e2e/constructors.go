package e2e

import (
	"github.com/yourheropaul/proxy-demo/stdlib/proxytest"
	"github.com/yourheropaul/proxy-demo/stdlib/test"
)

func RegisterConstructors(runner *test.Runner) {
	runner.RegisterConstructors(
		proxytest.NewDocsFileStore,
		proxytest.NewProxyOrigins,
	)
}

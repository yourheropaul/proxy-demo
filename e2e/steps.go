package e2e

import (
	"fmt"
	"net/http"

	"github.com/yourheropaul/proxy-demo/services/proxy"
	"github.com/yourheropaul/proxy-demo/stdlib/proxytest"
	"github.com/yourheropaul/proxy-demo/stdlib/test"
)

func RegisterSteps(runner *test.Runner) {
	runner.Given(`I have started a proxy server with config "(.+)"`, iHaveStartedAProxyServerWithConfigX)
	runner.When(`I configure a proxy server with config "(.+)"`, iHaveStartedAProxyServerWithConfigX)
	runner.When(`I make a GET request to "(.+)"`, iMakeAGETRequestTo)
	runner.Then(`I should see the (GET|POST) response from the "(.+)" origin on path "(.+)"`, iShouldSeeTheResponseFromOriginXOnPathY)
	runner.Then("the proxy should run without errors", theProxyShouldRunWithoutErrors)
	runner.Then("the response should be cached by the proxy", theResponseShouldBeCachedByTheProxy)
	runner.Then("I should see a proxy login screen", iShouldSeeAProxyLoginScreen)
}

func iHaveStartedAProxyServerWithConfigX(
	log test.Logger,
	args test.StepArguments,
	fileStore proxytest.FileStore,
	origins proxytest.ProxyOrigins,
) (*proxytest.ProxyServer, error) {
	log.Logf("starting proxy wth config %v", args)
	config, err := proxytest.EnsureOriginsForProxyConfig(fileStore, origins, args[0])
	if err != nil {
		return nil, err
	}

	return proxytest.NewProxyServerWithConfigString(WrapLogger(log, "proxy server"), config)
}

func iMakeAGETRequestTo(
	log test.Logger,
	args test.StepArguments,
	proxy *proxytest.ProxyServer,
) (*http.Response, error) {
	return http.Get(proxy.URL + args[0])
}

func iShouldSeeTheResponseFromOriginXOnPathY(
	log test.Logger,
	args test.StepArguments,
	resp *http.Response,
	origins proxytest.ProxyOrigins,
) error {
	method, originName, path := args[0], args[1], args[2]
	if !origins.Exists(originName) {
		return fmt.Errorf("no origin named '%s", originName)
	}

	return origins[originName].VerifyResponse(method, path, resp)
}

func theProxyShouldRunWithoutErrors() {}

func theResponseShouldBeCachedByTheProxy(resp *http.Response) error {
	header := resp.Header.Get(proxy.HeaderYHPOriginCacheStatus)
	if header == "" {
		return fmt.Errorf("no cache header present")
	}
	return nil
}

func iShouldSeeAProxyLoginScreen(log test.Logger, resp *http.Response) error {
	// This is insufficient. See https://github.com/yourheropaul/proxy-demo/issues/21
	if resp.StatusCode != http.StatusUnauthorized {
		return fmt.Errorf("expected HTTP 401, got %d", resp.StatusCode)
	}

	return nil
}

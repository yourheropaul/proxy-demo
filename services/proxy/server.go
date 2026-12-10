package proxy

import (
	"context"
	"math"
	"regexp"
	"strings"

	"github.com/yourheropaul/proxy-demo/stdlib/log"
	"github.com/yourheropaul/proxy-demo/stdlib/server"
)

func ApplyConfig(logger log.Logger, router *server.HTTPRouter, cfg *Config) {
	httpCachemanager, err := NewHTTPCacheManager(cfg.KeyValueStores)
	if err != nil {
		logger.Errorf("updateConfig: failed to create HTTP cache manager: %s", err.Error())
		return
	}

	tokenGeneratorManager, err := NewTokenGeneratorManager(cfg.TokenGenerators)
	if err != nil {
		logger.Errorf("updateConfig: failed to create HTTP cache manager: %s", err.Error())
		return
	}

	emailSenderManager, err := NewEmailSenderManager(cfg.EmailSenders)
	if err != nil {
		logger.Errorf("updateConfig: failed to create email sender manager: %s", err.Error())
		return
	}

	accessGroupManager, err := NewAccessGroupManager(cfg.AccessGroups)
	if err != nil {
		logger.Errorf("updateConfig: failed to create access list manager: %s", err.Error())
		return
	}

	authMethods, err := NewAuthMethodManager(
		cfg.AuthMethods,
		tokenGeneratorManager,
		emailSenderManager,
		accessGroupManager,
	)
	if err != nil {
		logger.Errorf("updateConfig: failed to create auth method manager: %s", err.Error())
		return
	}

	router.Reset()

	for _, a := range authMethods {
		router.Handle(
			"GET",
			a.LoginURLDefinition(),
			server.HandleHTTP(
				AuthMethodLoginHandler(a),
			),
		)
	}

	for _, proxy := range cfg.Proxy.Websockets {
		router.Handle(
			"GET",
			proxy.Path,
			server.HandleWebsocketReverseProxy(makeURLResolver(proxy.Origin)),
		)
	}

	for _, p := range cfg.Proxy.HTTP {
		handler := server.HandleReverseProxy(makeURLResolver(p.Origin))

		if p.Cache.KeyValueStoreID != "" {
			gs, err := httpCachemanager.Entry(p.Cache.KeyValueStoreID)
			switch err {
			case nil:
				handler = CacheMiddleware(
					gs,
					int(math.Floor(p.Cache.TTL.Seconds())),
					handler,
				)

			default:
				logger.Errorf("can't create cache for %s: %s", p.Match, err.Error())
			}
		}

		if p.AuthMethod != "" {
			am, err := authMethods.Entry(p.AuthMethod)
			switch err {
			case nil:
				handler = AuthMethodMiddleware(am, handler)
				p.Methods = append(p.Methods, "POST")

			default:
				logger.Errorf("can't create auth method for %s: %s", p.Match, err.Error())
			}
		}

		router.Handle(
			strings.Join(p.Methods, "|"),
			p.Match,
			handler,
		)
	}

}

type handlerArgs struct {
	Args map[string]string `mapstructure:",remain"`
}

var tokenMatcher = regexp.MustCompile(`\{([^}]+)\}`)

func makeURLResolver(origin string) func(_ context.Context, args handlerArgs) (path string, err error) {
	return func(_ context.Context, args handlerArgs) (path string, err error) {
		return tokenMatcher.ReplaceAllStringFunc(
			origin,
			func(i string) string {
				return args.Args[strings.Trim(i, "{}")]
			},
		), nil
	}
}

# Caching web requests

Any endpoint can be cached to a [key-value store](key-value-stores) for an arbitrary amount of time.

Using the basic origin description:

```yaml title="basic-origin.yaml"
--8<-- "docs/proxy/configs/basic-origin.yaml"
```

a cached proxy configuration can be formulated:

```yaml title="cached-domain-proxy.yaml"
--8<-- "docs/proxy/configs/cached-domain-proxy.yaml"
```

which caches all requests for 300 seconds.

!!! tip "Time notation"

    The configuration takes an unsigned duration string conforming to the [Go duration specification](https://pkg.go.dev/time#ParseDuration).

    > A duration string is a possibly signed sequence of decimal numbers, each with optional fraction and a unit suffix, such as "300ms", "1.5h" or "2h45m".  Valid time units are "ns", "us" (or "µs"), "ms", "s", "m", "h".

```gherkin title="User story: Proxy a whole domain with cache"
Example: Domain proxy with cache
	Given I have started a proxy server with config "cached-domain-proxy.yaml"
	When I make a GET request to "/users/123"
	Then I should see the GET response from the "basic" origin on path "/users/123"
	And the response should be cached by the proxy
```

# Key-value stores

The proxy can be configured to persist data in a key-value store. There are two modes of operation:

1. `memory`: data are stored in memory, on a single instance
2. `redis`: data are stored in a Redis instance or cluster, which may be shared between proxy instances

## Memory storage

```yaml title="proxy.yaml"
--8<-- "docs/proxy/configs/memory-key-value-proxy.yaml"
```

```gherkin title="User story: in-memory key-value storage"
Example: Configure in-memory key-value storage
	When I configure a proxy server with config "memory-key-value-proxy.yaml"
	Then the proxy should run without errors
```

## Redis storage

```yaml title="proxy.yaml"
--8<-- "docs/proxy/configs/redis-key-value-proxy.yaml"
```

```gherkin title="User story: Redis key-value storage"
Example: Configure redis key-value storage
	When I configure a proxy server with config "redis-key-value-proxy.yaml"
	Then the proxy should run without errors
```

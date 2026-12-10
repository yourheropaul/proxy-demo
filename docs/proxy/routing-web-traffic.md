# Routing web traffic

At its most basic, the proxy can be configured to route traffic from one server to another. The routing is opaque, in that end-users are not aware of the proxy. Those users are considered to be in 'front' of the router, and proxied servers (called `origins`) are 'behind' it.

## An example origin web server

A really basic origin server could be described like this:

```yaml title="basic-origin.yaml"
--8<-- "docs/proxy/configs/basic-origin.yaml"
```

This is a little more basic than we'd expect to see in the real world. It has two endpoints:

1. `/`, the root, with a traditional greeting
2. `/users/123`, a fixed URL to represent a REST API or something similar

## Proxy only the root of a server

Given a config file like this:

```yaml title="root-only-proxy.yaml"
--8<-- "docs/proxy/configs/root-only-proxy.yaml"
```

the proxy will serve the `Hello world` root (`/`) path from the origin. Other paths, like `/users/123`, won't be proxied, and will result in 404 error from the proxy server itself.

```gherkin title="User story: Proxy only the root"
Example: Proxy only the root
	Given I have started a proxy server with config "root-only-proxy.yaml"
	When I make a GET request to "/"
	Then I should see the GET response from the "basic" origin on path "/"
```

## Proxy all or part of a domain

Given a config file like this:

```yaml title="domain-proxy.yaml"
--8<-- "docs/proxy/configs/domain-proxy.yaml"
```

The proxy should serve all paths on the origin.

```gherkin title="User story: Proxy a whole domain"
Example: Domain proxy
	Given I have started a proxy server with config "domain-proxy.yaml"
	When I make a GET request to "/users/123"
	Then I should see the GET response from the "basic" origin on path "/users/123"
```

### Path interpolation variables

The `match` definition above includes a `{path...}` variable, and the origin includes two interpolation variables, `{path}` and `{query}`.

`{path}` is a convention; the variable name could be anything. For example:

```yaml title="proxy.yaml"
proxy:
  http:
    - methods: [GET]
      match: /{my-var...}
      origin: http://origin.from.basic-origin.yaml/{my-var}{query}
```

will do the same thing.

The ellipsis (`...`) indicates that the match should include anything beyond the variable, like the rest of the path.

`{query}`, on the other hand, is a system-defined variable. It's used to pass any URL queries (`?a=1`, etc) to the origin.

### Path regular expressions

Path definitions can use regular expression syntax. For example,

```yaml title="regexp-proxy.yaml"
--8<-- "docs/proxy/configs/regexp-proxy.yaml"
```

will match on requests to:

- `/users/123`
- `/user/123`
- `/profiles/123`, and
- `/profile/123`

## Mount an origin on a proxy subpath

It's possible to proxy on a subpath. For example, `mydomain.com/other` might serve `otherdomain.com` as if it were the root.

Example config:

```yaml title="subpath-proxy.yaml"
--8<-- "docs/proxy/configs/subpath-proxy.yaml"
```

!!! tip "Regexp subpath "

    Notice that the match above is `/my-path/?{path...}`, not `/my-path/{path...}` (without the `?`). With a greedy subpath match that also needs to match the root, the proxy can't know if the trailing `/` is required or not. To work around that we use a regular expression &mdash; either include a `/` or don't.

```gherkin title="User stories: Proxy on a subpath"
Example: Subpath root
	Given I have started a proxy server with config "subpath-proxy.yaml"
	When I make a GET request to "/my-path"
	Then I should see the GET response from the "basic" origin on path "/"

Example: Subpath greedy match
	Given I have started a proxy server with config "subpath-proxy.yaml"
	When I make a GET request to "/my-path/users/123"
	Then I should see the GET response from the "basic" origin on path "/users/123"
```

## Rewriting paths

Consider an origin that serves user comments:

```yaml title="comments-origin.yaml"
--8<-- "docs/proxy/configs/comments-origin.yaml"
```

With the proxy in front of the origin, we don't have to keep the same path structure. The config:

```yaml title="comments-proxy.yaml"
--8<-- "docs/proxy/configs/comments-proxy.yaml"
```

matches `/comments/123` to ` /users/123/comments`.

```gherkin title="User stories: rewriting paths"
Example: Subpath root
	Given I have started a proxy server with config "comments-proxy.yaml"
	When I make a GET request to "/comments/123"
	Then I should see the GET response from the "comments" origin on path "/users/123/comments"
```

# YHP HTTP proxy demo

## Overview

This is a demo of an HTTP proxy (think [HAProxy](https://www.haproxy.org/) with client-specific features) rudely extracted from an old and now-unused client repository. The intention here is to demo some code and explain its value.

## Context

The proxy was intended to be used to serve various HTTP experiences in a hosting company. Lots of different people would be building all sorts of things, and the documentation you're reading would be an internal resource that explains how the proxy is used and how to configure it.

Many proxy features have been removed for this demo, leaving a skeleton of the application. That's okay; there's enough to be interesting.

## How to use this repository

### See the demo

It should be possible to run `make demo` and then view the server at http://localhost:8001.

Note that the proxy itself, its documentation website, and the 'try-it-out' server all need to run, so I've crowbar'd in process-compose.

### Run the tests

`make test` runs boring unit tests; `make e2e` runs the much more interesting end-to-end tests.

## Code highlights

It should be noted that this code is almost a year old, and was written without any agentic assistance. Part of the reason I've selected it for this demo is because I chose to write it all by hand. Any clever features are purely accidental; any silly errors are my fault.

### The proxy itself

... won't change how you think about the world. It live reloads, uses the dependency inversion principle nicely, and its HTTP servers are reasonably graceful. The documentation explains how it works.

### The end-to-end test runner

... is quite good. It's a Gherkin-style (Given/When/Then) executor that uses type reflection at the Go level to construct its application graphs.

What that means, practically, is that a step like `When I make a GET request to http://google.com` is mapped to a Go function like:

```go
func iMakeAGETRequestTo(
	log test.Logger,
	args test.StepArguments,
	proxy *proxytest.ProxyServer,
) (*http.Response, error) {
	return http.Get(proxy.URL + args[0])
}
```

which is executed by the test runner. The arguments to the function represent things in the runner context's world &mdash; in the example above, `log` and `args` are test meta-functionality, but `proxy` is an effective object that does things. 

If an argument doesn't exist yet in the graph, it will be created (unless there's some technical reason why it can't be -- maybe it's an interface and there's no way to know what the underlying type should be).

The step function may return any number of values and an optional `error` -- these values are added to the graph and are accessible to subsequent step functions, so graph composition becomes a fairly painless, functional affair.

All the tests are derived from user stories in the documentation (see below) which gives the application a pleasing and robust frame.

## Interesting features

### 'Try it out' links

Throughout the documentation there are `proxy.yaml` (that being the configuration scheme for the proxy) code blocks with 'Try it out' links beside them. These links actually work. They spin up a new proxy process and serve the configuration on a path, then open a new browser tab at the right address. This proved extremely useful for the internal teams who used the product.

### User stories

The documentation also features user stories, expressed as Gherkin-style examples. These are the product specification, and they power the end-to-end tests. `make e2e` uses them to assert the integrity of the application.

The value of this is that the end-user documentation, the test specification and the product description are all the same thing: a set of markdown files. If the documentation is changed without updating the test runner, the CI would report a problem because the tests will fail. If critical functionality changes without corresponding documentation, the tests will fail and a problem will be reported. This is a deliberate design decision.

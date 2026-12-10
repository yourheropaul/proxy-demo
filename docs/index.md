# What is this?

## Overview

This is a demo of an HTTP proxy (think [HAProxy](https://www.haproxy.org/) with client-specific features) rudely extracted from an old and now-unused client repository. The intention here is to demo some code and explain its value.

## Context

The proxy was intended to be used to serve various HTTP experiences in a hosting company. Lots of different people would be building all sorts of things, and the documentation you're reading would be an internal resource that explains how the proxy is used and how to configure it.

Many proxy features have been removed for this demo, leaving a skeleton of the application. That's okay; there's enough to be interesting.

## Interesting features

### 'Try it out' links

Throughout the documentation there are `proxy.yaml` (that being the configuration scheme for the proxy) code blocks with 'Try it out' links beside them. These links actually work. They spin up a new proxy process and serve the configuration on a path, then open a new browser tab at the right address. This proved extremely useful for the internal teams who used the product.

### User stories

The documentation also features user stories, expressed as Gherkin-style examples. These are the product specification, and they power the end-to-end tests. `make e2e` uses them to assert the integrity of the application.

The value of this is that the end-user documentation, the test specification and the product description are all the same thing: a set of markdown files. If the documentation is changed without updating the test runner, the CI would report a problem because the tests will fail. If critical functionality changes without corresponding documentation, the tests will fail and a problem will be reported. This is a deliberate design decision.

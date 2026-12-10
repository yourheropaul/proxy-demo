# Security and privacy

It's possible to restrict access to one or more matched routes to groups of users.

## High level example

In principle, the configuration for a private route looks like this:

```yaml title="proxy.yaml (fragment)"
proxy:
  http:
    - methods: [GET]
      match: /
      origin: http://origin-address
	  auth-method: some-auth-method
```

Here, `some-auth-method` is an `auth-method`, defined elsewhere in the configuration. All users will be required to authenticate before being able to view the path `/`.

## Defining an auth method

An auth method is composed of:

1. An `id` (for example, `some-auth-method`)
2. A type (currently only `email-confirmation` is supported, see below)
3. The name of an `email-sender` (required for `email-confirmation`)
4. The name of a `token-generator` (required for authentication)
5. The names of some `access-groups` (users with access permission).

An example might be:

```yaml title="proxy.yaml (fragment)"
auth-methods:
  - id: magic-link
    type: email-confirmation # This is the only supported type
    email-sender: mailgun
    token-generator: one-week
    access-groups: [yhp-engineers]
```

(`email-sender`, `token-generator` and `access-group`s are defined elsewhere in the configuration.)

### Email senders

These are identified by an `id` and have a `type`. The only supported type is `mailgun`, which requires a `from-name`, a `from-address` (email address) and an API key.

Example:

```yaml title="proxy.yaml (fragment)"
email-senders:
  - id: mailgun
    type: mailgun
    mailgun:
      from-name: Proxy
      from-address: proxy@yhp.services
      api-key: some-api-key
```

### Token generators

Upon gaining access, users are assigned a cryptographically signed and verifiable token that expires after some TTL duration.

In order to generate the token, a private ECDSA cryptographic key is required in PEM format. This should be kept secret.

A `ttl` is also required. This is the length of time that the token is valid for; after it expires, the user will need to get a new one.

!!! tip "Time notation"

    The configuration takes an unsigned duration string conforming to the [Go duration specification](https://pkg.go.dev/time#ParseDuration).

    > A duration string is a possibly signed sequence of decimal numbers, each with optional fraction and a unit suffix, such as "300ms", "1.5h" or "2h45m".  Valid time units are "ns", "us" (or "µs"), "ms", "s", "m", "h".

A complete example might look like this:

```yaml title="proxy.yaml (fragment)"
token-generators:
  - id: one-week
    ttl: 168h
    private_key: |
	  -----BEGIN EC PRIVATE KEY-----
      MIGkAgEBBDBpLDaaoC7Dy2OaW0xOHi+ereK6nRULWz0qY0kW8sfHf9yBybu5a8sd
      lL8sK8e8EICgBwYFK4EEACKhZANiAAT03K6aXX5yCmDmpYXQOFxTgPqyn/Cnj2xZ
      YoJ+06yimt6yzRm53dA1DK4XJwwRP9n15m8Db8advXRSd3ZtpUJjJ4KtF48SDR1J
      rgFh4126mMKmneQMlZlUxur+W4Mx3Pk=
      -----END EC PRIVATE KEY-----
```

### Access groups

This is a list of emails and email domains representing users with access to the resource.

Example configuration:

```yaml title="proxy.yaml (fragment)"
access-groups:
  - id: yhp-engineers
    individuals:
      - external@contractor.io
    domains:
      - yhp.tech
```

## Complete example

```yaml title="access-restricted-proxy.yaml"
--8<-- "docs/proxy/configs/access-restricted-proxy.yaml"
```

```gherkin title="User story: Access a private endpoint"
Example: Access a private endpoint
	Given I have started a proxy server with config "access-restricted-proxy.yaml"
	When I make a GET request to "/"
	Then I should see a proxy login screen
```

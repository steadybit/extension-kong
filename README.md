<img src="./logo.png" height="130" align="right" alt="Kong logo">

# Steadybit extension-kong

A [Steadybit](https://www.steadybit.com/) attack implementation to inject HTTP faults into [Kong API gateway](https://konghq.com/).

Learn about the capabilities of this extension in our [Reliability Hub](https://hub.steadybit.com/extension/com.steadybit.extension_kong).

## Prerequisites

- Kong needs to have the [request-termination](https://docs.konghq.com/hub/kong-inc/request-termination/#example-use-cases) plugin installed (typically
	installed by default).

## Configuration

| Environment Variable                                        | Helm value                              | Meaning                                                                                                                | required |
|-------------------------------------------------------------|-----------------------------------------|------------------------------------------------------------------------------------------------------------------------|----------|
| `STEADYBIT_EXTENSION_KONG_INSTANCE_<n>_NAME`                | `kong.name`                             | Name of the kong instance                                                                                              | yes      |
| `STEADYBIT_EXTENSION_KONG_INSTANCE_<n>_ORIGIN`              | `kong.origin`                           | Url of the kong admin interface                                                                                        | yes      |
| `STEADYBIT_EXTENSION_KONG_INSTANCE_<n>_HEADER_KEY`          | `kong.headerKey`                        | Optional header key to send to the Kong admin API. Typically used for authentication purposes.                         | no       |
| `STEADYBIT_EXTENSION_KONG_INSTANCE_<n>_HEADER_VALUE`        | `kong.headerValue`                      | Optional header value to send to the Kong admin API. Typically used for authentication purposes.                       | no       |
| `STEADYBIT_EXTENSION_DISCOVERY_ATTRIBUTES_EXCLUDES_SERVICE` | `discovery.attributes.excludes.service` | List of Target Attributes which will be excluded during discovery. Checked by key equality and supporting trailing "*" | no       |
| `STEADYBIT_EXTENSION_DISCOVERY_ATTRIBUTES_EXCLUDES_ROUTE`   | `discovery.attributes.excludes.route`   | List of Target Attributes which will be excluded during discovery. Checked by key equality and supporting trailing "*" | no       |
| `STEADYBIT_EXTENSION_INSECURE_SKIP_VERIFY`                  | `kong.insecureSkipVerify`               | Skip TLS certificate verification when connecting to the Kong admin API. Applies to all instances. See [Importing your own certificates](#importing-your-own-certificates). | no       |

Beyond the settings above, this extension supports the configuration common to all Steadybit
extensions:

- [extension-kit](https://github.com/steadybit/extension-kit#environment-variables) — HTTP and
  health ports, TLS and mutual TLS, unix domain socket, logging, and pprof.
- [Target Filtering](https://github.com/steadybit/discovery-kit/blob/main/docs/target-filtering.md) —
  stop the extension reporting targets you do not want.
- [Group Matching](https://github.com/steadybit/discovery-kit/blob/main/docs/target-enrichment.md#group-matching) —
  tag discovered targets with a group, so enrichment rules only match within it.

## Importing your own certificates

If your Kong admin API is served with a self-signed certificate, or one issued by a private CA, either trust the CA
(recommended) or skip certificate verification.

### Option 1: Mounting custom certificates

Store the CA certificate (`*.crt`) in a config map:

```shell
kubectl create configmap -n steadybit-agent kong-self-signed-ca --from-file=./self-signed-ca.crt
```

Then mount it and add it to the trusted certificate directories:

```yaml
extraVolumeMounts:
  - name: extra-certs
    mountPath: /etc/ssl/extra-certs
    readOnly: true
extraVolumes:
  - name: extra-certs
    configMap:
      name: kong-self-signed-ca
extraEnv:
  - name: SSL_CERT_DIR
    value: /etc/ssl/extra-certs:/etc/ssl/certs
```

### Option 2: Skipping certificate verification

Disables TLS certificate verification. Suitable for testing, not recommended for production.

```yaml
kong:
  insecureSkipVerify: true
```

## Installation

### Kubernetes

Detailed information about agent and extension installation in kubernetes can also be found in
our [documentation](https://docs.steadybit.com/install-and-configure/install-agent/install-on-kubernetes).

#### Recommended (via agent helm chart)

All extensions provide a helm chart that is also integrated in the
[helm-chart](https://github.com/steadybit/helm-charts/tree/main/charts/steadybit-agent) of the agent.

You must provide additional values to activate this extension.

```
--set extension-kong.enabled=true \
--set extension-kong.kong.name="{{SYMBOLIC_NAME}}" \
--set extension-kong.kong.origin="{{KONG_API_SERVER_ORIGIN}}" \
```

Additional configuration options can be found in
the [helm-chart](https://github.com/steadybit/extension-kong/blob/main/charts/steadybit-extension-kong/values.yaml) of the
extension.

#### Alternative (via own helm chart)

If you need more control, you can install the extension via its
dedicated [helm-chart](https://github.com/steadybit/extension-kong/blob/main/charts/steadybit-extension-kong).

```bash
helm repo add steadybit-extension-kong https://steadybit.github.io/extension-kong
helm repo update
helm upgrade steadybit-extension-kong \
  --install \
  --wait \
  --timeout 5m0s \
  --create-namespace \
  --namespace steadybit-agent \
  --set kong.name="{{SYMBOLIC_NAME}}" \
  --set kong.origin="{{KONG_API_SERVER_ORIGIN}}" \
  steadybit-extension-kong/steadybit-extension-kong
```

#### Restricting access to the extension

The extension executes every request it receives on its port. To only admit the Steadybit agent, enable the
NetworkPolicy of the Helm chart with `--set networkPolicy.create=true` (requires a network plugin that enforces
network policies), or configure mutual TLS. See
[Extension Network Policy](https://github.com/steadybit/helm-charts/blob/main/docs/extension/network-policy.md).

### Linux package

Use
our [agent-linux.sh script](https://docs.steadybit.com/install-and-configure/install-agent/install-on-linux-hosts)
to install the extension on your Linux machine. The script will download the latest version of the extension and install
it using the package manager.

After installing, configure the extension by editing `/etc/steadybit/extension-kong` and then restart the service.

## Extension registration

Make sure that the extension is registered with the agent. In most cases this is done automatically. See
the [documentation](https://docs.steadybit.com/install-and-configure/install-agent/extension-registration) for more
information about extension registration and how to verify.

## Version and revision

The version and revision of the extension:
- are printed during the startup of the extension
- are added as a Docker label to the image
- are available via the `version.txt`/`revision.txt` files in the root of the image

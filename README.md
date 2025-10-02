# custom-domain-operator
Kubernetes operator that automates custom domain routing and TLS certificates. It introduces two CRDs to declaratively manage routing and certificates:

- `CustomDomainTemplate`: define a reusable routing template (currently supports `traefik`; `nginx` is planned) including entry points, routers, middlewares, and services.
- `CustomDomain`: declare per-domain intent by referencing a template, listing hosts, and optionally enabling TLS; the operator reconciles underlying Traefik `IngressRoute`s and cert-manager resources for you.

## Description
This operator, built with Kubebuilder, provides a clean, declarative workflow for custom-domain traffic and certificate lifecycle management.

- **CustomDomainTemplate (`networking.customdomain.com/v1alpha1`)**
  - `spec.ingressClassName`: supported values are `traefik` (available) and `nginx` (reserved for future work).
  - `spec.controllerSpecificConfig.traefik`: define `entryPoints`, and `routers` (each router has `kind`, `match` as a text/template, optional `priority`, `middlewares`, and `services`).
  - The `match` field supports Go text/template. The operator renders it with `host` for each declared DNS name.

- **CustomDomain (`networking.customdomain.com/v1alpha1`)**
  - `spec.templateName`: the name of the `CustomDomainTemplate` in the same namespace.
  - `spec.templateData.hosts`: the list of hostnames; the operator reconciles one Traefik `IngressRoute` per host.
  - `spec.tls`:
    - `enabled`: whether TLS is enabled.
    - `email`, `server`: ACME account email and ACME directory URL (for `ClusterIssuer`).
    - `options`: optional flags, e.g. `skipTLSVerify=true`.

Controller behavior highlights:

- When a `CustomDomainTemplate` changes, dependent `CustomDomain`s will be reconciled to refresh Traefik resources.
- When a `CustomDomain` is reconciled:
  - If `tls.enabled=true`, the operator creates/updates a `cert-manager.io/v1` `ClusterIssuer` and a `Certificate` for each host and manages the secret.
    - Secret name: `<host with '.' replaced by '-'>-secret`
    - Issuer name: `<host with '.' replaced by '-'>-issuer`
    - Certificate name: `<host with '.' replaced by '-'>-certificate`
  - It then creates/updates a `traefik.io/v1alpha1` `IngressRoute` per host:
    - IngressRoute name: `<host with '.' replaced by '-'>-ingress-router`

## Getting Started

### Prerequisites
- go version v1.24.0+
- docker version 17.03+.
- kubectl version v1.11.3+.
- Access to a Kubernetes v1.11.3+ cluster.
- 

Additional requirements:

- Traefik installed with `traefik.io/v1alpha1` CRDs available (for `IngressRoute`).
- cert-manager installed (recommended if TLS is required).
- Valid public DNS records (A/AAAA/CNAME) for your `spec.templateData.hosts` pointing to the cluster ingress endpoint (LoadBalancer/Ingress IP or hostname).
- Outbound egress from the cluster to ACME endpoints (e.g., `https://acme-v02.api.letsencrypt.org`) if TLS is enabled.
- Container registry access: permission to push `IMG` locally and permission for the cluster to pull the image (configure `imagePullSecrets` if the registry is private).
- Sufficient permissions (cluster-admin or equivalent) to install CRDs and cluster-scoped resources.
- Traefik configuration that exposes the required entry points (e.g., `web`, `websecure`) and a matching IngressClass (`traefik`).
- cert-manager CRDs (`ClusterIssuer`, `Certificate`) present and the cert-manager controller running.
- make (GNU Make). Optional: Helm v3 if you plan to use the Helm plugin.

### To Deploy on the cluster
**Build and push your image to the location specified by `IMG`:**

```sh
make docker-build docker-push IMG=<some-registry>/custom-domain-operator:tag
```

**NOTE:** This image ought to be published in the personal registry you specified.
And it is required to have access to pull the image from the working environment.
Make sure you have the proper permission to the registry if the above commands don’t work.

**Install the CRDs into the cluster:**

```sh
make install
```

**Deploy the Manager to the cluster with the image specified by `IMG`:**

```sh
make deploy IMG=<some-registry>/custom-domain-operator:tag
```

> **NOTE**: If you encounter RBAC errors, you may need to grant yourself cluster-admin
privileges or be logged in as admin.

**Create instances of your solution**
You can apply the samples (examples) from the config/sample:

```sh
kubectl apply -k config/samples/
```

>**NOTE**: Ensure that the samples has default values to test it out.

#### CRD Examples

- `CustomDomainTemplate` (Traefik):

```yaml
apiVersion: networking.customdomain.com/v1alpha1
kind: CustomDomainTemplate
metadata:
  name: traefik-template
spec:
  ingressClassName: traefik
  controllerSpecificConfig:
    traefik:
      entryPoints: ["web", "websecure"]
      routers:
        - kind: Rule
          match: Host(`{{ .host }}`)
          priority: 10
          services:
            - name: my-app-svc
              port: 80
```

- `CustomDomain`:

```yaml
apiVersion: networking.customdomain.com/v1alpha1
kind: CustomDomain
metadata:
  name: my-example
spec:
  templateName: traefik-template
  templateData:
    hosts:
      - example.com
      - www.example.com
  tls:
    enabled: true
    email: admin@example.com
    server: https://acme-v02.api.letsencrypt.org/directory
    options:
      skipTLSVerify: "false"
```

> After applying these resources, the operator will create an `IngressRoute` and corresponding `Certificate`/secret for each host.

### To Uninstall
**Delete the instances (CRs) from the cluster:**

```sh
kubectl delete -k config/samples/
```

**Delete the APIs(CRDs) from the cluster:**

```sh
make uninstall
```

**UnDeploy the controller from the cluster:**

```sh
make undeploy
```

## Project Distribution

Following the options to release and provide this solution to the users.

### By providing a bundle with all YAML files

1. Build the installer for the image built and published in the registry:

```sh
make build-installer IMG=<some-registry>/custom-domain-operator:tag
```

**NOTE:** The makefile target mentioned above generates an 'install.yaml'
file in the dist directory. This file contains all the resources built
with Kustomize, which are necessary to install this project without its
dependencies.

> If your cluster has Traefik and cert-manager installed, you can apply this bundle to start using templates and custom domains immediately.

2. Using the installer

Users can just run 'kubectl apply -f <URL for YAML BUNDLE>' to install
the project, i.e.:

```sh
kubectl apply -f https://raw.githubusercontent.com/<org>/custom-domain-operator/<tag or branch>/dist/install.yaml
```

### By providing a Helm Chart

1. Build the chart using the optional helm plugin

```sh
kubebuilder edit --plugins=helm/v1-alpha
```

2. See that a chart was generated under 'dist/chart', and users
can obtain this solution from there.

**NOTE:** If you change the project, you need to update the Helm Chart
using the same command above to sync the latest changes. Furthermore,
if you create webhooks, you need to use the above command with
the '--force' flag and manually ensure that any custom configuration
previously added to 'dist/chart/values.yaml' or 'dist/chart/manager/manager.yaml'
is manually re-applied afterwards.

## Contributing
Contributions are welcome! Suggested workflow:

1. Fork this repository and create a feature branch.
2. Run `make generate && make manifests` to refresh generated code and CRDs.
3. Add or update tests (see `internal/controller/*_test.go` and `test/e2e`).
4. Build and push an image with `make docker-build docker-push IMG=...`, then validate via `make deploy`.
5. Open a PR with motivation and a concise description of changes.

**NOTE:** Run `make help` for more information on all potential `make` targets

More information can be found via the [Kubebuilder Documentation](https://book.kubebuilder.io/introduction.html)

Other references:

- Traefik IngressRoute (`traefik.io/v1alpha1`)
- cert-manager (`cert-manager.io/v1`)

## License

Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.


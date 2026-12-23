---
title: Managing secrets
summary: How secrets can be leveraged to create secrets in paas namespaces in a secure manner.
authors:
  - hikarukin
  - devotional-phoenix-97
date: 2025-01-20
---

# Secrets

It is possible to define secrets to be created in a namespace for a specific capability,
or in every namespace generically. The main use case is to create secrets in the
ArgoCD namespace so that it can read private repositories, which is where the name
secrets came from in the first place. However, they can be used with other capabilities,
and/or application namespaces as well.

More info can be found in [Core Concepts documentation on Secrets](../overview/core_concepts/secrets.md).

## Prerequisites

Secrets are encrypted using asymmetric encryption and therefore require a public
and private keypair. Keypairs must be generated and managed by administrators and can
provide the public key to Users for encrypting secrets. For more info, please see
the [Admin guide on configuring secret encryption](../administrators-guide/secrets.md).

## Encrypting secrets

You can download the kubectl-paas tool from the
[Downloads section of its repository](https://github.com/belastingdienst/opr-paas-cli/releases).
Once downloaded, kubectl-paas has two options for encrypting content:

### Encrypting a file with kubectl-paas

!!! example

    ```bash
    ./kubectl-paas --encrypt-from-file ~/.ssh/id_rsa -paas-name tst-tst -key ~/Downloads/public.bin
    ```

### Encrypting from stdin with kubectl-paas

!!! example

    ```bash
    echo -e 'private investigations' | ./kubectl-paas --encrypt-from-stdin -paas-name tst-tst -key ~/Downloads/public.bin
    ```

### Using cURL against the webservice api

The separate webservice provides endpoints for encrypting arbitrary text or an
SSH private key. See its [user guide and API reference](https://github.com/belastingdienst/opr-paas-webservice/blob/main/docs/user-guide/index.md)
for current request examples and response codes.

### Other options

Options are endless. Be creative...

## Defining secrets

Encrypted Secrets can be specified in multiple places.

By defining the secret in the Paas spec directly (`Paas.spec.secrets`) the
secret will be created in all namespaces belonging to the paas.

!!! example

    Setting an secret for all namespaces

    ```yaml
    apiVersion: cpet.belastingdienst.nl/v1alpha2
    kind: Paas
    metadata:
      name: tst-tst
    spec:
      secrets:
        'ssh://git@my-git-host/my-git-repo.git': >-
          2wkeKe...g==
    ```

By defining the secret as part of a capability (such as `argocd`), the secret will
be deployed in the namespace belonging to the capability specifically.

!!! example

    Setting an secret for a specific capability

    ```yaml
    apiVersion: cpet.belastingdienst.nl/v1alpha2
    kind: Paas
    metadata:
      name: tst-tst
    spec:
      capabilities:
        argocd:
          ...
          secrets:
            'ssh://git@my-git-host/my-git-repo.git': >-
              2wkeKe...g==
    ```

By defining the secret as part of a PaasNs (`PaasNs.spec.secrets`), the secret will be deployed in the
corresponding namespace only.

!!! example

    ```yaml
    ---
    apiVersion: cpet.belastingdienst.nl/v1alpha2
    kind: PaasNS
    metadata:
      name: tst-tst
    spec:
      secrets:
        'ssh://git@my-git-host/my-git-repo.git': >-
          2wkeKe...g==
    ```

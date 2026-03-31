# ☸️ App Deployer Operator

A Kubernetes operator that manages application deployments via a custom `AppDeployer` resource. Built with [Kubebuilder](https://kubebuilder.io/) and [controller-runtime](https://github.com/kubernetes-sigs/controller-runtime), developed with the assistance of [Cursor](https://cursor.sh/).

![Go](https://img.shields.io/badge/Go-1.25-00ADD8.svg)
![Kubernetes](https://img.shields.io/badge/Kubernetes-Operator-326CE5.svg)
![Kubebuilder](https://img.shields.io/badge/Kubebuilder-v4-blue.svg)
![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)

## Features

- **Custom Resource** - `AppDeployer` CRD with image, replicas, and port configuration
- **Reconciliation Loop** - Creates and updates Deployments + ClusterIP Services to match desired state
- **Owner References** - Managed resources are garbage-collected when the CR is deleted
- **Status Tracking** - Reports `ready` and `availableReplicas` on the status subresource

## Quick Start

```bash
# Prerequisites: a running K8s cluster (kind, minikube, etc.)

# Install CRDs
make install

# Run the controller locally
make run

# Apply a sample resource
kubectl apply -f config/samples/apps_v1alpha1_appdeployer.yaml
```

## Example

```yaml
apiVersion: apps.example.com/v1alpha1
kind: AppDeployer
metadata:
  name: my-app
spec:
  image: nginx:1.27
  replicas: 2
  port: 8080
```

This creates:
- A **Deployment** with 2 replicas running `nginx:1.27`
- A **ClusterIP Service** exposing port 8080

The controller watches `AppDeployer` resources and owns the child `Deployment` and `Service`. Any drift is corrected on the next reconciliation cycle.

## Project Structure

```
├── api/v1alpha1/          # CRD type definitions (AppDeployerSpec, Status)
├── internal/controller/   # Reconciler logic
├── config/
│   ├── crd/               # Generated CRD manifests
│   ├── rbac/              # RBAC roles for the controller
│   └── samples/           # Example AppDeployer CR
├── cmd/                   # Entrypoint
└── Makefile               # Build, install, run targets
```

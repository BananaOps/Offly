# Offly Helm Chart

Modern time off and absence management system with Go backend (gRPC + REST) and React frontend.

## Prerequisites

- Kubernetes 1.19+
- Helm 3.0+
- MongoDB (optional, can be deployed with this chart)

## Installing the Chart

To install the chart with the release name `offly`:

```bash
helm install offly ./helm/offly
```

To install with custom values:

```bash
helm install offly ./helm/offly -f custom-values.yaml
```

## Uninstalling the Chart

To uninstall/delete the `offly` deployment:

```bash
helm uninstall offly
```

## Configuration

The following table lists the configurable parameters of the Offly chart and their default values.

| Parameter | Description | Default |
|-----------|-------------|---------|
| `replicaCount` | Number of replicas | `1` |
| `image.repository` | Image repository | `bananaops/offly` |
| `image.tag` | Image tag | `""` (uses appVersion) |
| `image.pullPolicy` | Image pull policy | `IfNotPresent` |
| `service.type` | Kubernetes service type | `ClusterIP` |
| `service.http.port` | HTTP/REST API port | `8080` |
| `service.grpc.port` | gRPC port | `50051` |
| `ingress.enabled` | Enable ingress | `true` |
| `ingress.className` | Ingress class name | `traefik` |
| `ingress.hosts` | Ingress hosts configuration | `[{host: offly.local, paths: [{path: /, pathType: ImplementationSpecific}]}]` |
| `mongodb.enabled` | Enable MongoDB deployment | `true` |
| `mongodb.image.repository` | MongoDB image | `mongo` |
| `mongodb.image.tag` | MongoDB version, see [Upgrading MongoDB](#upgrading-mongodb) | `9.0.9` |
| `mongodb.persistence.size` | Size of the MongoDB volume | `8Gi` |
| `mongodb.persistence.existingClaim` | Use an existing volume claim | `""` |
| `env.db.host` | MongoDB host | `offly-mongodb` |
| `env.db.port` | MongoDB port | `27017` |
| `env.db.name` | MongoDB database name | `offly` |
| `env.storageType` | `sqlite` or `mongodb` | `mongodb` |
| `env.mcpEnabled` | Expose the read-only MCP server at `/mcp` | `false` |
| `resources.limits.cpu` | CPU limit | `500m` |
| `resources.limits.memory` | Memory limit | `256Mi` |
| `resources.requests.cpu` | CPU request | `100m` |
| `resources.requests.memory` | Memory request | `128Mi` |
| `autoscaling.enabled` | Enable horizontal pod autoscaling | `false` |
| `autoscaling.minReplicas` | Minimum number of replicas | `1` |
| `autoscaling.maxReplicas` | Maximum number of replicas | `2` |

## Examples

### Install with external MongoDB

```yaml
# custom-values.yaml
mongodb:
  enabled: false

env:
  db:
    host: my-external-mongodb.example.com
    port: 27017
    name: offly
```

```bash
helm install offly ./helm/offly -f custom-values.yaml
```

### Install with custom ingress

```yaml
# custom-values.yaml
ingress:
  enabled: true
  className: nginx
  hosts:
    - host: offly.example.com
      paths:
        - path: /
          pathType: Prefix
  tls:
    - secretName: offly-tls
      hosts:
        - offly.example.com
```

```bash
helm install offly ./helm/offly -f custom-values.yaml
```

### Enable autoscaling

```yaml
# custom-values.yaml
autoscaling:
  enabled: true
  minReplicas: 2
  maxReplicas: 5
  targetCPUUtilizationPercentage: 70
  targetMemoryUtilizationPercentage: 80
```

```bash
helm install offly ./helm/offly -f custom-values.yaml
```

## Accessing the Application

After installation, follow the instructions in the NOTES output to access your Offly instance.

### Port Forwarding (for ClusterIP service)

```bash
# Forward HTTP/REST API
kubectl port-forward svc/offly 8080:8080

# Forward gRPC
kubectl port-forward svc/offly 50051:50051
```

Then access:
- REST API: http://localhost:8080/api/v1
- gRPC: localhost:50051

## Upgrading

To upgrade the chart:

```bash
helm upgrade offly ./helm/offly
```

## Upgrading MongoDB

The chart runs the official `mongo` image. It replaces the Bitnami subchart and
keeps its Service, StatefulSet and volume, so the data stays in place.

MongoDB goes up one major version at a time: 7.0, then 8.0, then 9.0. MongoDB 9.0
does not start on the data of a 7.0 server, so an existing release must first set
`mongodb.image.tag` to `8.0.40`. For each step:

1. Stop Offly (`kubectl scale deploy/offly --replicas=0`). While MongoDB is down,
   Offly accepts writes but keeps them in memory only.
2. Back up the database: `mongodump` and a volume snapshot.
3. Deploy the next version with `mongodb.image.tag`.
4. Compare the document counts, then set the new feature compatibility version:

   ```bash
   kubectl exec offly-mongodb-0 -- mongosh --eval \
     'db.adminCommand({setFeatureCompatibilityVersion: "8.0", confirm: true})'
   ```

After step 4, going back means restoring the backup.

## Support

For issues and questions, please visit: https://github.com/BananaOps/offly

## MCP server

`env.mcpEnabled=true` exposes a read-only Model Context Protocol endpoint at `/mcp`, on the same
port as the REST API.

```bash
helm upgrade --install offly ./helm/offly --set env.mcpEnabled=true
```

The endpoint is **unauthenticated** — it bypasses `AUTH_ENABLED` and RBAC entirely, so anyone able
to reach it can read every absence. Only enable it on an internal network, or behind a proxy that
carries the authentication.

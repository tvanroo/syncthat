param name string
param location string
param acrLoginServer string
param imageName string

resource env 'Microsoft.App/managedEnvironments@2024-03-01' = {
  name: '${name}-env'
  location: location
  properties: {
    zoneRedundant: false
  }
}

resource app 'Microsoft.App/containerApps@2024-03-01' = {
  name: name
  location: location
  properties: {
    managedEnvironmentId: env.id
    configuration: {
      ingress: {
        external: true
        targetPort: 8443
        transport: 'http'
      }
      registries: [
        {
          server: acrLoginServer
          // Uses managed identity — configured after initial deploy
        }
      ]
    }
    template: {
      containers: [
        {
          name: 'rendezvous'
          image: imageName
          resources: {
            cpu: json('0.25')
            memory: '0.5Gi'
          }
          env: [
            {
              name: 'LISTEN_ADDR'
              value: ':8443'
            }
          ]
        }
      ]
      scale: {
        minReplicas: 1
        maxReplicas: 1  // MVP: single instance, no HA
      }
    }
  }
}

output fqdn string = app.properties.configuration.ingress.fqdn
output resourceId string = app.id

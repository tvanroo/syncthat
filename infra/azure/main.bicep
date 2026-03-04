// syncthat shared infrastructure - single-instance MVP (no HA)
// Deploy: az deployment sub create --location eastus --template-file main.bicep --parameters main.bicepparam

targetScope = 'subscription'

@description('Name prefix for all resources')
param namePrefix string = 'syncthat'

@description('Azure region for deployment')
param location string = 'eastus'

@description('Admin principal ID for Key Vault access')
param adminPrincipalId string

// --- Resource Group ---
resource rg 'Microsoft.Resources/resourceGroups@2024-03-01' = {
  name: '${namePrefix}-rg'
  location: location
}

// --- Modules ---
module acr 'modules/acr.bicep' = {
  scope: rg
  name: 'acr'
  params: {
    name: '${namePrefix}acr'
    location: location
  }
}

module kv 'modules/keyvault.bicep' = {
  scope: rg
  name: 'keyvault'
  params: {
    name: '${namePrefix}-kv'
    location: location
    adminPrincipalId: adminPrincipalId
  }
}

module containerApp 'modules/containerapp.bicep' = {
  scope: rg
  name: 'rendezvous'
  params: {
    name: '${namePrefix}-rendezvous'
    location: location
    acrLoginServer: acr.outputs.loginServer
    imageName: '${acr.outputs.loginServer}/syncthat-rendezvous:latest'
  }
}

// --- Outputs ---
output resourceGroupName string = rg.name
output acrLoginServer string = acr.outputs.loginServer
output rendezvousUrl string = containerApp.outputs.fqdn
output keyVaultUri string = kv.outputs.vaultUri
